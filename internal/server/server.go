// Package server wires up HTTP routes, middleware, and template rendering.
package server

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	sitecontent "github.com/michaelmott/the_mott_advisory/content"
	"github.com/michaelmott/the_mott_advisory/internal/blog"
	"github.com/michaelmott/the_mott_advisory/internal/config"
	"github.com/michaelmott/the_mott_advisory/internal/content"
	"github.com/michaelmott/the_mott_advisory/internal/email"
	"github.com/michaelmott/the_mott_advisory/web"
)

// pages are the templates rendered inside layout.html. Each defines its own
// "content" block, so each gets its own template set.
var pages = []string{"index.html", "blog_index.html", "blog_post.html", "service.html", "about.html", "scorecard.html", "scorecard_results.html", "privacy.html", "not_found.html"}

type Server struct {
	cfg   config.Config
	pages map[string]*template.Template
	blog  *blog.Store
	// mailer sends scorecard results. It's nil when email isn't set up.
	mailer     email.Sender
	emailLimit emailLimit
}

type blogIndexData struct {
	content.Site
	Posts []blog.Post
	// Topics are the topics with published posts, offered as filters.
	Topics []blog.Topic
	// Active is the topic being filtered on. Its Slug is empty for all posts.
	Active blog.Topic
}

type blogPostData struct {
	content.Site
	Post    blog.Post
	Related []blog.Post
	// JSONLD is the post's schema.org BlogPosting and breadcrumbs, rendered
	// as JSON.
	JSONLD []map[string]any
}

type homeData struct {
	content.Page
	// JSONLD describes the site and the business, rendered as JSON.
	JSONLD []map[string]any
}

type aboutData struct {
	content.Site
	RecentPosts []content.PostLink
	// JSONLD is a schema.org ProfilePage about the owner, rendered as JSON.
	JSONLD map[string]any
}

type serviceData struct {
	content.Site
	Service content.Service
	// JSONLD describes the service and its breadcrumbs, rendered as JSON.
	JSONLD []map[string]any
	// Posts are published posts on the service's topic.
	Posts []blog.Post
}

// New parses templates, loads blog posts, and returns the site's HTTP handler.
func New(cfg config.Config) (http.Handler, error) {
	if !cfg.EmailEnabled() {
		return newHandler(cfg, nil)
	}
	mailer, err := email.NewForwardEmail(cfg.EmailFrom, cfg.ForwardEmailToken)
	if err != nil {
		// Email is optional, so a bad setting shouldn't take the site down.
		log.Printf("scorecard emails are off: %v", err)
		return newHandler(cfg, nil)
	}
	return newHandler(cfg, mailer)
}

// newHandler is New with the email sender passed in. A nil mailer turns off
// emailed scorecard results.
func newHandler(cfg config.Config, mailer email.Sender) (http.Handler, error) {
	tmpls, err := parsePages()
	if err != nil {
		return nil, err
	}

	posts, err := blog.Load(mustSub(sitecontent.BlogFS, "blog"), cfg.Development())
	if err != nil {
		return nil, err
	}

	s := &Server{cfg: cfg, pages: tmpls, blog: posts, mailer: mailer}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders(!cfg.Development()))
	r.Use(canonicalURLs(cfg.SiteURL))
	r.Use(middleware.GetHead)
	r.Use(middleware.Compress(5))
	if cfg.Development() {
		log.Print("development mode: draft posts are visible and pages are marked noindex")
		r.Use(noIndex)
	}

	r.Get("/", s.handleHome)
	r.Get("/about", s.handleAbout)
	r.Get("/blog", s.handleBlogIndex)
	r.Get("/blog/{slug}", s.handleBlogPost)
	r.Get("/services/{slug}", s.handleService)
	r.Get("/privacy", s.handlePrivacy)
	r.Get(scorecardPath, s.handleScorecard)
	r.Get(scorecardPath+"/results", redirectToScorecard)
	r.Get(scorecardPath+"/email", redirectToScorecard)
	r.Group(func(r chi.Router) {
		// Refuse forms submitted from other sites.
		r.Use(http.NewCrossOriginProtection().Handler)
		r.Post(scorecardPath+"/results", s.handleScorecardResults)
		r.Post(scorecardPath+"/email", s.handleScorecardEmail)
	})
	r.Get("/healthz", handleHealth)
	r.Get("/robots.txt", s.handleRobots)
	r.Get("/sitemap.xml", s.handleSitemap)
	r.Handle("/static/*", http.StripPrefix("/static/", noDirListing(http.FileServer(http.FS(mustSub(web.StaticFS, "static"))))))
	r.NotFound(s.handleNotFound)

	return r, nil
}

// maxTitle is about how many characters of a title search results show.
const maxTitle = 60

// pageTitle adds the business name to a page's title if there's room for it.
func pageTitle(title, business string) string {
	if full := title + " | " + business; utf8.RuneCountInString(full) <= maxTitle {
		return full
	}
	return title
}

func parsePages() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"pageTitle": pageTitle,
		"inc":       func(i int) int { return i + 1 },
		"date":      func(t time.Time) string { return t.Format("January 2, 2006") },
		"iso":       func(t time.Time) string { return t.Format(time.DateOnly) },
	}
	base, err := template.New("").Funcs(funcs).ParseFS(web.TemplateFS, "templates/layout.html")
	if err != nil {
		return nil, fmt.Errorf("parse layout: %w", err)
	}

	tmpls := make(map[string]*template.Template, len(pages))
	for _, page := range pages {
		t, err := template.Must(base.Clone()).ParseFS(web.TemplateFS, "templates/"+page)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", page, err)
		}
		tmpls[page] = t
	}
	return tmpls, nil
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func (s *Server) site(r *http.Request) content.Site {
	var gtmID string
	if !s.cfg.Development() {
		gtmID = s.cfg.GTMID
	}
	site := content.NewSite(s.cfg.BookingURL, gtmID)
	site.CSPNonce = cspNonce(r)
	site.SiteURL = s.cfg.SiteURL
	site.CanonicalURL = s.cfg.SiteURL + r.URL.Path
	site.ContactEmail = s.cfg.ContactEmail
	site.LinkedInURL = s.cfg.LinkedInURL
	return site
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	site := s.site(r)
	s.render(w, http.StatusOK, "index.html", homeData{
		Page:   content.Home(site, s.recentPosts()),
		JSONLD: homeJSONLD(site),
	})
}

func (s *Server) handleAbout(w http.ResponseWriter, r *http.Request) {
	site := s.site(r)
	s.render(w, http.StatusOK, "about.html", aboutData{
		Site:        site,
		RecentPosts: s.recentPosts(),
		JSONLD:      aboutJSONLD(site),
	})
}

// recentPosts returns links to the three newest posts.
func (s *Server) recentPosts() []content.PostLink {
	var recent []content.PostLink
	for _, p := range s.blog.All() {
		if len(recent) == 3 {
			break
		}
		recent = append(recent, content.PostLink{Slug: p.Slug, Title: p.Title, Description: p.Description})
	}
	return recent
}

func (s *Server) handleBlogIndex(w http.ResponseWriter, r *http.Request) {
	data := blogIndexData{Site: s.site(r), Posts: s.blog.All(), Topics: s.blog.TopicsInUse()}
	if slug := r.URL.Query().Get("topic"); slug != "" {
		t, ok := blog.TopicBySlug(slug)
		posts := s.blog.ByTopic(slug)
		if !ok || len(posts) == 0 {
			s.handleNotFound(w, r)
			return
		}
		data.Active, data.Posts = t, posts
	}
	s.render(w, http.StatusOK, "blog_index.html", data)
}

func (s *Server) handleBlogPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	post, ok := s.blog.Get(slug)
	if !ok {
		if current, renamed := legacySlugs[slug]; renamed {
			http.Redirect(w, r, "/blog/"+current, http.StatusMovedPermanently)
			return
		}
		if path, moved := movedPosts[slug]; moved {
			http.Redirect(w, r, path, http.StatusMovedPermanently)
			return
		}
		s.handleNotFound(w, r)
		return
	}
	site := s.site(r)
	s.render(w, http.StatusOK, "blog_post.html", blogPostData{
		Site:    site,
		Post:    post,
		Related: s.blog.Related(post.Slug, 3),
		JSONLD:  postJSONLD(site, post),
	})
}

func (s *Server) handleService(w http.ResponseWriter, r *http.Request) {
	svc, ok := content.ServiceBySlug(chi.URLParam(r, "slug"))
	if !ok {
		s.handleNotFound(w, r)
		return
	}
	site := s.site(r)
	data := serviceData{Site: site, Service: svc, JSONLD: serviceJSONLD(site, svc)}
	if svc.Topic != "" {
		posts := s.blog.ByTopic(svc.Topic)
		data.Posts = posts[:min(3, len(posts))]
	}
	s.render(w, http.StatusOK, "service.html", data)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	site := s.site(r)
	site.CanonicalURL = ""
	s.render(w, http.StatusNotFound, "not_found.html", site)
}

// noIndex keeps search engines away from a development site showing drafts.
func noIndex(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

// render executes a page into a buffer first so a failed render
// doesn't send a partial page with a 200 status.
func (s *Server) render(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render %s: %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

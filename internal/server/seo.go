package server

import (
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/michaelmott/the_mott_advisory/internal/content"
)

// handleRobots allows crawling of the live site and points crawlers at the
// sitemap. A development site, which shows drafts, disallows everything.
func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.cfg.Development() {
		fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	fmt.Fprintf(w, "User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", s.cfg.SiteURL)
}

type urlset struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// handleSitemap lists the fixed pages, the service pages, the blog index, and
// every loaded post.
// Drafts are only loaded in development, so the live sitemap never lists one.
func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	posts := s.blog.All()
	lastmod := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format(time.DateOnly)
	}

	var newest time.Time
	for _, p := range posts {
		if p.Updated.After(newest) {
			newest = p.Updated
		}
	}

	set := urlset{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	set.URLs = append(set.URLs,
		sitemapURL{Loc: s.cfg.SiteURL + "/"},
		sitemapURL{Loc: s.cfg.SiteURL + "/about"},
		sitemapURL{Loc: s.cfg.SiteURL + scorecardPath},
		sitemapURL{Loc: s.cfg.SiteURL + "/privacy"},
		sitemapURL{Loc: s.cfg.SiteURL + "/blog", LastMod: lastmod(newest)},
	)
	for _, svc := range content.Services {
		set.URLs = append(set.URLs, sitemapURL{Loc: s.cfg.SiteURL + svc.Path()})
	}
	for _, p := range posts {
		set.URLs = append(set.URLs, sitemapURL{Loc: s.cfg.SiteURL + "/blog/" + p.Slug, LastMod: lastmod(p.Updated)})
	}

	out, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		log.Printf("sitemap: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Write([]byte(xml.Header))
	w.Write(out)
}

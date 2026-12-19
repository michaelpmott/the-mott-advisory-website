package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/michaelmott/the_mott_advisory/internal/config"
)

func TestRobots(t *testing.T) {
	get := func(cfg config.Config) string {
		h, err := New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("robots.txt: status %d", rec.Code)
		}
		return rec.Body.String()
	}

	if body := get(config.Config{Env: "production", SiteURL: "https://example.com"}); !strings.Contains(body, "Sitemap: https://example.com/sitemap.xml") || strings.Contains(body, "Disallow: /") {
		t.Errorf("live robots.txt:\n%s", body)
	}
	if body := get(config.Config{Env: "development", SiteURL: "https://example.com"}); !strings.Contains(body, "Disallow: /") {
		t.Errorf("development robots.txt should disallow all:\n%s", body)
	}
}

func TestSitemap(t *testing.T) {
	h, err := New(config.Config{Env: "production", SiteURL: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Errorf("content type %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{"<loc>https://example.com/</loc>", "<loc>https://example.com/blog</loc>", "<loc>https://example.com/blog/"} {
		if !strings.Contains(body, want) {
			t.Errorf("sitemap missing %q", want)
		}
	}
}

func TestTagManagerOnlyInProduction(t *testing.T) {
	for _, c := range []struct {
		env  string
		want bool
	}{{"production", true}, {"development", false}} {
		h, err := New(config.Config{Env: c.env, GTMID: "GTM-TEST123"})
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/", "/blog", "/nope"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			body := rec.Body.String()
			got := strings.Contains(body, `'dataLayer',"GTM-TEST123"`) && strings.Contains(body, "ns.html?id=GTM-TEST123")
			if got != c.want {
				t.Errorf("%s %s: tag manager present=%v, want %v", c.env, path, got, c.want)
			}
		}
	}
}

func TestMetaTags(t *testing.T) {
	h, err := New(config.Config{Env: "production", SiteURL: "https://example.com", LinkedInURL: "https://linkedin.example/in/me", ContactEmail: "hi@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Body.String()
	}

	home := get("/")
	for _, path := range []string{"/", "/privacy", "/org-health-scorecard"} {
		if strings.Contains(get(path), "hi@example.com") {
			t.Errorf("%s shows the contact email", path)
		}
	}
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:title" content="Fractional Salesforce Architect | The Mott Advisory">`,
		`<link rel="icon" href="/static/favicon.svg"`,
		`href="https://linkedin.example/in/me"`,
		`<meta property="og:image" content="https://example.com/static/og-image.png">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`Recent writing`,
		`I’m Michael Mott`,
		`"@type":"WebSite"`,
		`"@type":"ProfessionalService"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}

	about := get("/about")
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/about">`,
		`<h1>I’m Michael, an independent Salesforce architect.</h1>`,
		`"@type":"ProfilePage"`,
		`"sameAs":"https://linkedin.example/in/me"`,
	} {
		if !strings.Contains(about, want) {
			t.Errorf("about missing %q", want)
		}
	}

	post := get("/blog/the-automation-inventory")
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/the-automation-inventory">`,
		`<meta property="og:type" content="article">`,
		`<script type="application/ld+json">`,
		`"@type":"BlogPosting"`,
		`"@type":"BreadcrumbList"`,
		`"url":"https://example.com/blog/the-automation-inventory"`,
		`min read`,
		`<meta property="og:image" content="https://example.com/static/og-image.png">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`Keep reading`,
		`By <a href="/about">Michael Mott</a>`,
		`"@type":"Person","name":"Michael Mott"`,
	} {
		if !strings.Contains(post, want) {
			t.Errorf("post missing %q", want)
		}
	}

	if missing := get("/nope"); strings.Contains(missing, `rel="canonical"`) {
		t.Error("404 page should have no canonical link")
	}
}

func TestFooterHidesUnsetContactLinks(t *testing.T) {
	h, err := New(config.Config{Env: "production"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if body := rec.Body.String(); strings.Contains(body, "footer-links") {
		t.Error("footer should show no contact links when none are configured")
	}
}

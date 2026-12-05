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

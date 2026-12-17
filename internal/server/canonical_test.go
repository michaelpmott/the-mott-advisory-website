package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/michaelmott/the_mott_advisory/internal/config"
)

func TestCanonicalRedirects(t *testing.T) {
	h, err := New(config.Config{Env: "production", SiteURL: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		host, path string
		status     int
		location   string
	}{
		{"www.example.com", "/", 301, "https://example.com/"},
		{"www.example.com", "/blog?topic=data", 301, "https://example.com/blog?topic=data"},
		{"www.example.com", "/blog/", 301, "https://example.com/blog"},
		{"example.com", "/blog/", 301, "/blog"},
		{"example.com", "/blog/?topic=data", 301, "/blog?topic=data"},
		{"example.com", "//other.com/", 301, "/other.com"},
		{"example.com", "/%5Cother.com/", 301, "/%5Cother.com"},
		{"example.com", "/", 200, ""},
		{"example.com", "/blog", 200, ""},
		{"10.0.0.1:8080", "/healthz", 200, ""},
		{"www.other.com", "/", 200, ""},
		{"example.com", "/static/css/", 404, ""},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://placeholder"+c.path, nil)
		req.Host = c.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.status || rec.Header().Get("Location") != c.location {
			t.Errorf("%s%s: %d %q, want %d %q", c.host, c.path, rec.Code, rec.Header().Get("Location"), c.status, c.location)
		}
	}
}

func TestPageTitle(t *testing.T) {
	const business = "The Mott Advisory"
	for in, want := range map[string]string{
		"Short title": "Short title | The Mott Advisory",
		"A title that is long enough to leave no room for it": "A title that is long enough to leave no room for it",
	} {
		if got := pageTitle(in, business); got != want {
			t.Errorf("pageTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

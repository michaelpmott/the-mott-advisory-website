package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/michaelmott/the_mott_advisory/internal/config"
)

func TestRoutes(t *testing.T) {
	h, err := New(config.Config{BookingURL: "https://cal.example/book"})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		path   string
		status int
		want   string
	}{
		{"/", http.StatusOK, `href="/blog"`},
		{"/", http.StatusOK, "https://cal.example/book"},
		{"/blog", http.StatusOK, "<title>Blog | The Mott Advisory</title>"},
		{"/blog/does-not-exist", http.StatusNotFound, "That page doesn’t exist."},
		{"/nope", http.StatusNotFound, "That page doesn’t exist."},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		body, _ := io.ReadAll(rec.Body)
		if rec.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.path, rec.Code, c.status)
		}
		if !strings.Contains(string(body), c.want) {
			t.Errorf("%s: body missing %q", c.path, c.want)
		}
	}
}

func TestDraftsOnlyInDevelopment(t *testing.T) {
	get := func(h http.Handler, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	live, err := New(config.Config{Env: "production"})
	if err != nil {
		t.Fatal(err)
	}
	if rec := get(live, "/blog"); rec.Header().Get("X-Robots-Tag") != "" || strings.Contains(rec.Body.String(), "draft-badge") {
		t.Error("live site should not show drafts or send noindex")
	}

	preview, err := New(config.Config{Env: "development"})
	if err != nil {
		t.Fatal(err)
	}
	if rec := get(preview, "/blog"); rec.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Error("preview site should send noindex")
	}
}

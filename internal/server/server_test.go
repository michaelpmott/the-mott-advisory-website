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

func TestBlogTopicFilter(t *testing.T) {
	h, err := New(config.Config{Env: "production"})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	rec := get("/blog?topic=automation")
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(body, "/blog/the-automation-inventory") || strings.Contains(body, `href="/blog/governance-without-bureaucracy"`) {
		t.Error("automation filter should list only automation posts")
	}
	if !strings.Contains(body, "<title>Blog: Flow and automation | The Mott Advisory</title>") {
		t.Error("filtered title missing")
	}

	if rec := get("/blog?topic=nope"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown topic: status %d, want 404", rec.Code)
	}

	post := get("/blog/the-automation-inventory").Body.String()
	if !strings.Contains(post, "Not sure what your automation is doing?") || !strings.Contains(post, `href="/blog?topic=automation"`) {
		t.Error("post should show its topic and topic call to action")
	}
}

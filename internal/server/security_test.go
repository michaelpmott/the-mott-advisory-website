package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/michaelmott/the_mott_advisory/internal/config"
)

func serve(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestSecurityHeaders(t *testing.T) {
	live, err := New(config.Config{Env: "production", GTMID: "GTM-TEST"})
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/", "/blog", "/nope", "/static/css/style.css"} {
		rec := serve(t, live, http.MethodGet, path)
		for header, want := range map[string]string{
			"X-Content-Type-Options":    "nosniff",
			"X-Frame-Options":           "DENY",
			"Referrer-Policy":           "strict-origin-when-cross-origin",
			"Strict-Transport-Security": "max-age=31536000",
		} {
			if got := rec.Header().Get(header); got != want {
				t.Errorf("%s: %s = %q, want %q", path, header, got, want)
			}
		}
		if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Errorf("%s: CSP = %q, missing frame-ancestors", path, csp)
		}
	}

	preview, err := New(config.Config{Env: "development"})
	if err != nil {
		t.Fatal(err)
	}
	if got := serve(t, preview, http.MethodGet, "/").Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("development should not send HSTS, got %q", got)
	}
}

func TestCSPNonceMatchesTagManagerScript(t *testing.T) {
	live, err := New(config.Config{Env: "production", GTMID: "GTM-TEST"})
	if err != nil {
		t.Fatal(err)
	}

	first := serve(t, live, http.MethodGet, "/")
	csp := first.Header().Get("Content-Security-Policy")
	_, rest, ok := strings.Cut(csp, "'nonce-")
	nonce, _, _ := strings.Cut(rest, "'")
	if !ok || len(nonce) < 16 {
		t.Fatalf("CSP has no usable nonce: %q", csp)
	}
	if !strings.Contains(first.Body.String(), `<script nonce="`+nonce+`">`) {
		t.Errorf("GTM script doesn't carry the CSP nonce %q", nonce)
	}

	if second := serve(t, live, http.MethodGet, "/").Header().Get("Content-Security-Policy"); second == csp {
		t.Error("nonce should differ between requests")
	}
}

func TestHeadAndStaticFiles(t *testing.T) {
	h, err := New(config.Config{})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		method, path string
		status       int
	}{
		{http.MethodHead, "/", http.StatusOK},
		{http.MethodHead, "/blog", http.StatusOK},
		{http.MethodGet, "/static/css/style.css", http.StatusOK},
		{http.MethodGet, "/static/og-image.png", http.StatusOK},
		{http.MethodGet, "/static/css/", http.StatusNotFound},
		{http.MethodGet, "/static/", http.StatusNotFound},
	}
	for _, c := range cases {
		if rec := serve(t, h, c.method, c.path); rec.Code != c.status {
			t.Errorf("%s %s: status %d, want %d", c.method, c.path, rec.Code, c.status)
		}
	}
}

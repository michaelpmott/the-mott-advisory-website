package server

import (
	"net/http"
	"net/url"
	"strings"
)

// canonicalURLs permanently redirects duplicate addresses to the one search
// engines should index: the www host to siteURL, and paths with a trailing
// slash to the path without it. Any other host is served as is, so health
// checks and local development keep working.
func canonicalURLs(siteURL string) func(http.Handler) http.Handler {
	var wwwHost string
	if u, err := url.Parse(siteURL); err == nil && u.Host != "" {
		wwwHost = "www." + u.Host
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				next.ServeHTTP(w, r)
				return
			}
			www := wwwHost != "" && strings.EqualFold(r.Host, wwwHost)
			slash := r.URL.Path != "/" && strings.HasSuffix(r.URL.Path, "/") && !strings.HasPrefix(r.URL.Path, "/static/")
			if !www && !slash {
				next.ServeHTTP(w, r)
				return
			}

			path := r.URL.Path
			if slash {
				path = strings.TrimRight(path, "/")
			}
			// A single leading slash, with the rest escaped by url.URL, keeps
			// a path like //other.com/ from redirecting to another site.
			target := (&url.URL{Path: "/" + strings.TrimLeft(path, "/"), RawQuery: r.URL.RawQuery}).String()
			if www {
				target = siteURL + target
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
		})
	}
}

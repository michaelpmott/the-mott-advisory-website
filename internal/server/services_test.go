package server

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/michaelmott/the_mott_advisory/internal/blog"
	"github.com/michaelmott/the_mott_advisory/internal/config"
	"github.com/michaelmott/the_mott_advisory/internal/content"
)

// liveSite returns a function that fetches a path from a production site.
func liveSite(t *testing.T) func(path string) (int, string) {
	t.Helper()
	h, err := New(config.Config{Env: "production", SiteURL: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	return func(path string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code, rec.Body.String()
	}
}

func TestServicePages(t *testing.T) {
	get := liveSite(t)
	_, home := get("/")
	_, sitemap := get("/sitemap.xml")
	for _, svc := range content.Services {
		code, body := get(svc.Path())
		if code != http.StatusOK {
			t.Errorf("%s: status %d", svc.Path(), code)
		}
		for _, want := range []string{
			"<title>" + pageTitle(svc.PageTitle, "The Mott Advisory") + "</title>",
			`<link rel="canonical" href="https://example.com` + svc.Path() + `">`,
			svc.MetaDescription,
			`"@type":"Service"`,
			`"@type":"BreadcrumbList"`,
		} {
			if !strings.Contains(html.UnescapeString(body), want) {
				t.Errorf("%s missing %q", svc.Path(), want)
			}
		}
		if svc.Topic != "" {
			if _, ok := blog.TopicBySlug(svc.Topic); !ok {
				t.Errorf("%s: unknown topic %q", svc.Path(), svc.Topic)
			}
		}
		if !strings.Contains(home, `href="`+svc.Path()+`"`) {
			t.Errorf("home page doesn't link to %s", svc.Path())
		}
		if !strings.Contains(sitemap, "<loc>https://example.com"+svc.Path()+"</loc>") {
			t.Errorf("sitemap missing %s", svc.Path())
		}
	}
	if code, _ := get("/services/nope"); code != http.StatusNotFound {
		t.Errorf("unknown service: status %d, want 404", code)
	}
}

// TestTopicNextLinks checks that each topic's next step goes to a page, or a
// section of the home page, that exists.
func TestTopicNextLinks(t *testing.T) {
	get := liveSite(t)
	_, home := get("/")
	for _, topic := range blog.Topics {
		if id, ok := strings.CutPrefix(topic.NextURL, "/#"); ok {
			if !strings.Contains(home, `id="`+id+`"`) {
				t.Errorf("%s: home page has no section %q", topic.Slug, id)
			}
		} else if code, _ := get(topic.NextURL); code != http.StatusOK {
			t.Errorf("%s: %s returns %d", topic.Slug, topic.NextURL, code)
		}
	}
	if _, post := get("/blog/the-automation-inventory"); !strings.Contains(post, `href="/services/salesforce-flow-migration"`) {
		t.Error("automation post should link to the Flow migration page")
	}
}

func TestCasesHiddenWhenEmpty(t *testing.T) {
	saved := content.Cases
	defer func() { content.Cases = saved }()
	get := liveSite(t)

	content.Cases = nil
	if _, home := get("/"); strings.Contains(home, `id="results"`) {
		t.Error("case section should be hidden with no cases")
	}
	content.Cases = []content.Case{{Title: "A test case", Problem: "p", Move: "m", Outcome: "o"}}
	if _, home := get("/"); !strings.Contains(home, "A test case") {
		t.Error("case section should show when there are cases")
	}
}

package blog

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{
		"older.md":    {Data: []byte("---\ntitle: Older\ncreated: 2026-01-01\nupdated: 2026-09-15\n---\n\nHello *world*\n")},
		"newer.md":    {Data: []byte("---\ntitle: Newer\ncreated: 2026-06-01\nupdated: 2026-06-01\ndescription: Summary\n---\n\n## Heading\n\n<script>alert(1)</script>\n")},
		"draft.md":    {Data: []byte("---\ntitle: Draft\ncreated: 2026-07-01\nupdated: 2026-07-01\ndraft: true\n---\n\nNot yet\n")},
		"notdraft.md": {Data: []byte("---\ntitle: Not draft\ncreated: 2026-02-01\nupdated: 2026-02-01\ndraft: false\n---\n\nLive\n")},
	}

	s, err := Load(fsys, false)
	if err != nil {
		t.Fatal(err)
	}

	all := s.All()
	if len(all) != 3 || all[0].Slug != "newer" || all[1].Slug != "notdraft" || all[2].Slug != "older" {
		t.Fatalf("want [newer notdraft older], got %+v", all)
	}
	if _, ok := s.Get("draft"); ok {
		t.Error("draft post should not be published")
	}

	newer, _ := s.Get("newer")
	if newer.Description != "Summary" {
		t.Errorf("description = %q", newer.Description)
	}
	if !strings.Contains(string(newer.Body), `<h2 id="heading">Heading</h2>`) {
		t.Errorf("heading not rendered: %s", newer.Body)
	}
	if strings.Contains(string(newer.Body), "<script>") {
		t.Errorf("raw HTML should be stripped: %s", newer.Body)
	}

	preview, err := Load(fsys, true)
	if err != nil {
		t.Fatal(err)
	}
	for slug, want := range map[string]bool{"draft": true, "notdraft": false, "newer": false} {
		if p, ok := preview.Get(slug); !ok || p.Draft != want {
			t.Errorf("with drafts, %s: draft=%v ok=%v; want draft=%v", slug, p.Draft, ok, want)
		}
	}
	if n := len(preview.All()); n != 4 {
		t.Errorf("with drafts, got %d posts, want 4", n)
	}

	older, _ := s.Get("older")
	if got := older.Created.Format(dateLayout) + " " + older.Updated.Format(dateLayout); got != "2026-01-01 2026-09-15" {
		t.Errorf("older created/updated = %s", got)
	}
	if !strings.Contains(string(older.Body), "<em>world</em>") {
		t.Errorf("body not rendered: %s", older.Body)
	}
}

func TestLoadRejectsBadFrontMatter(t *testing.T) {
	cases := map[string]string{
		"missing title":   "---\ncreated: 2026-01-01\nupdated: 2026-01-01\n---\nbody\n",
		"missing created": "---\ntitle: X\nupdated: 2026-01-01\n---\nbody\n",
		"missing updated": "---\ntitle: X\ncreated: 2026-01-01\n---\nbody\n",
		"updated first":   "---\ntitle: X\ncreated: 2026-02-01\nupdated: 2026-01-01\n---\nbody\n",
		"bad date":        "---\ntitle: X\ncreated: Jan 1\nupdated: 2026-01-01\n---\nbody\n",
		"bad draft":       "---\ntitle: X\ncreated: 2026-01-01\nupdated: 2026-01-01\ndraft: yes please\n---\nbody\n",
		"no front matter": "just body\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(fstest.MapFS{"p.md": {Data: []byte(src)}}, false); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

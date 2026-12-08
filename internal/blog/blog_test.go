package blog

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	sitecontent "github.com/michaelmott/the_mott_advisory/content"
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
	// older was created first but updated last, so it leads.
	if len(all) != 3 || all[0].Slug != "older" || all[1].Slug != "newer" || all[2].Slug != "notdraft" {
		t.Fatalf("want [older newer notdraft], got %+v", all)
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

func TestLinksRelatedAndReadingTime(t *testing.T) {
	long := strings.Repeat("word ", 500)
	fsys := fstest.MapFS{
		"a.md":     {Data: []byte("---\ntitle: A\ncreated: 2026-01-01\nupdated: 2026-01-01\n---\n\nSee [c](/blog/c) and [gone](/blog/gone).\n")},
		"b.md":     {Data: []byte("---\ntitle: B\ncreated: 2026-03-01\nupdated: 2026-03-01\n---\n\n" + long + "\n")},
		"c.md":     {Data: []byte("---\ntitle: C\ncreated: 2026-02-01\nupdated: 2026-02-01\n---\n\nSee [draft](/blog/draft).\n")},
		"draft.md": {Data: []byte("---\ntitle: D\ncreated: 2026-04-01\nupdated: 2026-04-01\ndraft: true\n---\n\nNot yet\n")},
	}
	s, err := Load(fsys, false)
	if err != nil {
		t.Fatal(err)
	}

	a, _ := s.Get("a")
	if strings.Join(a.Links, ",") != "c,gone" {
		t.Errorf("a links = %v", a.Links)
	}
	if a.ReadingMinutes != 1 {
		t.Errorf("a reading minutes = %d, want 1", a.ReadingMinutes)
	}
	if b, _ := s.Get("b"); b.ReadingMinutes != 3 {
		t.Errorf("b reading minutes = %d, want 3", b.ReadingMinutes)
	}

	var got []string
	for _, p := range s.Related("a", 2) {
		got = append(got, p.Slug)
	}
	if strings.Join(got, ",") != "c,b" {
		t.Errorf("related to a = %v, want [c b] (linked first, then newest)", got)
	}

	broken := s.BrokenLinks()
	if strings.Join(broken["a"], ",") != "gone" || strings.Join(broken["c"], ",") != "draft" || len(broken) != 2 {
		t.Errorf("broken links = %v", broken)
	}
}

// TestPublishedPostsLinkOnlyToPublishedPosts checks the real posts: on the
// live site, a link to a draft or a missing post would 404. Publish the
// linked post first, or remove the link.
func TestPublishedPostsLinkOnlyToPublishedPosts(t *testing.T) {
	posts, err := fs.Sub(sitecontent.BlogFS, "blog")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(posts, false)
	if err != nil {
		t.Fatal(err)
	}
	for slug, links := range s.BrokenLinks() {
		t.Errorf("published post %s links to unpublished or missing posts: %v", slug, links)
	}
}

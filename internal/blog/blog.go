// Package blog loads Markdown blog posts and renders them to HTML.
//
// A post is a Markdown file with YAML front matter:
//
//	---
//	title: My post
//	created: 2026-12-03
//	updated: 2026-12-10
//	description: One-line summary for the index and meta tags.
//	draft: true
//	topic: automation
//	cta: Optional heading for the call to action at the end
//	---
//
// created is when the post was first published and updated is when it last
// changed in a way worth telling readers about. Both are required, and updated
// can't be before created. A post without draft is published. topic is
// optional and must be one of the slugs in Topics; it sets the post's call to
// action, which cta, also optional, can override with its own heading.
//
// The file name (minus .md) becomes the post's URL slug.
package blog

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

const dateLayout = "2006-01-02"

// wordsPerMinute is a typical adult reading speed for non-fiction.
const wordsPerMinute = 230

// blogLink matches links from one post to another in rendered HTML.
var blogLink = regexp.MustCompile(`href="/blog/([a-z0-9-]+)"`)

type Post struct {
	Slug        string
	Title       string
	Description string
	Created     time.Time
	Updated     time.Time
	Body        template.HTML
	Draft       bool
	// ReadingMinutes is the estimated time to read the post, at least 1.
	ReadingMinutes int
	// Links are the slugs of other posts this post links to.
	Links []string
	// Topic is the post's subject. Its Slug is empty when the post has none.
	Topic Topic
	// CTA overrides the topic's call-to-action heading when set.
	CTA string
}

// CTAHeading is the heading of the call to action shown after the post.
// Empty means the site's generic one.
func (p Post) CTAHeading() string {
	if p.CTA != "" {
		return p.CTA
	}
	return p.Topic.CTAHeading
}

// Store holds the posts it was loaded with, most recently updated first.
type Store struct {
	posts  []Post
	bySlug map[string]Post
}

// Load reads every *.md file at the root of fsys. Drafts are skipped unless
// includeDrafts is set, as it is in development so posts can be reviewed on
// the site before they are published. A post with missing or malformed front
// matter is an error, so mistakes surface at startup rather than as a broken
// page.
func Load(fsys fs.FS, includeDrafts bool) (*Store, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Typographer, meta.Meta),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)

	files, err := fs.Glob(fsys, "*.md")
	if err != nil {
		return nil, err
	}

	s := &Store{bySlug: make(map[string]Post)}
	for _, name := range files {
		post, err := parse(md, fsys, name)
		if err != nil {
			return nil, fmt.Errorf("blog post %s: %w", name, err)
		}
		if post.Draft && !includeDrafts {
			continue
		}
		s.posts = append(s.posts, post)
		s.bySlug[post.Slug] = post
	}

	sort.Slice(s.posts, func(i, j int) bool {
		a, b := s.posts[i], s.posts[j]
		if !a.Updated.Equal(b.Updated) {
			return a.Updated.After(b.Updated)
		}
		if !a.Created.Equal(b.Created) {
			return a.Created.After(b.Created)
		}
		return a.Slug < b.Slug
	})
	return s, nil
}

func parse(md goldmark.Markdown, fsys fs.FS, name string) (Post, error) {
	src, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Post{}, err
	}

	var buf bytes.Buffer
	ctx := parser.NewContext()
	if err := md.Convert(src, &buf, parser.WithContext(ctx)); err != nil {
		return Post{}, err
	}
	fm, err := meta.TryGet(ctx)
	if err != nil {
		return Post{}, fmt.Errorf("front matter: %w", err)
	}

	post := Post{
		Slug:        strings.TrimSuffix(path.Base(name), ".md"),
		Title:       str(fm["title"]),
		Description: str(fm["description"]),
		Body:        template.HTML(buf.String()),
	}
	post.ReadingMinutes = readingMinutes(src)
	for _, m := range blogLink.FindAllStringSubmatch(buf.String(), -1) {
		post.Links = append(post.Links, m[1])
	}
	if post.Title == "" {
		return Post{}, fmt.Errorf("front matter needs a title")
	}
	if post.Created, err = parseDate(fm, "created"); err != nil {
		return Post{}, err
	}
	if post.Updated, err = parseDate(fm, "updated"); err != nil {
		return Post{}, err
	}
	if post.Updated.Before(post.Created) {
		return Post{}, fmt.Errorf("updated %s is before created %s", post.Updated.Format(dateLayout), post.Created.Format(dateLayout))
	}
	if slug := str(fm["topic"]); slug != "" {
		t, ok := TopicBySlug(slug)
		if !ok {
			return Post{}, fmt.Errorf("unknown topic %q", slug)
		}
		post.Topic = t
	}
	post.CTA = str(fm["cta"])
	if v, ok := fm["draft"]; ok {
		if post.Draft, ok = v.(bool); !ok {
			return Post{}, fmt.Errorf("draft must be true or false, got %v", v)
		}
	}
	return post, nil
}

// readingMinutes estimates reading time from the Markdown body, leaving out
// the front matter.
func readingMinutes(src []byte) int {
	body := string(src)
	if rest, ok := strings.CutPrefix(body, "---"); ok {
		if _, after, ok := strings.Cut(rest, "\n---"); ok {
			body = after
		}
	}
	return max(1, (len(strings.Fields(body))+wordsPerMinute-1)/wordsPerMinute)
}

func parseDate(fm map[string]any, key string) (time.Time, error) {
	t, err := time.Parse(dateLayout, str(fm[key]))
	if err != nil {
		return time.Time{}, fmt.Errorf("front matter needs %s as YYYY-MM-DD: %w", key, err)
	}
	return t, nil
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// All returns the loaded posts, most recently updated first, then newest
// created, then by slug so the order is stable.
func (s *Store) All() []Post { return s.posts }

// Related returns up to n other posts to suggest after the post with the
// given slug: posts it links to first, then others in its topic, then the
// rest, each group in the store's order.
func (s *Store) Related(slug string, n int) []Post {
	var out []Post
	seen := map[string]bool{slug: true}
	add := func(p Post) {
		if len(out) < n && !seen[p.Slug] {
			seen[p.Slug] = true
			out = append(out, p)
		}
	}
	if p, ok := s.bySlug[slug]; ok {
		for _, l := range p.Links {
			if linked, ok := s.bySlug[l]; ok {
				add(linked)
			}
		}
		if p.Topic.Slug != "" {
			for _, other := range s.ByTopic(p.Topic.Slug) {
				add(other)
			}
		}
	}
	for _, p := range s.posts {
		add(p)
	}
	return out
}

// ByTopic returns the loaded posts in the topic with the given slug.
func (s *Store) ByTopic(slug string) []Post {
	var out []Post
	for _, p := range s.posts {
		if p.Topic.Slug == slug {
			out = append(out, p)
		}
	}
	return out
}

// TopicsInUse returns the topics that have at least one loaded post, in the
// order of Topics.
func (s *Store) TopicsInUse() []Topic {
	var out []Topic
	for _, t := range Topics {
		if len(s.ByTopic(t.Slug)) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// BrokenLinks reports, for each loaded post, the slugs it links to that
// aren't loaded. On the live site, where drafts aren't loaded, these are
// links that would 404.
func (s *Store) BrokenLinks() map[string][]string {
	broken := make(map[string][]string)
	for _, p := range s.posts {
		for _, l := range p.Links {
			if _, ok := s.bySlug[l]; !ok {
				broken[p.Slug] = append(broken[p.Slug], l)
			}
		}
	}
	return broken
}

// Get returns the loaded post with the given slug.
func (s *Store) Get(slug string) (Post, bool) {
	p, ok := s.bySlug[slug]
	return p, ok
}

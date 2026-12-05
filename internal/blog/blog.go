// Package blog loads Markdown blog posts and renders them to HTML.
//
// A post is a Markdown file with YAML front matter:
//
//	---
//	title: My post
//	date: 2026-12-03
//	description: One-line summary for the index and meta tags.
//	draft: true
//	---
//
// A post without draft is published.
//
// The file name (minus .md) becomes the post's URL slug.
package blog

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

const dateLayout = "2006-01-02"

type Post struct {
	Slug        string
	Title       string
	Description string
	Date        time.Time
	Body        template.HTML
	Draft       bool
}

// Store holds the posts it was loaded with, newest first.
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

	sort.Slice(s.posts, func(i, j int) bool { return s.posts[i].Date.After(s.posts[j].Date) })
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
	if post.Title == "" {
		return Post{}, fmt.Errorf("front matter needs a title")
	}
	post.Date, err = time.Parse(dateLayout, str(fm["date"]))
	if err != nil {
		return Post{}, fmt.Errorf("front matter needs a date as YYYY-MM-DD: %w", err)
	}
	if v, ok := fm["draft"]; ok {
		if post.Draft, ok = v.(bool); !ok {
			return Post{}, fmt.Errorf("draft must be true or false, got %v", v)
		}
	}
	return post, nil
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// All returns the loaded posts, newest first.
func (s *Store) All() []Post { return s.posts }

// Get returns the loaded post with the given slug.
func (s *Store) Get(slug string) (Post, bool) {
	p, ok := s.bySlug[slug]
	return p, ok
}

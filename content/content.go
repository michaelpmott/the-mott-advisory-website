// Package content embeds the site's Markdown content so it ships inside the binary.
package content

import "embed"

// BlogFS holds the blog posts. Each post is blog/<slug>.md.
//
//go:embed blog/*.md
var BlogFS embed.FS

// Package web holds the site's embedded templates and static assets.
package web

import "embed"

//go:embed templates/*.html
var TemplateFS embed.FS

//go:embed static
var StaticFS embed.FS

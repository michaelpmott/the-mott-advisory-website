// Package server wires up HTTP routes, middleware, and template rendering.
package server

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/michaelmott/the_mott_advisory/internal/config"
	"github.com/michaelmott/the_mott_advisory/internal/content"
	"github.com/michaelmott/the_mott_advisory/web"
)

type Server struct {
	cfg  config.Config
	tmpl *template.Template
}

// New parses templates and returns the site's HTTP handler.
func New(cfg config.Config) (http.Handler, error) {
	funcs := template.FuncMap{"inc": func(i int) int { return i + 1 }}
	tmpl, err := template.New("").Funcs(funcs).ParseFS(web.TemplateFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	staticRoot, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		return nil, fmt.Errorf("static fs: %w", err)
	}

	s := &Server{cfg: cfg, tmpl: tmpl}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	r.Get("/", s.handleHome)
	r.Get("/healthz", handleHealth)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticRoot))))

	return r, nil
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, "layout", content.Home(s.cfg.ContactEmail))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

// render executes a template into a buffer first so a failed render
// doesn't send a partial page with a 200 status.
func (s *Server) render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

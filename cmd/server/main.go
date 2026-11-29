package main

import (
	"log"
	"net/http"
	"time"

	"github.com/michaelmott/the_mott_advisory/internal/config"
	"github.com/michaelmott/the_mott_advisory/internal/server"
)

func main() {
	cfg := config.Load()

	handler, err := server.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("listening on http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}

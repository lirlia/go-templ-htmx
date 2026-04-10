package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"go-templ-htmx-admin/internal/app"
	sqlstore "go-templ-htmx-admin/internal/store/sqlite"
)

func main() {
	addr := env("ADDR", ":8080")

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// (no local CSS assets; UIはBootstrap CDN)

	dbURL := env("DATABASE_URL", "file:app.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	store, err := sqlstore.Open(dbURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer func() { _ = store.Close() }()

	// HTML UI (templ + htmx).
	ui := app.NewServer(store, []byte(env("APP_SECRET", "dev-secret-change-me")))
	ui.RegisterRoutes(r)

	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}


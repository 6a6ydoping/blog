package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

//go:embed admin/index.html
var adminHTML embed.FS

//go:embed dist
var reactFS embed.FS

func main() {
	dbPath := env("DB_PATH", "data.db")
	if err := initDB(dbPath); err != nil {
		log.Fatalf("initDB: %v", err)
	}
	defer database.Close()

	if env("ADMIN_PASSWORD", "admin") == "admin" {
		log.Println("⚠️  ADMIN_PASSWORD not set — using default 'admin'. Set ADMIN_PASSWORD env var in production.")
	}

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:4173"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}))

	// Public API
	r.Get("/api/posts", listPosts)
	r.Get("/api/posts/{slug}", getPost)
	r.Get("/api/quotes", listQuotes)
	r.Get("/api/about", getAbout)

	// Admin API
	r.Route("/api/admin", func(r chi.Router) {
		r.Post("/login", adminLogin)
		r.Group(func(r chi.Router) {
			r.Use(requireAuth)
			r.Get("/posts", adminListPosts)
			r.Post("/posts", adminCreatePost)
			r.Put("/posts/{id}", adminUpdatePost)
			r.Delete("/posts/{id}", adminDeletePost)
			r.Get("/quotes", adminListQuotes)
			r.Post("/quotes", adminCreateQuote)
			r.Put("/quotes/{id}", adminUpdateQuote)
			r.Delete("/quotes/{id}", adminDeleteQuote)
			r.Get("/about", adminGetAbout)
			r.Put("/about", adminUpdateAbout)
		})
	})

	// Admin panel UI
	r.Get("/admin", func(w http.ResponseWriter, r *http.Request) {
		data, _ := adminHTML.ReadFile("admin/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	// React SPA — catch-all, must be last
	r.Handle("/*", spaHandler())

	addr := env("ADDR", ":8081")
	log.Printf("server listening on %s", addr)
	log.Printf("admin panel → http://localhost%s/admin", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func spaHandler() http.HandlerFunc {
	sub, _ := fs.Sub(reactFS, "dist")
	fileServer := http.FileServer(http.FS(sub))
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(sub, path); err != nil {
			// Unknown path — let React Router handle it
			data, _ := fs.ReadFile(sub, "index.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(data)
			return
		}
		fileServer.ServeHTTP(w, r)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// ── Auth ──────────────────────────────────────────────────────────────────────

var (
	sessionToken  string
	sessionExpiry time.Time
	sessionMu     sync.Mutex
)

func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		sessionMu.Lock()
		valid := token != "" && token == sessionToken && time.Now().Before(sessionExpiry)
		sessionMu.Unlock()
		if !valid {
			respondError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func adminLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if body.Password != env("ADMIN_PASSWORD", "admin") {
		respondError(w, http.StatusUnauthorized, "wrong password")
		return
	}
	b := make([]byte, 32)
	rand.Read(b)
	token := hex.EncodeToString(b)
	sessionMu.Lock()
	sessionToken = token
	sessionExpiry = time.Now().Add(24 * time.Hour)
	sessionMu.Unlock()
	respondJSON(w, http.StatusOK, map[string]string{"token": token})
}

// ── Public handlers ───────────────────────────────────────────────────────────

func listPosts(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	posts, err := queryPosts(r.Context(), category)
	if err != nil {
		log.Printf("listPosts: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	respondJSON(w, http.StatusOK, posts)
}

func getPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var p Post
	err := database.QueryRowContext(r.Context(),
		`SELECT id, slug, title, excerpt, content, category, date, created_at, updated_at FROM posts WHERE slug=?`, slug,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.Content, &p.Category, &p.Date, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func listQuotes(w http.ResponseWriter, r *http.Request) {
	rows, err := database.QueryContext(r.Context(), `SELECT id, text, author, created_at FROM quotes ORDER BY created_at DESC`)
	if err != nil {
		log.Printf("listQuotes: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()
	quotes := []Quote{}
	for rows.Next() {
		var q Quote
		if err := rows.Scan(&q.ID, &q.Text, &q.Author, &q.CreatedAt); err != nil {
			continue
		}
		quotes = append(quotes, q)
	}
	respondJSON(w, http.StatusOK, quotes)
}

func getAbout(w http.ResponseWriter, r *http.Request) {
	var value string
	database.QueryRowContext(r.Context(), `SELECT value FROM settings WHERE key='about'`).Scan(&value)
	respondJSON(w, http.StatusOK, map[string]string{"value": value})
}

// ── Admin handlers ────────────────────────────────────────────────────────────

func adminListPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := queryPosts(r.Context(), "")
	if err != nil {
		log.Printf("adminListPosts: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	respondJSON(w, http.StatusOK, posts)
}

func adminCreatePost(w http.ResponseWriter, r *http.Request) {
	var in PostInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if in.Title == "" || in.Slug == "" || in.Date == "" {
		respondError(w, http.StatusBadRequest, "title, slug and date are required")
		return
	}
	res, err := database.ExecContext(r.Context(),
		`INSERT INTO posts (slug, title, excerpt, content, category, date) VALUES (?, ?, ?, ?, ?, ?)`,
		in.Slug, in.Title, in.Excerpt, in.Content, in.Category, in.Date,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			respondError(w, http.StatusConflict, "slug already exists")
			return
		}
		log.Printf("adminCreatePost: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	id, _ := res.LastInsertId()
	var p Post
	database.QueryRowContext(r.Context(),
		`SELECT id, slug, title, excerpt, content, category, date, created_at, updated_at FROM posts WHERE id=?`, id,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.Content, &p.Category, &p.Date, &p.CreatedAt, &p.UpdatedAt)
	respondJSON(w, http.StatusCreated, p)
}

func adminUpdatePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in PostInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	res, err := database.ExecContext(r.Context(),
		`UPDATE posts SET slug=?, title=?, excerpt=?, content=?, category=?, date=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		in.Slug, in.Title, in.Excerpt, in.Content, in.Category, in.Date, id,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			respondError(w, http.StatusConflict, "slug already exists")
			return
		}
		log.Printf("adminUpdatePost: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}
	var p Post
	database.QueryRowContext(r.Context(),
		`SELECT id, slug, title, excerpt, content, category, date, created_at, updated_at FROM posts WHERE id=?`, id,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.Content, &p.Category, &p.Date, &p.CreatedAt, &p.UpdatedAt)
	respondJSON(w, http.StatusOK, p)
}

func adminDeletePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	res, err := database.ExecContext(r.Context(), `DELETE FROM posts WHERE id=?`, id)
	if err != nil {
		log.Printf("adminDeletePost: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondError(w, http.StatusNotFound, "post not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func adminListQuotes(w http.ResponseWriter, r *http.Request) {
	listQuotes(w, r)
}

func adminCreateQuote(w http.ResponseWriter, r *http.Request) {
	var in QuoteInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if in.Text == "" {
		respondError(w, http.StatusBadRequest, "text is required")
		return
	}
	res, err := database.ExecContext(r.Context(), `INSERT INTO quotes (text, author) VALUES (?, ?)`, in.Text, in.Author)
	if err != nil {
		log.Printf("adminCreateQuote: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	id, _ := res.LastInsertId()
	var q Quote
	database.QueryRowContext(r.Context(),
		`SELECT id, text, author, created_at FROM quotes WHERE id=?`, id,
	).Scan(&q.ID, &q.Text, &q.Author, &q.CreatedAt)
	respondJSON(w, http.StatusCreated, q)
}

func adminUpdateQuote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in QuoteInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	res, err := database.ExecContext(r.Context(), `UPDATE quotes SET text=?, author=? WHERE id=?`, in.Text, in.Author, id)
	if err != nil {
		log.Printf("adminUpdateQuote: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondError(w, http.StatusNotFound, "quote not found")
		return
	}
	var q Quote
	database.QueryRowContext(r.Context(),
		`SELECT id, text, author, created_at FROM quotes WHERE id=?`, id,
	).Scan(&q.ID, &q.Text, &q.Author, &q.CreatedAt)
	respondJSON(w, http.StatusOK, q)
}

func adminDeleteQuote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	res, err := database.ExecContext(r.Context(), `DELETE FROM quotes WHERE id=?`, id)
	if err != nil {
		log.Printf("adminDeleteQuote: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondError(w, http.StatusNotFound, "quote not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func adminGetAbout(w http.ResponseWriter, r *http.Request) {
	getAbout(w, r)
}

func adminUpdateAbout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request")
		return
	}
	_, err := database.ExecContext(r.Context(),
		`UPDATE settings SET value=?, updated_at=CURRENT_TIMESTAMP WHERE key='about'`, body.Value,
	)
	if err != nil {
		log.Printf("adminUpdateAbout: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"value": body.Value})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func queryPosts(ctx context.Context, category string) ([]Post, error) {
	var rows interface {
		Next() bool
		Scan(...any) error
		Close() error
	}
	var err error
	if category != "" {
		rows, err = database.QueryContext(ctx,
			`SELECT id, slug, title, excerpt, content, category, date, created_at, updated_at FROM posts WHERE category=? ORDER BY date DESC`,
			category,
		)
	} else {
		rows, err = database.QueryContext(ctx,
			`SELECT id, slug, title, excerpt, content, category, date, created_at, updated_at FROM posts ORDER BY date DESC`,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := []Post{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.Content, &p.Category, &p.Date, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// healthTimeout is how long the database may take to answer a health request.
const healthTimeout = 2 * time.Second

// Database is what the health answer needs to know about the database.
type Database interface {
	// Ping returns an error if the database does not answer.
	Ping(ctx context.Context) error
}

// NewHandler returns all addresses that the server answers. Without a web client, it answers only the API.
func NewHandler(database Database, client *WebClient) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health(database))
	if client != nil {
		client.register(mux)
	}
	return mux
}

func health(database Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if err := database.Ping(ctx); err != nil {
			slog.Warn("database unavailable", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"status":"database unavailable"}`)
			return
		}
		io.WriteString(w, `{"status":"ok"}`)
	}
}

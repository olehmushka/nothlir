package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
)

type databaseFunc func(context.Context) error

func (f databaseFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestHealth(t *testing.T) {
	tests := []struct {
		name     string
		database databaseFunc
		code     int
		body     string
	}{
		{"database answers", func(context.Context) error { return nil },
			http.StatusOK, `{"status":"ok"}`},
		{"database refuses", func(context.Context) error { return errors.New("refused") },
			http.StatusServiceUnavailable, `{"status":"database unavailable"}`},
		{"database is silent", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
			http.StatusServiceUnavailable, `{"status":"database unavailable"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The clock in the bubble is not real, so the silent database takes no time.
			synctest.Test(t, func(t *testing.T) {
				answer := httptest.NewRecorder()
				httpserver.NewHandler(tt.database, nil, nil, nil, nil).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/api/health", nil))

				if answer.Code != tt.code {
					t.Errorf("status = %d, want %d", answer.Code, tt.code)
				}
				if got := answer.Body.String(); got != tt.body {
					t.Errorf("body = %s, want %s", got, tt.body)
				}
				if got := answer.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("content type = %q", got)
				}
			})
		})
	}
}

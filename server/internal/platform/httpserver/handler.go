package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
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
	messages := newAPIHandler(apiServer{database: database})
	pages := http.NewServeMux()
	if client != nil {
		client.register(pages)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAPI(r.URL.Path) {
			messages.ServeHTTP(w, r)
			return
		}
		pages.ServeHTTP(w, r)
	})
}

// apiServer answers the messages of api/openapi.yaml.
type apiServer struct {
	database Database
}

func (s apiServer) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	if err := s.database.Ping(ctx); err != nil {
		slog.Warn("database unavailable", "error", err)
		return api.GetHealth503JSONResponse{Status: api.DatabaseUnavailable}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

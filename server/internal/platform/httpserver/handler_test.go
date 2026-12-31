package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
)

func TestHealth(t *testing.T) {
	answer := httptest.NewRecorder()
	httpserver.NewHandler().ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if answer.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", answer.Code)
	}
	if got := answer.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
	if got := answer.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}
}

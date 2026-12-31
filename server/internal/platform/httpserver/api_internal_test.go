package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
)

type brokenServer struct{ api.StrictServerInterface }

func (brokenServer) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return nil, errors.New("a text that nobody may see")
}

func TestMAP011UnexpectedErrorHasACodeAndNoText(t *testing.T) {
	answer := httptest.NewRecorder()
	newAPIHandler(brokenServer{}).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if answer.Code != http.StatusInternalServerError || answer.Body.String() != `{"code":"internal_error"}` {
		t.Errorf("answer = %d %s", answer.Code, answer.Body)
	}
}

// This test calls the error handlers of the generated code itself, so it does not depend on any message.
func TestMAP011WrongRequestHasACodeAndNoText(t *testing.T) {
	handlers := map[string]func(http.ResponseWriter, *http.Request, error){
		"parameter": routeOptions(http.NewServeMux()).ErrorHandlerFunc,
		"body":      messageOptions().RequestErrorHandlerFunc,
	}
	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			answer := httptest.NewRecorder()
			handler(answer, httptest.NewRequest(http.MethodPost, "/api/health", nil), errors.New("a text that nobody may see"))

			if answer.Code != http.StatusBadRequest || answer.Body.String() != `{"code":"bad_request"}` {
				t.Errorf("answer = %d %s", answer.Code, answer.Body)
			}
		})
	}
}

package httpserver_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
)

func wantError(t *testing.T, answer *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if answer.Code != status {
		t.Errorf("status = %d, want %d", answer.Code, status)
	}
	// The comparison is exact, so that a text for users can't be next to the code.
	if got, want := answer.Body.String(), `{"code":"`+code+`"}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if got := answer.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}
}

// bothHandlers returns the handler with and without a web client, because both must answer the API in the same way.
func bothHandlers(t *testing.T) map[string]http.Handler {
	t.Helper()
	return map[string]http.Handler{
		"with a web client":    webHandler(t, webFolder(t)),
		"without a web client": httpserver.NewHandler(databaseFunc(func(context.Context) error { return nil }), nil, nil, nil, nil),
	}
}

func TestMAP011APIErrorsHaveACodeAndNoText(t *testing.T) {
	tests := []struct {
		method, target string
		status         int
		code           string
	}{
		{http.MethodGet, "/api", http.StatusNotFound, "not_found"},
		{http.MethodGet, "/api/", http.StatusNotFound, "not_found"},
		{http.MethodGet, "/api/unknown", http.StatusNotFound, "not_found"},
		{http.MethodPost, "/api/unknown", http.StatusNotFound, "not_found"},
		{http.MethodGet, "/api//unknown", http.StatusNotFound, "not_found"},
		{http.MethodGet, "/api/health/more", http.StatusNotFound, "not_found"},
		{http.MethodPost, "/api/health", http.StatusMethodNotAllowed, "method_not_allowed"},
	}
	for name, handler := range bothHandlers(t) {
		for _, tt := range tests {
			t.Run(name+" "+tt.method+" "+tt.target, func(t *testing.T) {
				answer := ask(handler, tt.method, tt.target, nil)
				wantError(t, answer, tt.status, tt.code)
				if tt.status == http.StatusMethodNotAllowed && answer.Header().Get("Allow") != "GET, HEAD" {
					t.Errorf("allow = %q", answer.Header().Get("Allow"))
				}
			})
		}
	}
}

// The address of the health answer changes no data. So a request that is let through gets the answer "method not allowed".
func TestChangeFromThePageOfAnotherWebsiteIsRefused(t *testing.T) {
	const host = "127.0.0.1:8080"
	tests := []struct {
		name   string
		header http.Header
		passes bool
	}{
		{"another website", http.Header{"Sec-Fetch-Site": {"cross-site"}, "Origin": {"https://example.com"}}, false},
		{"another port of this computer", http.Header{"Sec-Fetch-Site": {"same-site"}, "Origin": {"http://127.0.0.1:9999"}}, false},
		{"another website in an old browser", http.Header{"Origin": {"https://example.com"}}, false},
		{"a page without an origin", http.Header{"Origin": {"null"}}, false},
		{"our page", http.Header{"Sec-Fetch-Site": {"same-origin"}, "Origin": {"http://" + host}}, true},
		{"our page in an old browser", http.Header{"Origin": {"http://" + host}}, true},
		// Vite changes the host, but not the origin.
		{"our page through Vite", http.Header{"Sec-Fetch-Site": {"same-origin"}, "Origin": {"http://localhost:5173"}}, true},
		{"a program that is not a browser", nil, true},
	}
	for name, handler := range bothHandlers(t) {
		for _, tt := range tests {
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
				t.Run(name+" "+tt.name+" "+method, func(t *testing.T) {
					answer := ask(handler, method, "http://"+host+"/api/health", tt.header)
					if tt.passes {
						wantError(t, answer, http.StatusMethodNotAllowed, "method_not_allowed")
					} else {
						wantError(t, answer, http.StatusForbidden, "cross_origin")
					}
				})
			}
		}
	}
}

package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/oapi-codegen/runtime"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
)

// jsonCodec replaces the default of the generated code. The default ends each answer with a new line, and accepts
// a request with more data after its JSON.
type jsonCodec struct{ runtime.StdJSONCodec }

func init() {
	runtime.SetJSONCodec(jsonCodec{})
}

// isAPI says if the address belongs to the API, and not to the web client.
func isAPI(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

// newAPIHandler answers all addresses of the API. Every error is JSON with a code.
func newAPIHandler(server api.StrictServerInterface) http.Handler {
	mux := http.NewServeMux()
	api.HandlerWithOptions(api.NewStrictHandlerWithOptions(server, nil, messageOptions()), routeOptions(mux))

	// There is no sign-in yet, so without this any website could change the data through the browser of the owner.
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusForbidden, api.CrossOrigin)
	}))
	return protection.Handler(withErrorCodes(mux))
}

// routeOptions replaces the answer of the generated code to a wrong parameter, which is an English text.
func routeOptions(mux *http.ServeMux) api.StdHTTPServerOptions {
	return api.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: refuseRequest}
}

// messageOptions replaces the answers of the generated code to a wrong body and to an unexpected error.
func messageOptions() api.StrictHTTPServerOptions {
	return api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: refuseRequest,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("cannot answer", "method", r.Method, "path", r.URL.Path, "error", err)
			writeError(w, http.StatusInternalServerError, api.InternalError)
		},
	}
}

func refuseRequest(w http.ResponseWriter, r *http.Request, err error) {
	slog.Warn("wrong request", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusBadRequest, api.BadRequest)
}

// withErrorCodes replaces the English texts that the mux sends for an unknown address and a wrong method.
func withErrorCodes(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		// Only the answer of the mux says which of the two errors it is.
		answer := discardedAnswer{header: http.Header{}}
		handler.ServeHTTP(&answer, r)
		if answer.status == http.StatusMethodNotAllowed {
			w.Header()["Allow"] = answer.header["Allow"]
			writeError(w, http.StatusMethodNotAllowed, api.MethodNotAllowed)
			return
		}
		writeError(w, http.StatusNotFound, api.NotFound)
	})
}

// discardedAnswer keeps the status and the header, and drops the body.
type discardedAnswer struct {
	header http.Header
	status int
}

func (a *discardedAnswer) Header() http.Header            { return a.header }
func (a *discardedAnswer) WriteHeader(status int)         { a.status = status }
func (a *discardedAnswer) Write(body []byte) (int, error) { return len(body), nil }

func writeError(w http.ResponseWriter, status int, code api.ErrorCode) {
	body, err := json.Marshal(api.Error{Code: code})
	if err != nil {
		// This can't happen, because the code is only a string.
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

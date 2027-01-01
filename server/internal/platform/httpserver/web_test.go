package httpserver_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
)

const (
	page   = "<!doctype html><title>page</title>"
	script = "console.log('script')"
	secret = "outside the folder"
)

func write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// webFolder makes a small built client, and a secret file next to its folder.
func webFolder(t *testing.T) string {
	t.Helper()
	parent := t.TempDir()
	folder := filepath.Join(parent, "web")
	write(t, filepath.Join(parent, "secret.txt"), secret)
	write(t, filepath.Join(folder, "index.html"), page)
	write(t, filepath.Join(folder, "icon.svg"), "<svg/>")
	write(t, filepath.Join(folder, "assets", "index-abc123.js"), script)
	return folder
}

func webHandler(t *testing.T, folder string) http.Handler {
	t.Helper()
	client, err := httpserver.OpenWebClient(folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return httpserver.NewHandler(databaseFunc(func(context.Context) error { return nil }), nil, nil, nil, client)
}

func ask(handler http.Handler, method, target string, header http.Header) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	for name, values := range header {
		request.Header[name] = values
	}
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, request)
	return answer
}

func TestWebClientAnswers(t *testing.T) {
	const (
		html  = "text/html; charset=utf-8"
		again = "no-cache"
		aYear = "public, max-age=31536000, immutable"
	)
	tests := []struct {
		target, body, contentType, cache string
	}{
		{"/", page, html, again},
		{"/trees/1", page, html, again},
		{"/trees/index.html", page, html, again},
		{"/index.html", page, html, again},
		{"/icon.svg", "<svg/>", "image/svg+xml", again},
		{"/assets/index-abc123.js", script, "text/javascript; charset=utf-8", aYear},
		{"/api/health", `{"status":"ok"}`, "application/json", ""},
	}
	handler := webHandler(t, webFolder(t))
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			answer := ask(handler, http.MethodGet, tt.target, nil)
			if answer.Code != http.StatusOK || answer.Body.String() != tt.body {
				t.Errorf("answer = %d %s, want 200 %s", answer.Code, answer.Body, tt.body)
			}
			if got := answer.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("content type = %q, want %q", got, tt.contentType)
			}
			if got := answer.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("cache = %q, want %q", got, tt.cache)
			}
		})
	}
}

func TestUnknownAPIAddressOrAssetIsNotFound(t *testing.T) {
	handler := webHandler(t, webFolder(t))
	for _, target := range []string{"/api/", "/api/unknown", "/api/health/more", "/assets/", "/assets/missing.js"} {
		answer := ask(handler, http.MethodGet, target, nil)
		if answer.Code != http.StatusNotFound || strings.Contains(answer.Body.String(), page) {
			t.Errorf("%s: answer = %d %s, want 404 without the page", target, answer.Code, answer.Body)
		}
		// A browser must not keep the answer, because the file can appear later.
		if got := answer.Header().Get("Cache-Control"); got != "" {
			t.Errorf("%s: cache = %q", target, got)
		}
	}
}

func TestWrongMethodIsRefused(t *testing.T) {
	handler := webHandler(t, webFolder(t))
	for _, target := range []string{"/", "/api/health"} {
		if answer := ask(handler, http.MethodPost, target, nil); answer.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status = %d, want 405", target, answer.Code)
		}
	}
}

// The file time stays the same here, as it can when a build sets all file times to one value.
func TestBrowserSeesNewPage(t *testing.T) {
	folder := webFolder(t)
	handler := webHandler(t, folder)
	name := filepath.Join(folder, "index.html")
	before, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	first := ask(handler, http.MethodGet, "/", nil)
	known := http.Header{"If-None-Match": {first.Header().Get("ETag")}}
	if modified := first.Header().Get("Last-Modified"); modified != "" {
		known.Set("If-Modified-Since", modified)
	}
	if answer := ask(handler, http.MethodGet, "/", known); answer.Code != http.StatusNotModified {
		t.Errorf("same page: status = %d, want 304", answer.Code)
	}

	write(t, name, "new page")
	if err := os.Chtimes(name, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	if answer := ask(handler, http.MethodGet, "/", known); answer.Code != http.StatusOK || answer.Body.String() != "new page" {
		t.Errorf("new page: answer = %d %s", answer.Code, answer.Body)
	}
}

func TestFilesOutsideTheFolderAreNeverRead(t *testing.T) {
	folder := webFolder(t)
	outside := filepath.Join(filepath.Dir(folder), "secret.txt")
	for _, link := range []string{"link.txt", "assets/link.txt"} {
		if err := os.Symlink(outside, filepath.Join(folder, link)); err != nil {
			t.Fatal(err)
		}
	}
	handler := webHandler(t, folder)
	for _, path := range []string{
		"/../secret.txt", "/assets/../../secret.txt", "/%2e%2e/secret.txt", "/..%2fsecret.txt",
		"/assets/..%2f..%2fsecret.txt", `/..%5csecret.txt`, "/" + url.PathEscape(outside), "/%00",
		"/link.txt", "/assets/link.txt",
	} {
		answer := ask(handler, http.MethodGet, path, nil)
		if strings.Contains(answer.Body.String(), secret) {
			t.Errorf("%s: the answer shows the file outside the folder", path)
		}
	}
}

func TestFolderWithoutPageIsRefused(t *testing.T) {
	empty := t.TempDir()
	pageIsFolder := t.TempDir()
	write(t, filepath.Join(pageIsFolder, "index.html", "file"), "")
	for _, folder := range []string{empty, pageIsFolder, filepath.Join(empty, "missing")} {
		if _, err := httpserver.OpenWebClient(folder); err == nil || !strings.Contains(err.Error(), folder) {
			t.Errorf("error = %v, want one that names %s", err, folder)
		}
	}
}

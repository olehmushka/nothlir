package httpserver

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

const pageName = "index.html"

// WebClient is the folder with the built web client.
type WebClient struct {
	// A root refuses every file outside the folder, also through a symbolic link.
	root *os.Root
}

// OpenWebClient opens the folder, and returns an error if it has no page.
func OpenWebClient(folder string) (*WebClient, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("cannot open the folder of the web client: %w", err)
	}
	client := &WebClient{root: root}
	page, _, err := client.open(pageName)
	if err != nil {
		root.Close()
		return nil, fmt.Errorf("cannot open %s in the folder %s: %w", pageName, folder, err)
	}
	page.Close()
	return client, nil
}

// Close closes the folder.
func (c *WebClient) Close() error {
	return c.root.Close()
}

// register adds the addresses of the web client.
func (c *WebClient) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /", c.page)
	mux.HandleFunc("GET /assets/", c.asset)
	// Without this, an unknown address of the API would return the page.
	mux.HandleFunc("GET /api/", http.NotFound)
}

// asset gives a file whose name changes when its content changes.
func (c *WebClient) asset(w http.ResponseWriter, r *http.Request) {
	file, info, err := c.open(strings.TrimPrefix(r.URL.Path, "/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

// page gives a file next to the page, such as an icon. For every other address it gives the page,
// which decides what to show.
func (c *WebClient) page(w http.ResponseWriter, r *http.Request) {
	file, info, err := c.open(strings.TrimPrefix(r.URL.Path, "/"))
	if err != nil {
		file, info, err = c.open(pageName)
	}
	if err != nil {
		pageFailed(w, err)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		pageFailed(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	// The time of a file can stay the same or go back when a new version is installed, so the browser
	// compares the content.
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(content)))
	http.ServeContent(w, r, info.Name(), time.Time{}, bytes.NewReader(content))
}

func pageFailed(w http.ResponseWriter, err error) {
	slog.Error("cannot read the web client", "error", err)
	w.WriteHeader(http.StatusInternalServerError)
}

// open returns an error for everything that is not a file.
func (c *WebClient) open(name string) (*os.File, os.FileInfo, error) {
	file, err := c.root.Open(name)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("not a file")
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return file, info, nil
}

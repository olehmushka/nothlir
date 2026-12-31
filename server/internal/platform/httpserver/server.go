// Package httpserver answers HTTP requests.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Server listens on one address.
type Server struct {
	http http.Server
}

// New makes a server that does not listen yet.
func New(address string, handler http.Handler) *Server {
	return &Server{http: http.Server{
		Addr:    address,
		Handler: handler,
		// Without a limit, slow clients could hold connections open for ever.
		ReadHeaderTimeout: 10 * time.Second,
	}}
}

// Start returns when the address is open. It calls failed if the server breaks after that.
func (s *Server) Start(ctx context.Context, failed func(error)) error {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", s.http.Addr)
	if err != nil {
		return err
	}
	slog.Info("server started", "address", listener.Addr().String())
	go func() {
		if err := s.http.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			failed(err)
		}
	}()
	return nil
}

// Stop refuses new requests, and waits for started ones until ctx ends.
func (s *Server) Stop(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

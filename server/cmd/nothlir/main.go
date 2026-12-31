// Command nothlir is the server of Nothlir.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"go.uber.org/fx"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/platform/settings"
)

// stopTimeout is how long a started request may take after the program is told to stop.
const stopTimeout = 30 * time.Second

func main() {
	code, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "nothlir:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

// run starts the application, waits for a signal to stop, and returns the exit code.
func run() (int, error) {
	app := newApp()
	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()
	if err := app.Start(startCtx); err != nil {
		return 1, fmt.Errorf("cannot start: %w", err)
	}

	signal := <-app.Wait()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()
	if err := app.Stop(stopCtx); err != nil {
		return 1, fmt.Errorf("cannot stop cleanly: %w", err)
	}
	return signal.ExitCode, nil
}

// newApp wires the parts together. Tests use the options to replace a part.
func newApp(options ...fx.Option) *fx.App {
	return fx.New(
		fx.NopLogger,
		fx.StopTimeout(stopTimeout),
		fx.Provide(settings.FromEnvironment, httpserver.NewHandler, newServer),
		fx.Invoke(func(*httpserver.Server) {}),
		fx.Options(options...),
	)
}

func newServer(lifecycle fx.Lifecycle, shutdowner fx.Shutdowner, s settings.Settings, handler http.Handler) *httpserver.Server {
	server := httpserver.New(s.Address, handler)
	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return server.Start(ctx, func(err error) {
				slog.Error("server failed", "error", err)
				_ = shutdowner.Shutdown(fx.ExitCode(1))
			})
		},
		OnStop: server.Stop,
	})
	return server
}

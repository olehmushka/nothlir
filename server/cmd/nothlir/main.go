// Command nothlir is the server of Nothlir.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/dig"
	"go.uber.org/fx"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	genealogyhttp "github.com/olehmushka/nothlir/server/internal/genealogy/http"
	genealogypostgres "github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	genealogytrees "github.com/olehmushka/nothlir/server/internal/genealogy/trees"
	"github.com/olehmushka/nothlir/server/internal/kinship"
	kinshipgenealogy "github.com/olehmushka/nothlir/server/internal/kinship/genealogy"
	kinshiphttp "github.com/olehmushka/nothlir/server/internal/kinship/http"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/settings"
	"github.com/olehmushka/nothlir/server/internal/trees"
	treeshttp "github.com/olehmushka/nothlir/server/internal/trees/http"
	treespostgres "github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

// startTimeout is long, because a migration of a large database takes time.
const startTimeout = 10 * time.Minute

// stopTimeout is how long a started request may take after the program is told to stop.
const stopTimeout = 30 * time.Second

func main() {
	os.Exit(exitCode(run()))
}

// exitCode shows the error, if there is one, and returns the exit code of the program.
func exitCode(code int, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, "nothlir:", err)
		return 1
	}
	return code
}

// run starts the application, waits for a signal to stop, and returns the exit code.
// Tests use the options to replace a part.
func run(options ...fx.Option) (int, error) {
	app := newApp(options...)
	// This comes before the start. Without it, a signal kills the program until app.Wait is called, also when the address is
	// already open.
	signalled, ignoreSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer ignoreSignals()

	startCtx, cancelStart := context.WithTimeout(signalled, app.StartTimeout())
	defer cancelStart()
	if err := app.Start(startCtx); err != nil {
		if signalled.Err() != nil {
			// Someone asked the program to stop while it was starting. This is not a failure.
			return 0, nil
		}
		// Without RootCause, the error starts with a long list of Go functions.
		return 1, fmt.Errorf("cannot start: %w", dig.RootCause(err))
	}

	code := 0
	select {
	case <-signalled.Done():
	case shutdown := <-app.Wait():
		code = shutdown.ExitCode
	}

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()
	if err := app.Stop(stopCtx); err != nil {
		return 1, fmt.Errorf("cannot stop cleanly: %w", err)
	}
	return code, nil
}

// newApp wires the parts together. Tests use the options to replace a part.
func newApp(options ...fx.Option) *fx.App {
	return fx.New(
		fx.NopLogger,
		fx.StartTimeout(startTimeout),
		fx.StopTimeout(stopTimeout),
		fx.Provide(settings.FromEnvironment, newDatabase, newWebClient, httpserver.NewHandler, newServer),
		fx.Provide(
			func(database *postgres.Database) httpserver.Database { return database },
			func(database *postgres.Database) (trees.Store, trees.Changes, trees.Transactions) {
				store := treespostgres.NewStore(database)
				return store, store, database
			},
			func() trees.Users { return trees.LocalUser{} },
			trees.NewService,
			func(service *trees.Service, users trees.Users) httpserver.Trees {
				return treeshttp.NewHandler(service, users)
			},
			func(database *postgres.Database) (genealogy.Store, genealogy.Changes, genealogy.Transactions) {
				store := genealogypostgres.NewStore(database)
				return store, store, database
			},
			func(service *trees.Service) genealogy.Access { return genealogytrees.NewAccess(service) },
			genealogy.NewService,
			func(service *genealogy.Service, users trees.Users) httpserver.People {
				return genealogyhttp.NewHandler(service, users)
			},
			func(people *genealogy.Service, access *trees.Service) *kinship.Service {
				return kinship.NewService(kinshipgenealogy.NewFamilies(people), access)
			},
			func(service *kinship.Service, users trees.Users) httpserver.Kinship {
				return kinshiphttp.NewHandler(service, users)
			},
		),
		fx.Invoke(func(*httpserver.Server) {}),
		fx.Options(options...),
	)
}

// The server depends on the database, so the migrations are applied before it listens.
func newDatabase(lifecycle fx.Lifecycle, s settings.Settings) (*postgres.Database, error) {
	if s.DatabaseURL == "" {
		return nil, fmt.Errorf("%s is not set", settings.DatabaseURLVariable)
	}
	database, err := postgres.New(s.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", settings.DatabaseURLVariable, err)
	}
	lifecycle.Append(fx.StartStopHook(database.Start, database.Close))
	return database, nil
}

// newWebClient returns nil when the folder is not set, as in development.
func newWebClient(lifecycle fx.Lifecycle, s settings.Settings) (*httpserver.WebClient, error) {
	if s.WebDir == "" {
		return nil, nil
	}
	client, err := httpserver.OpenWebClient(s.WebDir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", settings.WebDirVariable, err)
	}
	lifecycle.Append(fx.StopHook(client.Close))
	return client, nil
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

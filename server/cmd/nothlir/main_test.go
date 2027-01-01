package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

// Values of NOTHLIR_TEST_RUN_MAIN.
const (
	withDatabase    = "with database"
	withoutDatabase = "without database"
	signalInStart   = "signal in start"
)

type answeringDatabase struct{}

func (answeringDatabase) Ping(context.Context) error { return nil }

// replaceDatabase lets the application start without PostgreSQL.
func replaceDatabase() fx.Option {
	return fx.Decorate(
		func() (httpserver.Database, trees.Store, trees.Changes, trees.Transactions) {
			return answeringDatabase{}, nil, nil, nil
		},
		func() (genealogy.Store, genealogy.Changes, genealogy.Transactions) { return nil, nil, nil },
	)
}

// The tests start this test program again as the real server, to see its exit code.
func TestMain(m *testing.M) {
	switch os.Getenv("NOTHLIR_TEST_RUN_MAIN") {
	case withDatabase:
		main()
	case withoutDatabase:
		os.Exit(exitCode(run(replaceDatabase())))
	case signalInStart:
		os.Exit(exitCode(run(replaceDatabase(), fx.Invoke(stopInStart))))
	}
	os.Exit(m.Run())
}

// stopInStart sends the stop signal when the address is already open, but the start has not ended. The start then takes
// longer than the test allows, like a long migration, unless the signal ends it.
func stopInStart(lifecycle fx.Lifecycle) {
	lifecycle.Append(fx.StartHook(func(ctx context.Context) error {
		if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Minute):
			return errors.New("the signal did not end the start")
		}
	}))
}

func program(t *testing.T, mode, address string, environment ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "NOTHLIR_TEST_RUN_MAIN="+mode, "NOTHLIR_ADDRESS="+address)
	cmd.Env = append(cmd.Env, environment...)
	output := &bytes.Buffer{}
	cmd.Stderr = output
	return cmd, output
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func waitUntilOpen(t *testing.T, address string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if connection, err := net.Dial("tcp", address); err == nil {
			connection.Close()
			return
		}
	}
	t.Fatalf("nothing answers on %s", address)
}

func TestAddressInUseStopsTheProgram(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	address := listener.Addr().String()

	cmd, output := program(t, withoutDatabase, address)
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("result = %v, want exit code 1", err)
	}
	if got := output.String(); !strings.Contains(got, address) || !strings.Contains(got, "address already in use") {
		t.Errorf("the error is not clear: %s", got)
	}
}

func TestStopSignalStopsTheProgramCleanly(t *testing.T) {
	address := freeAddress(t)
	cmd, output := program(t, withoutDatabase, address)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitUntilOpen(t, address)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("result = %v, want exit code 0. Output: %s", err, output)
	}
}

func TestStopSignalInStartStopsTheProgramCleanly(t *testing.T) {
	cmd, output := program(t, signalInStart, freeAddress(t))
	if err := cmd.Run(); err != nil {
		t.Fatalf("result = %v, want exit code 0. Output: %s", err, output)
	}
}

func TestStopWaitsForStartedRequest(t *testing.T) {
	address := freeAddress(t)
	t.Setenv("NOTHLIR_ADDRESS", address)
	started, finish := make(chan struct{}), make(chan struct{})
	app := newApp(replaceDatabase(), fx.Decorate(func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(started)
			<-finish
			io.WriteString(w, "finished")
		})
	}))
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	type result struct {
		body string
		err  error
	}
	answer := make(chan result, 1)
	go func() {
		response, err := http.Get("http://" + address)
		if err != nil {
			answer <- result{err: err}
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		answer <- result{string(body), err}
	}()
	<-started

	stopped := make(chan error, 1)
	go func() { stopped <- app.Stop(context.Background()) }()
	select {
	case err := <-stopped:
		t.Fatalf("stopped before the request was finished: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(finish)

	if got := <-answer; got.err != nil || got.body != "finished" {
		t.Errorf("answer = %q, %v", got.body, got.err)
	}
	if err := <-stopped; err != nil {
		t.Errorf("stop: %v", err)
	}
}

func TestDatabaseProblemStopsTheProgram(t *testing.T) {
	closed := freeAddress(t)
	tests := []struct{ name, databaseURL, want string }{
		{"not set", "", "NOTHLIR_DATABASE_URL is not set"},
		{"not valid", "postgres://nothlir:secret@127.0.0.1:wrong/nothlir", "NOTHLIR_DATABASE_URL: the address of the database is not valid"},
		{"not reachable", "postgres://nothlir:secret@" + closed + "/nothlir", "cannot connect to the database"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, output := program(t, withDatabase, freeAddress(t), "NOTHLIR_DATABASE_URL="+tt.databaseURL)
			var exit *exec.ExitError
			if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("result = %v, want exit code 1", err)
			}
			got := output.String()
			if !strings.HasPrefix(got, "nothlir: cannot start: "+tt.want) {
				t.Errorf("the error is not clear: %s", got)
			}
			if strings.Contains(got, "secret") {
				t.Errorf("the error shows the password: %s", got)
			}
		})
	}
}

func TestHealthFollowsTheDatabase(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	address := freeAddress(t)
	t.Setenv("NOTHLIR_ADDRESS", address)
	t.Setenv("NOTHLIR_DATABASE_URL", databaseURL)
	app := newApp()
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer app.Stop(context.Background())

	check := func(wantCode int, wantBody string) {
		t.Helper()
		response, err := http.Get("http://" + address + "/api/health")
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != wantCode || string(body) != wantBody {
			t.Errorf("answer = %d %s, want %d %s", response.StatusCode, body, wantCode, wantBody)
		}
	}
	check(http.StatusOK, `{"status":"ok"}`)
	postgrestest.Drop(t, databaseURL)
	check(http.StatusServiceUnavailable, `{"status":"database unavailable"}`)
}

// whileRunning starts the server on the address, sends one request, and stops the server.
func whileRunning(t *testing.T, address, method, path, body string) string {
	t.Helper()
	app := newApp()
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer app.Stop(context.Background())
	request, err := http.NewRequest(method, "http://"+address+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode >= 300 {
		t.Fatalf("answer = %d %s, %v", response.StatusCode, answer, err)
	}
	return string(answer)
}

func TestTRE008TreeOfTheLocalUserIsThereAfterARestart(t *testing.T) {
	address := freeAddress(t)
	t.Setenv("NOTHLIR_ADDRESS", address)
	t.Setenv("NOTHLIR_DATABASE_URL", postgrestest.Create(t))
	created := whileRunning(t, address, http.MethodPost, "/api/trees", `{"name":"Koval","mainLanguage":"uk","secondLanguage":"en"}`)
	if got, want := whileRunning(t, address, http.MethodGet, "/api/trees", ""), `{"trees":[`+created+`]}`; got != want {
		t.Errorf("trees = %s, want %s", got, want)
	}
}

// ONT-040
func TestONT040PersonWithANameInTwoLanguagesIsTheSameAfterARestart(t *testing.T) {
	address := freeAddress(t)
	t.Setenv("NOTHLIR_ADDRESS", address)
	t.Setenv("NOTHLIR_DATABASE_URL", postgrestest.Create(t))
	idOf := func(answer string) string {
		t.Helper()
		var thing struct{ ID string }
		if err := json.Unmarshal([]byte(answer), &thing); err != nil || thing.ID == "" {
			t.Fatalf("no ID in %s: %v", answer, err)
		}
		return thing.ID
	}
	people := "/api/trees/" + idOf(whileRunning(t, address, http.MethodPost, "/api/trees", `{"name":"Koval","mainLanguage":"uk"}`)) + "/people"
	created := whileRunning(t, address, http.MethodPost, people, `{"sex":"female","names":[{"type":"birth","forms":[
		{"language":"uk","original":true,"givenName":"Олена","surname":"Коваль"},
		{"language":"en","original":false,"givenName":"Olena","surname":"Koval"}]}]}`)
	for _, want := range []string{`"fullName":"Олена Коваль"`, `"fullName":"Olena Koval"`, `"mainNameId":`, `"value":"female"`} {
		if !strings.Contains(created, want) {
			t.Errorf("%s is not in %s", want, created)
		}
	}
	if got := whileRunning(t, address, http.MethodGet, people+"/"+idOf(created), ""); got != created {
		t.Errorf("person = %s, want %s", got, created)
	}
}

func TestWebFolderWithoutPageStopsTheProgram(t *testing.T) {
	folder := t.TempDir()
	cmd, output := program(t, withoutDatabase, freeAddress(t), "NOTHLIR_WEB_DIR="+folder)
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("result = %v, want exit code 1", err)
	}
	got := output.String()
	if !strings.HasPrefix(got, "nothlir: cannot start: NOTHLIR_WEB_DIR: ") ||
		!strings.Contains(got, folder) || !strings.Contains(got, "index.html") {
		t.Errorf("the error is not clear: %s", got)
	}
}

func TestWebFolderIsOptional(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "index.html"), []byte("page"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, folder string
		want         int
	}{
		{"set", folder, http.StatusOK},
		{"empty", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			address := freeAddress(t)
			t.Setenv("NOTHLIR_ADDRESS", address)
			t.Setenv("NOTHLIR_WEB_DIR", tt.folder)
			app := newApp(replaceDatabase())
			if err := app.Start(t.Context()); err != nil {
				t.Fatal(err)
			}
			defer app.Stop(context.Background())
			for path, want := range map[string]int{"/": tt.want, "/api/health": http.StatusOK} {
				response, err := http.Get("http://" + address + path)
				if err != nil {
					t.Fatal(err)
				}
				response.Body.Close()
				if response.StatusCode != want {
					t.Errorf("%s: status = %d, want %d", path, response.StatusCode, want)
				}
			}
		})
	}
}

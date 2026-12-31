package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"go.uber.org/fx"
)

// The tests start this test program again as the real server, to see its exit code.
func TestMain(m *testing.M) {
	if os.Getenv("NOTHLIR_TEST_RUN_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func program(t *testing.T, address string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "NOTHLIR_TEST_RUN_MAIN=1", "NOTHLIR_ADDRESS="+address)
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

	cmd, output := program(t, address)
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
	cmd, output := program(t, address)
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

func TestStopWaitsForStartedRequest(t *testing.T) {
	address := freeAddress(t)
	t.Setenv("NOTHLIR_ADDRESS", address)
	started, finish := make(chan struct{}), make(chan struct{})
	app := newApp(fx.Decorate(func(http.Handler) http.Handler {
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

//go:build unix

package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSignals(t *testing.T) {
	if os.Getenv("PAPER_SPRINT_TEST_CHILD") == "1" {
		os.Args = []string{"paper-sprint", "-v", "--trace-exporter=console", "example", "--delay=1m"}
		main()
		return
	}
	for _, tc := range []struct {
		sig  syscall.Signal
		want int
	}{{syscall.SIGINT, 130}, {syscall.SIGTERM, 143}} {
		t.Run(tc.sig.String(), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSignals$")
			cmd.Env = []string{"PAPER_SPRINT_TEST_CHILD=1"}
			for _, entry := range os.Environ() {
				if !strings.HasPrefix(entry, "OTEL_") {
					cmd.Env = append(cmd.Env, entry)
				}
			}
			pipe, err := cmd.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			scanner := bufio.NewScanner(pipe)
			// Wait for the command to start before delivering the signal.
			if !scanner.Scan() || !strings.Contains(scanner.Text(), "example started") {
				cancel()
				t.Fatalf("startup: %s (%v)", scanner.Text(), cmd.Wait())
			}
			if err = cmd.Process.Signal(tc.sig); err != nil {
				cancel()
				t.Fatalf("signal: %v (wait: %v)", err, cmd.Wait())
			}
			flushed := false
			for scanner.Scan() {
				if strings.Contains(scanner.Text(), "span=example") && strings.Contains(scanner.Text(), "status=Error") {
					flushed = true
				}
				if strings.Contains(scanner.Text(), "example complete") {
					t.Error("completed despite cancellation")
				}
			}
			if !flushed {
				t.Error("missing canceled span")
			}
			if err = scanner.Err(); err != nil {
				t.Error(err)
			}
			err = cmd.Wait()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != tc.want {
				t.Fatalf("got %v, want exit %d", err, tc.want)
			}
		})
	}
}

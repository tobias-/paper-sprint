package cli

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			var out, diag bytes.Buffer
			code := BuildInfo{}.Run(t.Context(), []string{"-vv", "--log-output=stdout", "completion", shell}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
			if code != 0 || diag.Len() != 0 || !strings.HasPrefix(out.String(), "#") {
				t.Fatalf("status %d: %s %s", code, diag.String(), out.String())
			}
			printTokens := []string{"print", "--host", "--port", "--usb"}
			if shell == "fish" {
				printTokens = []string{"-a print ", "-l host ", "-l port ", "-l usb "}
			}
			for _, token := range append(printTokens, appName, "read", "convert", "example", "delay", "log-format", "trace-exporter", "otlp-url") {
				if !strings.Contains(out.String(), token) {
					t.Errorf("script missing %s", token)
				}
			}
		})
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"convert"}, {"read"}, {"read", "one", "two"}, {"completion"}, {"completion", "invalid"}, {"example", "--delay=-1s"}, {"unknown"}} {
		var diag bytes.Buffer
		code := BuildInfo{}.Run(t.Context(), args, io.Discard, &diag, func(int) { t.Fatal("unexpected exit") })
		if code != 2 || diag.Len() == 0 {
			t.Errorf("%v returned %d: %s", args, code, diag.String())
		}
	}
}

func TestCancelledExample(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var diag bytes.Buffer
	code := BuildInfo{}.Run(ctx, []string{"example", "--delay=1m"}, io.Discard, &diag, func(int) { t.Fatal("unexpected exit") })
	if code == 0 || strings.Contains(diag.String(), "example complete") {
		t.Fatalf("status %d: %s", code, diag.String())
	}
}

func TestBuildVersion(t *testing.T) {
	var out, diag bytes.Buffer
	build := BuildInfo{Version: "v1.2.3", Revision: "123abcd"}
	build.Run(t.Context(), []string{"--version"}, &out, &diag, func(code int) {
		if code != 0 {
			t.Fatalf("exit %d: %s", code, diag.String())
		}
	})
	if got := strings.TrimSpace(out.String()); got != "paper-sprint v1.2.3 (123abcd)" {
		t.Fatalf("version: %q", got)
	}
}

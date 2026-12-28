package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func invoke(t *testing.T, want int, flags ...string) (string, string) {
	t.Helper()
	var out, diag bytes.Buffer
	code := BuildInfo{}.Run(context.Background(), append(flags, "example"), &out, &diag, func(code int) { t.Fatalf("unexpected exit %d", code) })
	if code != want {
		t.Fatalf("exit %d, want %d: %s", code, want, diag.String())
	}
	return out.String(), diag.String()
}

func TestLogFlags(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	out, diag := invoke(t, 0)
	if out != "" || !strings.Contains(diag, "example complete") || strings.Contains(diag, "\x1b[") {
		t.Fatalf("default: %q %q", out, diag)
	}
	out, diag = invoke(t, 0, "-qq")
	if out+diag != "" {
		t.Fatal("quiet mode produced output")
	}
	out, diag = invoke(t, 0, "-vv", "--log-format=json", "--log-output=stdout")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if diag != "" || len(lines) != 3 {
		t.Fatalf("unexpected streams %q %q", out, diag)
	}
	for i, level := range []string{"trace", "debug", "info"} {
		var record struct{ Level string }
		if err := json.Unmarshal([]byte(lines[i]), &record); err != nil || record.Level != level {
			t.Fatalf("expected %s, got %q", level, lines[i])
		}
	}
	_, diag = invoke(t, 0, "--log-color=always")
	if !strings.Contains(diag, "\x1b[") {
		t.Fatal("missing forced color")
	}
	t.Setenv("NO_COLOR", "1")
	_, diag = invoke(t, 0, "--log-color=always")
	if strings.Contains(diag, "\x1b[") {
		t.Fatal("NO_COLOR ignored")
	}
	invoke(t, 2, "--log-format=invalid")
	invoke(t, 2, "--log-color=invalid")
}

func TestFileOutput(t *testing.T) {
	dir := t.TempDir()
	invoke(t, 1, "--log-output", dir)
	path := filepath.Join(dir, "example.log")
	for range 2 {
		out, diag := invoke(t, 0, "--log-output", path)
		if out+diag != "" {
			t.Fatalf("unexpected terminal output %q", out+diag)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || bytes.Count(data, []byte("example complete")) != 2 {
		t.Fatalf("append: %q, %v", data, err)
	}
}

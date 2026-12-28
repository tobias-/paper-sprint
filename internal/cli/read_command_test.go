package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadStages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private document.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	code := BuildInfo{}.Run(t.Context(), []string{"-v", "read", path}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
	before, after, ok := strings.Cut(diag.String(), "conversion stub")
	if code != 0 || out.String() != "Read 9 bytes. Conversion and output are stubbed.\n" || !ok || strings.Contains(before, "output stub") || !strings.Contains(after, "output stub") || strings.Contains(diag.String(), path) {
		t.Fatalf("status %d: %s %s", code, out.String(), diag.String())
	}
}

func TestReadFailureStopsPipeline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, path + ".missing"} {
		var out, diag bytes.Buffer
		code := BuildInfo{}.Run(t.Context(), []string{"-v", "read", p}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
		if code != 1 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "stub") {
			t.Fatalf("status %d: %s %s", code, out.String(), diag.String())
		}
	}
}

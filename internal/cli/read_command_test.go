package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private document.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	code := BuildInfo{}.Run(t.Context(), []string{"-v", "read", path}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
	if code != 0 || out.String() != "Read 9 bytes.\n" || diag.Len() != 0 {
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

func TestConvertMissingFilter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BRLASER_FILTER", path+".missing")
	var out, diag bytes.Buffer
	code := BuildInfo{}.Run(t.Context(), []string{"-v", "convert", path}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
	if code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "BRLASER_FILTER") || strings.Contains(diag.String(), "output stub") {
		t.Fatalf("status %d: %s %s", code, out.String(), diag.String())
	}
}

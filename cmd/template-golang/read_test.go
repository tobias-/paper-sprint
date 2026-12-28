package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadStages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private document.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	code := run(t.Context(), []string{"-v", "read", path}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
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
		code := run(t.Context(), []string{"-v", "read", p}, &out, &diag, func(int) { t.Fatal("unexpected exit") })
		if code != 1 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "stub") {
			t.Fatalf("status %d: %s %s", code, out.String(), diag.String())
		}
	}
}

func TestReadPDF(t *testing.T) {
	data := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0, 255}, 40000)...)
	got, err := readPDF(t.Context(), iotest.DataErrReader(bytes.NewReader(data)))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read %d bytes: %v", len(got), err)
	}
	failure := errors.New("read error")
	if _, err = readPDF(t.Context(), iotest.ErrReader(failure)); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = readPDF(ctx, bytes.NewReader(data)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

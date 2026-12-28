package pdf

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/iotest"
)

func TestReadPDF(t *testing.T) {
	data := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0, 255}, 40000)...)
	got, err := Read(t.Context(), iotest.DataErrReader(bytes.NewReader(data)))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read %d bytes: %v", len(got), err)
	}
	failure := errors.New("read error")
	if _, err = Read(t.Context(), iotest.ErrReader(failure)); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = Read(ctx, bytes.NewReader(data)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

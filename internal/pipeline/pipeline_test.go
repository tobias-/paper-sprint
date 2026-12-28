package pipeline

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestRun(t *testing.T) {
	var diag bytes.Buffer
	log := zerolog.New(&diag)
	const input = "%PDF-1.7\n"
	converter := func(_ context.Context, b []byte) ([]byte, error) {
		if string(b) != input {
			t.Fatal("wrong input")
		}
		return []byte("job"), nil
	}
	size, err := run(t.Context(), strings.NewReader(input), log, converter)
	if err != nil || size != 3 {
		t.Fatalf("size %d: %v", size, err)
	}
	lines := strings.Split(strings.TrimSpace(diag.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "converting PDF") || !strings.Contains(lines[1], "output stub") || !strings.Contains(lines[1], `"bytes":3`) {
		t.Fatalf("stage order: %s", diag.String())
	}
	diag.Reset()
	if _, err = Run(t.Context(), strings.NewReader("invalid"), log); err == nil || diag.Len() != 0 {
		t.Fatalf("unexpected stage after failed read: %s (%v)", diag.String(), err)
	}
}

func TestConversionFailure(t *testing.T) {
	var diag bytes.Buffer
	failure := errors.New("invalid data")
	_, err := run(t.Context(), strings.NewReader("%PDF-1.7"), zerolog.New(&diag), func(context.Context, []byte) ([]byte, error) { return nil, failure })
	if !errors.Is(err, failure) || strings.Contains(diag.String(), "output stub") {
		t.Fatalf("%v: %s", err, diag.String())
	}
}

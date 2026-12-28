package pipeline

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestRun(t *testing.T) {
	var diag bytes.Buffer
	log := zerolog.New(&diag)
	const input = "%PDF-1.7\n"
	size, err := Run(t.Context(), strings.NewReader(input), log)
	if err != nil || size != len(input) {
		t.Fatalf("size %d: %v", size, err)
	}
	lines := strings.Split(strings.TrimSpace(diag.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "conversion stub") || !strings.Contains(lines[1], "output stub") {
		t.Fatalf("stage order: %s", diag.String())
	}
	diag.Reset()
	if _, err = Run(t.Context(), strings.NewReader("invalid"), log); err == nil || diag.Len() != 0 {
		t.Fatalf("unexpected stage after failed read: %s (%v)", diag.String(), err)
	}
}

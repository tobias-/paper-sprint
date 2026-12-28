package logging

import (
	"bytes"
	"io"
	"testing"

	"github.com/rs/zerolog"
)

func TestLevel(t *testing.T) {
	tests := []struct {
		name    string
		quiet   int
		verbose int
		want    zerolog.Level
	}{
		{name: "default", want: zerolog.InfoLevel},
		{name: "quiet", quiet: 1, want: zerolog.WarnLevel},
		{name: "double quiet", quiet: 2, want: zerolog.ErrorLevel},
		{name: "verbose", verbose: 1, want: zerolog.DebugLevel},
		{name: "double verbose", verbose: 2, want: zerolog.TraceLevel},
		{name: "cancel out", quiet: 1, verbose: 1, want: zerolog.InfoLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Level(tt.quiet, tt.verbose)
			if got != tt.want {
				t.Fatalf("Level() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestUseColor(t *testing.T) {
	writer := &bytes.Buffer{}
	isTTY := func(ioWriter io.Writer) bool {
		return ioWriter == writer
	}

	if !UseColor(ColorAlways, writer, func(_ io.Writer) bool { return false }) {
		t.Fatal("always should enable color")
	}
	if UseColor(ColorNever, writer, func(_ io.Writer) bool { return true }) {
		t.Fatal("never should disable color")
	}
	if !UseColor(ColorAuto, writer, isTTY) {
		t.Fatal("auto should use tty detector")
	}
}

func TestNewJSONWritesLog(t *testing.T) {
	stdout := &bytes.Buffer{}
	opened, err := New(Config{
		Output: OutputStdout,
		Format: FormatJSON,
		Stdout: stdout,
		Stderr: &bytes.Buffer{},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	opened.Logger.Info().Str("field", "value").Msg("hello")
	if got := stdout.String(); !bytes.Contains([]byte(got), []byte(`"field":"value"`)) {
		t.Fatalf("log output %q missing field", got)
	}
}

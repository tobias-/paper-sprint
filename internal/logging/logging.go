// Package logging configures zerolog for the CLI.
package logging

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/rs/zerolog"
)

// Supported log output, format, and color modes.
const (
	OutputStderr = "stderr"
	OutputStdout = "stdout"

	FormatConsole = "console"
	FormatJSON    = "json"

	ColorAuto   = "auto"
	ColorAlways = "always"
	ColorNever  = "never"
)

// Config controls logger construction.
type Config struct {
	Quiet     int
	Verbose   int
	Output    string
	Format    string
	Color     string
	Stdout    io.Writer
	Stderr    io.Writer
	IsTTYFunc func(io.Writer) bool
}

// Opened is a configured logger plus any owned output closer.
type Opened struct {
	Logger zerolog.Logger
	Closer io.Closer
	Level  zerolog.Level
}

// New constructs a zerolog logger from CLI configuration.
func New(cfg Config) (Opened, error) {
	if cfg.Output == "" {
		cfg.Output = OutputStderr
	}
	if cfg.Format == "" {
		cfg.Format = FormatConsole
	}
	if cfg.Color == "" {
		cfg.Color = ColorAuto
	}
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	if cfg.IsTTYFunc == nil {
		cfg.IsTTYFunc = defaultIsTTY
	}

	level := Level(cfg.Quiet, cfg.Verbose)
	writer, closer, err := outputWriter(cfg.Output, cfg.Stdout, cfg.Stderr)
	if err != nil {
		return Opened{}, err
	}

	out := writer
	if cfg.Format == FormatConsole {
		out = zerolog.ConsoleWriter{
			Out:        writer,
			TimeFormat: time.RFC3339,
			NoColor:    !UseColor(cfg.Color, writer, cfg.IsTTYFunc),
		}
	} else if cfg.Format != FormatJSON {
		closeQuietly(closer)
		return Opened{}, fmt.Errorf("unsupported log format %q", cfg.Format)
	}

	logger := zerolog.New(out).Level(level).With().Timestamp().Logger()
	return Opened{Logger: logger, Closer: closer, Level: level}, nil
}

// Level maps quiet and verbose counters to a zerolog level.
func Level(quiet int, verbose int) zerolog.Level {
	score := verbose - quiet
	switch {
	case score <= -2:
		return zerolog.ErrorLevel
	case score == -1:
		return zerolog.WarnLevel
	case score == 0:
		return zerolog.InfoLevel
	case score == 1:
		return zerolog.DebugLevel
	default:
		return zerolog.TraceLevel
	}
}

// UseColor resolves color behavior from mode and terminal detection.
func UseColor(mode string, w io.Writer, isTTY func(io.Writer) bool) bool {
	switch strings.ToLower(mode) {
	case ColorAlways:
		return true
	case ColorNever:
		return false
	case ColorAuto, "":
		return isTTY(w)
	default:
		return false
	}
}

func outputWriter(output string, stdout io.Writer, stderr io.Writer) (io.Writer, io.Closer, error) {
	switch output {
	case OutputStdout:
		return stdout, nil, nil
	case OutputStderr, "":
		return stderr, nil, nil
	default:
		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, nil, fmt.Errorf("open log output: %w", err)
		}
		return file, file, nil
	}
}

func defaultIsTTY(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	fd := file.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

func closeQuietly(c io.Closer) {
	if c != nil {
		_ = c.Close()
	}
}

// Package cli parses Paper Sprint arguments and dispatches commands.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/alecthomas/kong"
	"github.com/miekg/king"
	"github.com/rs/zerolog"
	"github.com/tobias-/paper-sprint/internal/logging"
	"github.com/tobias-/paper-sprint/internal/tracing"
)

const appName = "paper-sprint"

// BuildInfo holds the version and revision supplied by the executable.
type BuildInfo struct {
	Version  string
	Revision string
}

type cli struct {
	TraceExporter string           `default:"none" env:"OTEL_TRACES_EXPORTER" enum:"none,console,zipkin,otlp" help:"Trace exporter (none, console, zipkin or otlp)."`
	Zipkin        bool             `help:"Shortcut for --trace-exporter=zipkin."`
	OTLPURL       string           `name:"otlp-url" help:"OTLP/HTTP trace URL. Leave empty for exporter defaults."`
	Version       kong.VersionFlag `help:"Show the version and Git revision."`
	Quiet         int              `short:"q" type:"counter" help:"Reduce log verbosity; repeatable."`
	Verbose       int              `short:"v" type:"counter" help:"Increase log verbosity; repeatable."`
	LogOutput     string           `default:"stderr" help:"Log destination: stderr, stdout, or a file path."`
	LogFormat     string           `default:"console" enum:"console,json" help:"Log format (console or json)."`
	LogColor      string           `default:"auto" enum:"auto,always,never" help:"Console color (auto, always, never). A nonempty NO_COLOR disables color."`

	Read       pdfCmd     `cmd:"" help:"Read a PDF and report its size."`
	Convert    pdfCmd     `cmd:"" help:"Convert a PDF to a Brother DCP-1610W job in memory (A4, 600 dpi). No printing."`
	Print      printCmd   `cmd:"" help:"Print a PDF on a Brother DCP-1610W. Choose --host for TCP or --usb for Linux USB."`
	Example    exampleCmd `cmd:"" help:"Demonstrate the configured log levels."`
	Completion struct {
		Shell string `arg:"" enum:"bash,zsh,fish" help:"Shell (bash, zsh or fish)."`
	} `cmd:"" help:"Print a shell completion script."`
}

type exampleCmd struct {
	Delay time.Duration `help:"Wait before completing, e.g. 5s."`
}

func (cmd exampleCmd) execute(ctx context.Context, log zerolog.Logger) error {
	log.Trace().Msg("running example")
	log.Debug().Msg("example started")
	if cmd.Delay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(cmd.Delay):
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	log.Info().Msg("example complete")
	return nil
}

// Run parses args and returns the command exit status.
func (build BuildInfo) Run(ctx context.Context, args []string, stdout, stderr io.Writer, exit func(int)) int {
	fail := func(code int, err error) int {
		_, _ = fmt.Fprintln(stderr, err)
		return code
	}
	var opts cli
	parser, err := kong.New(&opts, kong.Name(appName),
		kong.Vars{"version": fmt.Sprintf("%s %s (%s)", appName, build.Version, build.Revision)},
		kong.Writers(stdout, stderr), kong.Exit(exit))
	if err != nil {
		return fail(1, err)
	}
	parsed, err := parser.Parse(args)
	if err != nil {
		return fail(2, err)
	}
	var execute func(context.Context, zerolog.Logger) error
	switch parsed.Selected().Name {
	case "completion":
		if err := completion(stdout, parser.Model.Node, opts.Completion.Shell); err != nil {
			return fail(1, err)
		}
		return 0
	case "convert":
		execute = func(ctx context.Context, log zerolog.Logger) error { return opts.Convert.convert(ctx, log, stdout) }
	case "print":
		execute = func(ctx context.Context, log zerolog.Logger) error { return opts.Print.print(ctx, log, stdout) }
	case "read":
		execute = func(ctx context.Context, _ zerolog.Logger) error { return opts.Read.read(ctx, stdout) }
	case "example":
		execute = opts.Example.execute
		if opts.Example.Delay < 0 {
			return fail(2, fmt.Errorf("--delay must be non-negative"))
		}
	default:
		return fail(2, fmt.Errorf("unknown command"))
	}
	if opts.Zipkin {
		if opts.TraceExporter != "none" && opts.TraceExporter != "zipkin" {
			return fail(2, fmt.Errorf("--zipkin conflicts with --trace-exporter"))
		}
		opts.TraceExporter = "zipkin"
	}
	opened, err := logging.New(logging.Config{
		Quiet: opts.Quiet, Verbose: opts.Verbose, Output: opts.LogOutput, Format: opts.LogFormat, Color: opts.LogColor,
		Stdout: stdout, Stderr: stderr,
	})
	if err != nil {
		return fail(1, err)
	}
	tracer := tracing.Config{AppName: appName, Version: build.Version, Exporter: opts.TraceExporter, OTLPURL: opts.OTLPURL}
	err = tracer.Run(ctx, parsed.Selected().Name, opened.Logger, stderr, execute)
	if opened.Closer != nil {
		if closeErr := opened.Closer.Close(); closeErr != nil {
			return fail(1, closeErr)
		}
	}
	if errors.Is(err, tracing.ErrInvalidURL) {
		return fail(2, err)
	}
	if err != nil {
		return fail(1, err)
	}
	return 0
}

func completion(out io.Writer, root *kong.Node, shell string) error {
	var generator interface {
		Completion(*kong.Node, string)
		Out() []byte
	}
	switch shell {
	case "bash":
		generator = &king.Bash{}
	case "zsh":
		generator = &king.Zsh{}
	case "fish":
		generator = &king.Fish{}
	default:
		return fmt.Errorf("unsupported shell %q", shell)
	}
	generator.Completion(root, appName)
	_, err := out.Write(generator.Out())
	return err
}

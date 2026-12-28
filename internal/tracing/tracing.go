// Package tracing instruments CLI commands with optional OpenTelemetry export.
package tracing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const defaultZipkinEndpoint = "http://localhost:9411/v1/traces"

// ErrInvalidURL identifies a malformed endpoint without disclosing its contents.
var ErrInvalidURL = errors.New("invalid --otlp-url")

// Config identifies the application and selects its trace destination.
type Config struct {
	AppName  string
	Version  string
	Exporter string
	OTLPURL  string
}

// Only Zipkin has an application-defined default. An empty OTLP URL
// leaves endpoint selection and headers to the SDK.
func (opts Config) otlpEndpoint() string {
	if opts.Exporter == "zipkin" && opts.OTLPURL == "" {
		return defaultZipkinEndpoint
	}
	return opts.OTLPURL
}

func (opts Config) exporter(ctx context.Context, stderr io.Writer) (sdk.SpanExporter, error) {
	switch opts.Exporter {
	case "console":
		return consoleExporter{stderr}, nil
	case "otlp", "zipkin":
		target := opts.otlpEndpoint()
		if target == "" {
			return otlptracehttp.New(ctx)
		}
		endpoint, err := url.Parse(target)
		if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
			return nil, ErrInvalidURL
		}
		if endpoint.Path == "" || endpoint.Path == "/" {
			endpoint.Path = "/v1/traces"
		}
		// Keep credentials for an environment-configured collector off other destinations.
		return otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint.String()), otlptracehttp.WithHeaders(map[string]string{}))
	default:
		return nil, errors.New("unsupported trace exporter")
	}
}

// Run traces a command and flushes its span even when ctx is canceled.
// Pass only the command name, never arguments or credentials.
func (opts Config) Run(ctx context.Context, command string, log zerolog.Logger, stderr io.Writer, run func(context.Context, zerolog.Logger) error) error {
	if opts.Exporter == "" || opts.Exporter == "none" {
		return run(ctx, log)
	}
	exporter, err := opts.exporter(ctx, stderr)
	if errors.Is(err, ErrInvalidURL) {
		return ErrInvalidURL
	}
	if err != nil {
		return fmt.Errorf("cannot initialize %s tracing", opts.Exporter)
	}
	service := os.Getenv("OTEL_SERVICE_NAME")
	if service == "" {
		service = opts.AppName
	}
	safe := &safeExporter{SpanExporter: exporter}
	provider := sdk.NewTracerProvider(
		sdk.WithResource(resource.NewSchemaless(attribute.String("service.name", service), attribute.String("service.version", opts.Version))),
		sdk.WithBatcher(safe, sdk.WithExportTimeout(2*time.Second)),
	)
	// Only command names are safe to record. Arguments can contain credentials.
	ctx, span := provider.Tracer(opts.AppName).Start(ctx, command, trace.WithNewRoot(), trace.WithAttributes(attribute.String("cli.command", command)))
	sc := span.SpanContext()
	log = log.With().Str("trace_id", sc.TraceID().String()).Str("span_id", sc.SpanID().String()).Logger()
	err = run(ctx, log)
	if err != nil {
		reason := "command failed"
		if errors.Is(err, context.Canceled) {
			reason = "command canceled"
		}
		span.SetStatus(codes.Error, reason)
	}
	span.End()
	// A signal may already have canceled the command context.
	flush, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if shutdownErr := provider.Shutdown(flush); shutdownErr != nil || safe.failed.Load() {
		_, _ = fmt.Fprintln(stderr, "trace export failed")
	}
	return err
}

type consoleExporter struct{ out io.Writer }

func (e consoleExporter) ExportSpans(_ context.Context, spans []sdk.ReadOnlySpan) error {
	for _, s := range spans {
		sc := s.SpanContext()
		if _, err := fmt.Fprintf(e.out, "span=%s trace_id=%s span_id=%s duration=%s status=%s description=%q attributes=%v\n", s.Name(), sc.TraceID(), sc.SpanID(), s.EndTime().Sub(s.StartTime()), s.Status().Code, s.Status().Description, spanAttributes(s)); err != nil {
			return err
		}
	}
	return nil
}
func (consoleExporter) Shutdown(context.Context) error { return nil }

func spanAttributes(s sdk.ReadOnlySpan) []string {
	var fields []string
	for _, a := range s.Attributes() {
		fields = append(fields, string(a.Key)+"="+a.Value.String())
	}
	return fields
}

// Exporter errors can include the endpoint and credentials. Report failures
// once to the CLI stream after shutdown, without forwarding raw SDK errors.
type safeExporter struct {
	sdk.SpanExporter
	failed atomic.Bool
}

func (e *safeExporter) ExportSpans(ctx context.Context, spans []sdk.ReadOnlySpan) error {
	if err := e.SpanExporter.ExportSpans(ctx, spans); err != nil {
		e.failed.Store(true)
	}
	return nil
}

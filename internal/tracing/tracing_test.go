package tracing

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

func TestRunCanceledCommand(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER", "always_on")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "")
	for _, exporter := range []string{"none", "console"} {
		t.Run(exporter, func(t *testing.T) {
			var out bytes.Buffer
			cfg := Config{AppName: "test", Version: "dev", Exporter: exporter}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			err := cfg.Run(ctx, "work", zerolog.Nop(), &out, func(ctx context.Context, _ zerolog.Logger) error {
				if trace.SpanContextFromContext(ctx).IsValid() != (exporter == "console") {
					t.Fatal("unexpected span context")
				}
				cancel()
				return ctx.Err()
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("command error = %v", err)
			}
			if exporter == "none" && out.Len() != 0 {
				t.Fatalf("unexpected trace: %s", out.String())
			}
			if exporter == "console" && !strings.Contains(out.String(), "command canceled") {
				t.Fatalf("missing canceled span: %s", out.String())
			}
		})
	}
}

func TestExporterDefaults(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	if got := (Config{Exporter: "otlp"}).otlpEndpoint(); got != "" {
		t.Errorf("expected SDK endpoint selection, got %q", got)
	}
	if got := (Config{Exporter: "zipkin"}).otlpEndpoint(); got != "http://localhost:9411/v1/traces" {
		t.Errorf("unexpected Zipkin default %q", got)
	}
}

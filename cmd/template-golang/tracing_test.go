package main

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestMain(m *testing.M) {
	// Never inherit a developer's real collector or credentials in CLI tests.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "OTEL_") {
			if err := os.Unsetenv(key); err != nil {
				panic(err)
			}
		}
	}
	os.Exit(m.Run())
}

func TestTraceOptions(t *testing.T) {
	_, diag := invoke(t, 0)
	if strings.Contains(diag, "trace_id") {
		t.Fatal("tracing on by default")
	}
	t.Setenv("OTEL_TRACES_EXPORTER", "console")
	out, diag := invoke(t, 0, "--log-format=json")
	if out != "" || !strings.Contains(diag, "span=example") || !strings.Contains(diag, "duration=") || !strings.Contains(diag, "cli.command=example") {
		t.Fatalf("console: %q %q", out, diag)
	}
	_, diag = invoke(t, 0, "--trace-exporter=none")
	if strings.Contains(diag, "trace_id") {
		t.Fatal("explicit none ignored")
	}
	invoke(t, 2, "--trace-exporter=bad")
	invoke(t, 2, "--trace-exporter=otlp", "--zipkin")
	for _, exporter := range []string{"otlp", "zipkin"} {
		_, diag = invoke(t, 2, "--trace-exporter="+exporter, "--otlp-url=secret")
		if strings.Contains(diag, "secret") || !strings.Contains(diag, "--otlp-url") {
			t.Fatalf("unexpected URL diagnostic: %q", diag)
		}
	}
}

func TestNetworkTraces(t *testing.T) {
	for _, mode := range []string{"flag", "custom", "zipkin", "trace-env", "otlp"} {
		t.Run(mode, func(t *testing.T) {
			type request struct {
				path string
				data []byte
			}
			received := make(chan request, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				select {
				case received <- request{r.URL.Path, data}:
				default:
					t.Error("extra export")
				}
				if r.Method != "POST" || r.Header.Get("Content-Type") != "application/x-protobuf" {
					t.Error("expected OTLP HTTP protobuf")
				}
				if (mode == "flag" || mode == "custom" || mode == "zipkin") && r.Header.Get("Authorization") != "" {
					t.Error("unrelated credentials forwarded")
				}
				w.Header().Set("Content-Type", "application/x-protobuf")
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			args := []string{"--log-format=json"}
			t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "Authorization=unrelated")
			wantPath := "/v1/traces"
			switch mode {
			case "zipkin":
				args = append(args, "--zipkin", "--otlp-url="+server.URL)
			case "custom":
				wantPath = "/collector/traces"
				args = append(args, "--trace-exporter=otlp", "--otlp-url="+server.URL+wantPath)
			case "flag":
				t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", server.URL+"/ignored")
				args = append(args, "--trace-exporter=otlp", "--otlp-url="+server.URL)
			case "trace-env":
				t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL+"/ignored")
				t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", server.URL+"/v1/traces")
				args = append(args, "--trace-exporter=otlp", "--otlp-url=")
			default:
				t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
				args = append(args, "--trace-exporter=otlp", "--otlp-url=")
			}
			out, diag := invoke(t, 0, args...)
			var log map[string]string
			if err := json.Unmarshal([]byte(diag), &log); err != nil || out != "" {
				t.Fatalf("streams %q %q", out, diag)
			}
			var req request
			select {
			case req = <-received:
			default:
				t.Fatal("trace not flushed")
			}
			var batch collector.ExportTraceServiceRequest
			if req.path != wantPath || proto.Unmarshal(req.data, &batch) != nil {
				t.Fatal("invalid OTLP request")
			}
			if len(batch.ResourceSpans) != 1 || len(batch.ResourceSpans[0].ScopeSpans) != 1 || len(batch.ResourceSpans[0].ScopeSpans[0].Spans) != 1 {
				t.Fatal("expected one span")
			}
			s := batch.ResourceSpans[0].ScopeSpans[0].Spans[0]
			traceID, spanID, name := hex.EncodeToString(s.TraceId), hex.EncodeToString(s.SpanId), s.Name
			if name != "example" || len(traceID) != 32 || len(spanID) != 16 || traceID != log["trace_id"] || spanID != log["span_id"] {
				t.Fatalf("mismatched span %s %s %s vs %v", name, traceID, spanID, log)
			}
		})
	}
}

func TestExportFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer server.Close()
	_, diag := invoke(t, 0, "--trace-exporter=otlp", "--otlp-url="+server.URL+"/secret")
	if strings.Contains(diag, "secret") || !strings.Contains(diag, "trace export failed") {
		t.Fatalf("expected sanitized diagnostic: %s", diag)
	}
}

func TestEndpointAloneDoesNotEnableTracing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("received a trace without an explicit exporter")
	}))
	defer server.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	for _, flags := range [][]string{{}, {"--otlp-url=" + server.URL}} {
		_, diag := invoke(t, 0, append(flags, "-v", "--log-format=json")...)
		if strings.Contains(diag, "trace_id") || strings.Contains(diag, "trace export failed") {
			t.Fatalf("unexpected tracing: %s", diag)
		}
	}
}

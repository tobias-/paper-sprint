# Paper Sprint

Read a local PDF with Go 1.27.5 or later.

```sh
make build
bin/paper-sprint read document.pdf
```

The command reads the file into memory, checks its `%PDF-` prefix and reports the byte count. This checks the header only. Conversion and printer output are stubs. Run with `-v read document.pdf` to see each stage on stderr. No printer connection or print service is needed.

## Development

The entry point lives in `cmd/paper-sprint/`. The CLI and its tests live in `internal/cli/`. The pipeline in `internal/pipeline/` calls the PDF reader in `internal/pdf/` before invoking the conversion and output stubs. Run `go run ./cmd/paper-sprint --help` from the repository root. Process signals are handled in `internal/shutdown/` and OpenTelemetry export in `internal/tracing/`.

Build the CLI with `make build`. Run `make tools` once with the Go binary directory on your PATH, then use `make check` for the same checks as CI.

## Try the example

```sh
bin/paper-sprint --help
bin/paper-sprint -vv --log-format=json example
bin/paper-sprint -v example --delay=10s
```

Press Ctrl+C during the delay to cancel. On Unix, SIGINT exits with 130 and SIGTERM with 143. Usage errors exit with 2 and runtime errors with 1.

Logs go to stderr by default. Repeat `-v` or `-q` to change verbosity. Choose `--log-output` with stderr, stdout or a file path, `--log-format` with console or json, and `--log-color` with auto, always or never. A nonempty NO_COLOR disables color.

## Tracing

Tracing defaults to `none`. Setting an endpoint alone does not enable export. Choose one exporter with `--trace-exporter` or `OTEL_TRACES_EXPORTER`. The explicit flag takes precedence. Help, version and completion do not start a tracer.

```sh
bin/paper-sprint --trace-exporter=console example
bin/paper-sprint --trace-exporter=otlp example
bin/paper-sprint --trace-exporter=otlp --otlp-url=http://localhost:4318/v1/traces example
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 bin/paper-sprint --trace-exporter=otlp example
```

- **Console** writes spans to stderr with IDs, duration, status and attributes. Command output stays on stdout.
- **OTLP** uses HTTP/protobuf. With an empty or omitted `--otlp-url`, the exporter selects its own endpoint.

OTLP endpoint precedence, highest first

1. `--otlp-url` accepts a full trace URL or adds `/v1/traces` to a bare origin.
2. `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` specifies the full trace URL.
3. `OTEL_EXPORTER_OTLP_ENDPOINT` specifies a base URL. The SDK appends `/v1/traces`.
4. Without either environment variable, the Go OTLP/HTTP exporter uses its own default (currently `https://localhost:4318/v1/traces`).

Zipkin mode (`--zipkin` or `--trace-exporter=zipkin`) sends OTLP/HTTP protobuf. Enable OTLP ingestion on the Zipkin server. The default destination is `http://localhost:9411/v1/traces`. Override it with `--otlp-url`. Zipkin mode ignores generic OTLP endpoints.

Replace `--zipkin-url` with `--otlp-url`. To configure the destination through the environment, use the OTLP exporter and `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` instead of `ZIPKIN_OTLP_ENDPOINT`. Only environment-configured destinations inherit OTLP authentication headers.

Set `OTEL_SERVICE_NAME` to override the service name. The command span records the command name without arguments. Zerolog includes `trace_id` and `span_id` while tracing is active. Shutdown allows up to three seconds for pending spans, including after cancellation. A delivery failure emits a warning and preserves the command exit code.

## Shell completion

Run the command for your shell after adding the build directory to PATH. For Zsh, initialize completion with `autoload -Uz compinit && compinit` first if needed.

| Shell | Load for this session |
| --- | --- |
| Bash | `source <(paper-sprint completion bash)` |
| Zsh | `source <(paper-sprint completion zsh)` |
| Fish | `paper-sprint completion fish \| source` |

King generates scripts from the Kong command model in `internal/cli/cli.go`.

## Releases

Run `make build` and `bin/paper-sprint --version` to see the development version and seven-character Git revision. A plain `go build ./cmd/paper-sprint` uses the fallback values `dev` and `unknown`.

To rehearse a release locally on Linux, run `make release VERSION=v1.2.3`. This replaces `dist/` with six archives and a SHA256SUMS file. It requires Bash, Go, Git, tar, zip, unzip and sha256sum. No tag or release is created locally.

Pull requests build the same archives with version `dev`. Pushing a tag matching `vMAJOR.MINOR.PATCH` publishes a GitHub release with generated notes after checks and packaging pass. Linux and macOS (darwin) use tar.gz, and Windows uses ZIP. Each platform gets amd64 and arm64 binaries with CGO disabled.

Verify downloaded archives with `sha256sum -c SHA256SUMS` from the directory containing all six files.

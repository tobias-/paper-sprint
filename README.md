# Paper Sprint

Build with Go 1.27.5 or later. The read command only checks the PDF header and reports the input size.

```sh
make build
bin/paper-sprint read document.pdf
```

## Convert a PDF for the Brother DCP-1610W

On Ubuntu, install the two local tools and run the conversion.

```sh
sudo apt install --no-install-recommends ghostscript printer-driver-brlaser
bin/paper-sprint convert document.pdf
```

Paper Sprint fits each page to A4 plain paper at 600 dpi in monochrome. Ghostscript streams raster data into the brlaser filter. Both programs exit with the command. No printer connection, CUPS daemon or print queue is required. The PDF and encoded job are held in memory. The `convert` command reports the encoded byte count and discards the job without printing or saving a file.

If the filter is installed elsewhere, set `BRLASER_FILTER` to the absolute path of `rastertobrlaser`. Ghostscript must include the `cups` device. Use `-v convert document.pdf` to see the stages on stderr.

## Print over USB on Linux

Connect the Brother DCP-1610W by USB and install the conversion tools above. List the devices exposed by the Linux `usblp` driver, then pass the path for your printer.

```sh
ls -l /dev/usb/lp*
bin/paper-sprint print --usb=/dev/usb/lp0 document.pdf
```

The device number can change after reconnecting. If there are multiple printers, check which entry appears when you plug in the Brother. If none appears, check the USB connection and whether the `usblp` driver is loaded. Your account needs write access to the device.

Paper Sprint verifies the driver through sysfs and sends the converted job directly to the device. It needs no print queue or CUPS daemon. Use `--usb` by itself, without `--host` or `--port`. A USB error stops the command without switching to TCP. The transfer has a 30-second timeout. If interrupted, check the printer before resending to avoid duplicate pages.

## Print over the network

Use the same conversion tools as above. Replace `printer.local` with the hostname or IP address of your Brother DCP-1610W.

```sh
bin/paper-sprint print --host=printer.local document.pdf
```

With `--host`, Paper Sprint converts the entire PDF first, then sends one job over [raw TCP on port 9100](https://support.brother.com/g/b/spec.aspx?c=gb&lang=en&prod=dcp1610w_eu_as). If your printer uses a different port, pass it separately with `--port=9101`. Use a trusted network because raw TCP sends the document without encryption.

The connection and transfer share a 30-second timeout. The reported byte count confirms a successful local write. Check the printer to confirm the pages came out. Paper Sprint never retries automatically. If a transfer fails or you cancel it, check the printer before resending to avoid duplicates.

## Development

The entry point is `main.go` at the repository root. The CLI and its tests live in `internal/cli/`. The pipeline in `internal/pipeline/` calls the PDF reader in `internal/pdf/` and the encoder in `internal/brother/` to prepare a job for `convert` or `print`. The TCP and USB senders live in `internal/printer/`. Run `go run . --help` from the repository root. Process signals are handled in `internal/shutdown/` and OpenTelemetry export in `internal/tracing/`.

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

Run `make build` and `bin/paper-sprint --version` to see the development version and seven-character Git revision. A plain `go build .` uses the fallback values `dev` and `unknown`.

To rehearse a release locally on Linux, run `make release VERSION=v1.2.3`. This replaces `dist/` with six archives and a SHA256SUMS file. It requires Bash, Go, Git, tar, zip, unzip and sha256sum. No tag or release is created locally.

Pull requests build the same archives with version `dev`. Pushing a tag matching `vMAJOR.MINOR.PATCH` publishes a GitHub release with generated notes after checks and packaging pass. Linux and macOS (darwin) use tar.gz, and Windows uses ZIP. Each platform gets amd64 and arm64 binaries with CGO disabled.

Verify downloaded archives with `sha256sum -c SHA256SUMS` from the directory containing all six files.

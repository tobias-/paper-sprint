# Go CLI development

## Dependencies

- When adding a dependency, use the latest stable release unless there is a compelling reason to choose another version. Explain any exception in the pull request.

## Before pushing

- Run `make tools` if needed and put the Go binary directory on PATH.
- Run `make check` before pushing or uploading changes. It checks formatting, module tidiness, vet, lint, race tests with coverage, compilation and reachable vulnerabilities. Fix failures and rerun. Report any checks you could not run.
- Review the diff and commit metadata for credentials, private data and unintended changes. Keep generated binaries and release archives out of Git.

## CLI behavior

- Keep process startup in `cmd/template-golang/main.go`, signal handling in `internal/shutdown` and trace export in `internal/tracing`. Use Kong for parsing and King for completion. Keep command logic testable with injected streams and propagate context cancellation through blocking operations.
- Write command results and completion scripts to stdout. Send diagnostics to stderr by default and honor explicit Zerolog output, format, color and verbosity settings.
- Preserve exit codes 0 for success, 1 for runtime errors and 2 for usage errors. On Unix, preserve 130 for SIGINT and 143 for SIGTERM.
- Use OpenTelemetry for tracing when instrumenting commands. Keep export opt-in and exclude credentials and sensitive arguments from logs and spans.
- Add meaningful tests for new behavior and regressions. Update help, completion tests and README examples when commands change.

## CI and pull requests

- Keep workflows under `.github/workflows/` and scripts under `.github/scripts/`.
- For packaging changes, rehearse with `make release VERSION=v1.2.3`. Verify checksums and the packaged version. Distinguish binaries you executed from those you only cross-compiled.
- Open a focused pull request with test results, limitations and relevant before-and-after CLI output. Check CI before reporting success.
- Leave merging, tagging and publishing to the maintainer unless explicitly requested.

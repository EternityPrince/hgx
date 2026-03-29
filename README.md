# hgx

`hgx` is a focused network diagnostics CLI for:
- HTTP/HTTPS requests
- raw TCP/TLS client interactions
- simple TCP listen/inspect workflows

The project is intentionally small and explicit:
- HTTP-first, but not HTTP-only
- separate `http`, `tcp`, and `listen` modes
- clear boundaries between CLI parsing, validation, transport, TLS building, and output formatting
- safe defaults where practical
- reproducible output and local smoke scenarios

## Current Status

`hgx` is now a coherent MVP with three working modes:

- `http`
  - request construction from method, URL, headers, query params, and body sources
  - TLS options: `--insecure`, `--ca-file`, `--cert`, `--key`, `--server-name`, `--tls-min`, `--tls-max`
  - text and JSON output
  - `--show-tls`
  - optional raw request/response dumps via `--dump-request` and `--dump-response`

- `tcp`
  - connect to `host:port`
  - input sources: `--send`, `--send-file`, `--stdin`
  - timeouts: `--connect-timeout`, `--read-timeout`, `--write-timeout`
  - optional TLS via `--tls`
  - `--show-tls`
  - text and JSON output
  - `--hex`
  - basic `--half-close` for plain TCP

- `listen`
  - bind to a TCP address
  - accept one or more connections
  - read incoming payloads
  - optional responses via `--response` and `--response-file`
  - `--once`, `--max-conns`, `--read-timeout`
  - text and JSON output
  - `--hex`

## What Is In MVP

The current MVP covers:
- clean parse -> validate -> execute -> format flow
- classified, human-readable errors
- reusable TLS builder and TLS summary extraction
- modular output subsystem with formatter/writer separation
- local integration coverage for `tcp` and `listen`
- local smoke scenarios without requiring external network

## What Is Not Implemented Yet

Some flags are intentionally present but still return explicit `not implemented yet` errors:

- `tcp --interactive`
- `tcp --line`
- `tcp --keep-open`
- `tcp --half-close` together with TLS

Also intentionally out of scope for the current MVP:
- proxy support
- websocket support
- UDP
- advanced streaming/session UI
- TLS listener mode
- exact wire-level tracing/forensics

## Examples

### HTTP

Simple GET:

```bash
hgx http https://example.com
```

POST JSON and pretty text output:

```bash
hgx http \
  --json '{"name":"hgx"}' \
  POST \
  https://example.com/api
```

Show TLS summary and raw dumps:

```bash
hgx http -L \
  --show-tls \
  --dump-request \
  --dump-response \
  https://example.com
```

JSON output for pipelines:

```bash
hgx http \
  --output-format json \
  --query page=1 \
  --query limit=10 \
  https://example.com/api
```

### TCP

Send a payload and half-close so the server can respond after EOF:

```bash
hgx tcp \
  --send "ping" \
  --half-close \
  --read-timeout 1s \
  127.0.0.1:9000
```

Use TLS and print TLS info:

```bash
hgx tcp \
  --tls \
  --show-tls \
  --read-timeout 1s \
  example.com:443
```

Hex output:

```bash
hgx tcp \
  --send "ping" \
  --half-close \
  --hex \
  --output-format json \
  127.0.0.1:9000
```

### Listen

Accept a single connection and print what arrived:

```bash
hgx listen --once 127.0.0.1:9000
```

Reply to the client:

```bash
hgx listen \
  --once \
  --response "pong" \
  --read-timeout 1s \
  127.0.0.1:9000
```

Capture multiple connections with JSON output:

```bash
hgx listen \
  --max-conns 3 \
  --read-timeout 2s \
  --output-format json \
  127.0.0.1:9000
```

## Running Tests

Run the full test suite:

```bash
go test ./...
```

The repository test suite now includes:
- unit tests for parsing, validation, output, errors, and TLS helpers
- integration tests for HTTP, TCP, and listen transports
- end-to-end CLI tests through the real `cmd/hgx` binary

Format the Go code:

```bash
gofmt -w $(rg --files -g '*.go')
```

## Smoke Scenarios

Local smoke scenarios are the default and do not require external network:

```bash
scripts/smoke.sh
```

or explicitly:

```bash
scripts/smoke.sh local
```

Optional external smoke scenarios are separated on purpose:

```bash
scripts/smoke.sh external
```

Run both:

```bash
scripts/smoke.sh all
```

## Architecture Notes

The implementation is organized around a few practical boundaries:

- `internal/cli`
  - syntax-level flag parsing only
- `internal/validate`
  - semantic command validation
- `internal/transport/httpclient`, `internal/transport/tcpx`, `internal/transport/listenx`
  - execution and network I/O
- `internal/tlsutil`
  - `tls.Config` construction and TLS summaries
- `internal/output`
  - text/JSON formatting and stdout/file writing
- `internal/problem`
  - classified user-facing errors

This keeps the current MVP readable and makes the next slices easier to build without turning the project into a framework.

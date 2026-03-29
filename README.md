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
  - shorthand request items in the style of `httpie`/`xh`:
    - `Header:Value`
    - `q==1`
    - `name=value`
    - `flag:=true`
    - `field@file` with `--form`
  - `--form` for URL-encoded and multipart form requests
  - cookie/session ergonomics:
    - `--cookie name=value`
    - `--cookie-jar file.json`
    - `--session file.json`
  - TLS options: `--insecure`, `--ca-file`, `--cert`, `--key`, `--server-name`, `--tls-min`, `--tls-max`
  - text and JSON output
  - `--show-tls`
  - optional raw request/response dumps via `--dump-request` and `--dump-response`
  - `--trace` for hop-by-hop HTTP debug output with timing and exchange capture

- `tcp`
  - connect to `host:port`
  - input sources: `--send`, `--send-file`, `--stdin`
  - timeouts: `--connect-timeout`, `--read-timeout`, `--write-timeout`
  - optional TLS via `--tls`
  - `--show-tls`
  - interactive/session flow via `--interactive`, `--line`, and `--keep-open`
  - text and JSON output
  - optional event stream output via `--stream`
  - `--hex`
  - `--half-close` for plain TCP and TLS

- `listen`
  - bind to a TCP address
  - accept one or more connections
  - read incoming payloads
  - optional responses via `--response` and `--response-file`
  - optional TLS listener via `--tls --cert --key`
  - optional client certificate verification via `--ca-file`
  - `--show-tls`
  - `--once`, `--max-conns`, `--read-timeout`
  - text and JSON output
  - optional event stream output via `--stream`
  - `--hex`
  - live text output on stdout for connection-by-connection inspection

## What Is In MVP

The current MVP covers:
- clean parse -> validate -> execute -> format flow
- classified, human-readable errors
- reusable TLS builder and TLS summary extraction
- modular output subsystem with formatter/writer separation
- HTTP message-level trace/debug output
- local integration coverage for `tcp` and `listen`
- local smoke scenarios without requiring external network

## JSON Schema

`--output-format json` now uses an explicit stable envelope for all modes:

```json
{
  "schema": {
    "name": "hgx",
    "version": "v1"
  },
  "mode": "http"
}
```

Contract rules for the current `v1` schema:
- `schema.name`, `schema.version`, and `mode` are always present
- `mode` is one of `http`, `tcp`, `listen`
- existing field names in `v1` are considered stable
- optional sections such as `meta`, `tls`, `trace`, and `raw` may be omitted when not applicable
- additive fields are allowed within `v1`, but renames/removals should be treated as breaking changes

For long-running output, `tcp --stream` and `listen --stream` use NDJSON:
- one JSON object per line
- each line includes the same `schema` + `mode` envelope
- event lines add an `event` field such as `session_start`, `sent`, `received`, `connection`, or `listener_end`
- stream JSON is intentionally compact even when `Pretty` is enabled

## What Is Not Implemented Yet

Also intentionally out of scope for the current MVP:
- proxy support
- websocket support
- UDP
- advanced terminal/session UI beyond the current text streaming slices
- exact packet-level/wire forensics

## Usage

Quick command forms:

```bash
hgx http [flags] [METHOD] <URL> [ITEM ...]
hgx tcp [flags] <host:port>
hgx listen [flags] <bind-address>
```

Where:
- `ITEM` in `http` can be `Header:Value`, `q==1`, `name=value`, `flag:=true`, or `field@file` with `--form`
- `--output-format` is `text` or `json`
- `--output` writes the rendered result to a file instead of stdout

### HTTP Usage

Simple GET:

```bash
hgx http https://example.com
```

GET with explicit method, headers, and query params:

```bash
hgx http \
  GET \
  --header Accept:application/json \
  --header X-Trace-ID:req-123 \
  --query page=1 \
  --query limit=20 \
  https://example.com/api/items
```

POST JSON body from a flag:

```bash
hgx http \
  POST \
  --json '{"name":"hgx","enabled":true}' \
  https://example.com/api/items
```

POST JSON body from stdin:

```bash
printf '{"name":"hgx","enabled":true}\n' | hgx http \
  --stdin-body \
  POST \
  https://example.com/api/items
```

POST body from a file:

```bash
hgx http \
  POST \
  --data-file ./request.json \
  --header Content-Type:application/json \
  https://example.com/api/items
```

Shorthand request items:

```bash
hgx http \
  https://example.com/api \
  X-Token:abc123 \
  page==2 \
  name=hgx \
  enabled:=true \
  count:=3
```

If shorthand body items are present and no method is given, `hgx` sends `POST` automatically.

Form body from manual fields:

```bash
hgx http \
  --form \
  https://example.com/form \
  name=hgx \
  role=cli
```

Multipart form with a file:

```bash
hgx http \
  --form \
  https://example.com/upload \
  note=hi \
  upload@./payload.txt
```

Raw URL-encoded form body from a file:

```bash
hgx http \
  --form \
  --data-file ./form.txt \
  POST \
  https://example.com/form
```

Basic auth:

```bash
hgx http \
  --basic user:pass \
  https://example.com/private
```

Bearer auth:

```bash
hgx http \
  --bearer token123 \
  https://example.com/private
```

Manual cookies:

```bash
hgx http \
  --cookie session=abc123 \
  --cookie theme=dark \
  https://example.com/me
```

Cookie jar persisted between calls:

```bash
hgx http \
  --cookie-jar ./cookies.json \
  https://example.com/login

hgx http \
  --cookie-jar ./cookies.json \
  https://example.com/me
```

Session persisted between calls:

```bash
hgx http \
  --session ./session.json \
  --bearer token123 \
  https://example.com/login

hgx http \
  --session ./session.json \
  https://example.com/me
```

Follow redirects and inspect the final URL:

```bash
hgx http \
  -L \
  https://example.com/redirect
```

Trace redirect hops in JSON:

```bash
hgx http \
  -L \
  --trace \
  --output-format json \
  https://example.com/redirect
```

Show TLS summary:

```bash
hgx http \
  --show-tls \
  https://example.com
```

Use a custom CA bundle:

```bash
hgx http \
  --ca-file ./ca.pem \
  https://internal.example.test
```

Mutual TLS:

```bash
hgx http \
  --cert ./client.pem \
  --key ./client.key \
  https://mtls.example.test
```

Override SNI / server name:

```bash
hgx http \
  --server-name app.internal.example \
  https://127.0.0.1:8443
```

Raw request and response dumps:

```bash
hgx http \
  --dump-request \
  --dump-response \
  https://example.com
```

Write JSON output to a file:

```bash
hgx http \
  --output-format json \
  --output ./response.json \
  https://example.com/api
```

### What HTTP Output Looks Like

Default text output includes:
- status line
- `Meta` block with duration, final URL, body size
- optional `TLS` block when `--show-tls` is set
- optional `Cookies` block when cookies are present
- optional `Trace` block when `--trace` is set
- `Headers`
- pretty-rendered body for JSON and HTML when possible
- optional raw `Request` / `Response` dumps

Representative text output:

```text
HTTP/1.1 200 OK

Meta
  FinalURL https://example.com/final
  Duration 150ms
  BodyBytes 17

TLS
  Version TLS 1.3
  Cipher TLS_AES_128_GCM_SHA256
  ServerName example.com

Cookies
session=abc123 (domain=example.com, path=/, httpOnly)

Headers
Content-Type: application/json
Set-Cookie: session=abc123; Path=/; HttpOnly

Body (17 bytes)
{
  "ok": true
}
```

Representative JSON output:

```json
{
  "schema": { "name": "hgx", "version": "v1" },
  "mode": "http",
  "status": { "code": 200, "text": "200 OK" },
  "proto": "HTTP/1.1",
  "headers": [
    { "key": "Content-Type", "value": "application/json" }
  ],
  "cookies": [
    { "name": "session", "value": "abc123", "domain": "example.com", "path": "/" }
  ],
  "body": {
    "encoding": "utf-8",
    "size": 12,
    "text": "{\"ok\":true}\n"
  },
  "meta": {
    "duration": "150ms",
    "final_url": "https://example.com/final"
  },
  "tls": {
    "version": "TLS 1.3",
    "cipher_suite": "TLS_AES_128_GCM_SHA256",
    "server_name": "example.com"
  }
}
```

If `--trace` is enabled, JSON also contains a `trace` block with timing and per-hop request/response dumps.

### TCP Usage

Connect and send a small payload:

```bash
hgx tcp \
  --send "ping" \
  --half-close \
  --read-timeout 1s \
  127.0.0.1:9000
```

Send a payload from a file:

```bash
hgx tcp \
  --send-file ./payload.bin \
  --half-close \
  --read-timeout 1s \
  127.0.0.1:9000
```

Send stdin to the socket:

```bash
printf 'ping\n' | hgx tcp \
  --stdin \
  --half-close \
  --read-timeout 1s \
  127.0.0.1:9000
```

TLS over TCP:

```bash
hgx tcp \
  --tls \
  --show-tls \
  --read-timeout 1s \
  example.com:443
```

TLS with custom CA:

```bash
hgx tcp \
  --tls \
  --ca-file ./ca.pem \
  --show-tls \
  internal.example.test:443
```

Interactive session:

```bash
hgx tcp \
  --interactive \
  --read-timeout 30s \
  127.0.0.1:9000
```

Interactive line-oriented session:

```bash
hgx tcp \
  --interactive \
  --line \
  --read-timeout 30s \
  127.0.0.1:9000
```

Keep the write side open:

```bash
hgx tcp \
  --interactive \
  --keep-open \
  --read-timeout 30s \
  127.0.0.1:9000
```

Event stream JSON for pipelines:

```bash
hgx tcp \
  --stream \
  --output-format json \
  --send "ping" \
  --half-close \
  127.0.0.1:9000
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

Write TCP result to a file:

```bash
hgx tcp \
  --send "ping" \
  --half-close \
  --output ./tcp-result.txt \
  127.0.0.1:9000
```

### What TCP Output Looks Like

Default text output includes:
- remote address
- optional TLS block
- bytes sent / bytes received
- duration
- payload/response in text or hex mode

Representative text output:

```text
TCP 127.0.0.1:9000

Meta
  Duration 8ms
  BytesSent 4
  BytesReceived 4

Sent (4 bytes)
ping

Received (4 bytes)
pong
```

Representative JSON output:

```json
{
  "schema": { "name": "hgx", "version": "v1" },
  "mode": "tcp",
  "address": "127.0.0.1:9000",
  "sent": { "encoding": "utf-8", "size": 4, "text": "ping" },
  "received": { "encoding": "utf-8", "size": 4, "text": "pong" },
  "meta": {
    "duration": "8ms",
    "bytes_sent": 4,
    "bytes_received": 4
  }
}
```

Representative NDJSON stream output:

```json
{"schema":{"name":"hgx","version":"v1"},"mode":"tcp","event":"session_start","address":"127.0.0.1:9000"}
{"schema":{"name":"hgx","version":"v1"},"mode":"tcp","event":"sent","payload":{"encoding":"utf-8","size":4,"text":"ping"}}
{"schema":{"name":"hgx","version":"v1"},"mode":"tcp","event":"received","payload":{"encoding":"utf-8","size":4,"text":"pong"}}
{"schema":{"name":"hgx","version":"v1"},"mode":"tcp","event":"session_end","meta":{"duration":"8ms","bytes_sent":4,"bytes_received":4}}
```

### Listen Usage

Accept a single connection and print what arrived:

```bash
hgx listen --once 127.0.0.1:9000
```

Reply with a fixed string:

```bash
hgx listen \
  --once \
  --response "pong" \
  --read-timeout 1s \
  127.0.0.1:9000
```

Reply from a file:

```bash
hgx listen \
  --once \
  --response-file ./reply.txt \
  --read-timeout 1s \
  127.0.0.1:9000
```

Capture multiple connections:

```bash
hgx listen \
  --max-conns 3 \
  --read-timeout 2s \
  127.0.0.1:9000
```

Capture multiple connections in JSON:

```bash
hgx listen \
  --max-conns 3 \
  --read-timeout 2s \
  --output-format json \
  127.0.0.1:9000
```

Hex output for payload inspection:

```bash
hgx listen \
  --once \
  --hex \
  127.0.0.1:9000
```

Stream connection events as NDJSON:

```bash
hgx listen \
  --stream \
  --output-format json \
  --max-conns 3 \
  127.0.0.1:9000
```

TLS listener:

```bash
hgx listen \
  --tls \
  --cert server.pem \
  --key server.key \
  --show-tls \
  --once \
  127.0.0.1:9443
```

Write listener result to a file:

```bash
hgx listen \
  --once \
  --output ./listen.txt \
  127.0.0.1:9000
```

### What Listen Output Looks Like

Default text output includes:
- listener local address
- total duration
- one block per accepted connection
- remote/local addresses
- accepted timestamp
- bytes received / bytes sent
- payload and optional response

Representative text output:

```text
Listen 127.0.0.1:9000

Meta
  Duration 2s
  Connections 2

Connection #1
  RemoteAddress 127.0.0.1:53010
  AcceptedAt 2026-03-29T12:00:00Z
  ReceivedBytes 4
  SentBytes 4

Payload (4 bytes)
ping

Response (4 bytes)
pong
```

Representative JSON output:

```json
{
  "schema": { "name": "hgx", "version": "v1" },
  "mode": "listen",
  "local_address": "127.0.0.1:9000",
  "connections": [
    {
      "index": 1,
      "remote_address": "127.0.0.1:53010",
      "accepted_at": "2026-03-29T12:00:00Z",
      "received_bytes": 4,
      "payload": { "encoding": "utf-8", "size": 4, "text": "ping" },
      "sent_bytes": 4,
      "response": { "encoding": "utf-8", "size": 4, "text": "pong" }
    }
  ],
  "meta": {
    "duration": "2s",
    "connection_count": 1,
    "total_received_bytes": 4,
    "total_sent_bytes": 4
  }
}
```

Representative NDJSON stream output:

```json
{"schema":{"name":"hgx","version":"v1"},"mode":"listen","event":"listener_start","local_address":"127.0.0.1:9000"}
{"schema":{"name":"hgx","version":"v1"},"mode":"listen","event":"connection","index":1,"remote_address":"127.0.0.1:53010","payload":{"encoding":"utf-8","size":4,"text":"ping"}}
{"schema":{"name":"hgx","version":"v1"},"mode":"listen","event":"listener_end","meta":{"duration":"2s","connection_count":1,"total_received_bytes":4,"total_sent_bytes":4}}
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

## Install Scripts

Install into the standard Go binary directory:

```bash
./scripts/install.sh
```

Remove the installed binary:

```bash
./scripts/uninstall.sh
```

Rebuild and reinstall:

```bash
./scripts/reinstall.sh
```

Notes:
- by default the scripts install into `$(go env GOBIN)` when it is set
- otherwise they install into `$(go env GOPATH)/bin`
- the final installed path and executable size are printed on install/reinstall
- `uninstall.sh` prints the previous binary size before removal when the file exists
- set `HGX_INSTALL_DIR=/custom/path` to override the install directory
- set `HGX_INSTALL_NAME=my-hgx` to override the installed filename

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

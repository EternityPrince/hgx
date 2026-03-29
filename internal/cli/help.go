package cli

import (
	"errors"
	"fmt"
	"strings"
)

type HelpError struct {
	Text string
}

func (e *HelpError) Error() string {
	return e.Text
}

func IsHelp(err error) bool {
	var target *HelpError
	return errors.As(err, &target)
}

func rootHelp() string {
	return strings.TrimSpace(`
hgx - focused network diagnostics CLI

Usage:
  hgx <command> [flags]
  hgx --help
  hgx help <command>

Commands:
  http    HTTP/HTTPS requests with TLS, trace, dumps, cookies, and sessions
  tcp     raw TCP/TLS client mode with payload input, hex, and session flow
  listen  TCP listener mode for inspecting incoming connections and payloads

Quick examples:
  hgx http https://example.com
  hgx http --json '{"name":"hgx"}' POST https://example.com/api
  hgx tcp --send "ping" --half-close 127.0.0.1:9000
  hgx listen --once --response "pong" 127.0.0.1:9000

Help topics:
  hgx http --help
  hgx tcp --help
  hgx listen --help

Output:
  text output is human-oriented and pretty by default
  json output is stable v1 schema for pipeline use
  tcp/listen also support --stream for NDJSON event output
`) + "\n"
}

func httpHelp() string {
	return strings.TrimSpace(`
hgx http - HTTP/HTTPS requests

Usage:
  hgx http [flags] [METHOD] <URL> [ITEM ...]

Positional ITEM syntax:
  Header:Value   add request header
  q==1           add query parameter
  name=value     add string field to shorthand JSON body
  flag:=true     add raw JSON field to shorthand JSON body
  field@file     add multipart form file when --form is enabled

Body sources:
  --data         send raw string body
  --data-file    send body from file
  --json         send JSON string body
  --stdin-body   read body from stdin
  shorthand ITEM body forms as above
  --form         switch body handling to form mode

Auth and state:
  --basic user:pass
  --bearer token
  --cookie name=value
  --cookie-jar file.json
  --session file.json

TLS:
  -k, --insecure
  --ca-file file.pem
  --cert file.pem
  --key file.key
  --server-name host
  --tls-min 1.2
  --tls-max 1.3
  --show-tls

Output and observability:
  --output-format text|json
  --output file
  --trace
  --dump-request
  --dump-response
  --verbose

Examples:
  hgx http https://example.com
  hgx http POST --json '{"name":"hgx"}' https://example.com/api
  hgx http https://example.com/api X-Token:abc page==2 name=hgx enabled:=true
  hgx http --form https://example.com/upload note=hi upload@./payload.txt
  hgx http --cookie-jar ./cookies.json https://example.com/login
  hgx http --session ./session.json --bearer token123 https://example.com/me
  hgx http -L --trace --output-format json https://example.com/redirect

Text output includes:
  status line, meta block, headers, body
  optional TLS block with --show-tls
  optional cookies block when cookies are present
  optional trace/raw dump blocks when enabled

JSON output includes:
  schema, mode, status, proto, headers, body
  optional cookies, meta, tls, trace, raw
`) + "\n"
}

func tcpHelp() string {
	return strings.TrimSpace(`
hgx tcp - raw TCP/TLS client mode

Usage:
  hgx tcp [flags] <host:port>

Input:
  --send string
  --send-file path
  --stdin

Session flow:
  --interactive
  --line
  --half-close
  --keep-open

Timeouts:
  --connect-timeout 10s
  --read-timeout 30s
  --write-timeout 30s

TLS:
  --tls
  -k, --insecure
  --ca-file file.pem
  --cert file.pem
  --key file.key
  --server-name host
  --tls-min 1.2
  --tls-max 1.3
  --show-tls

Output:
  --output-format text|json
  --output file
  --hex
  --stream
  --verbose

Examples:
  hgx tcp --send "ping" --half-close 127.0.0.1:9000
  hgx tcp --send-file ./payload.bin --half-close 127.0.0.1:9000
  printf 'ping\n' | hgx tcp --stdin --line 127.0.0.1:9000
  hgx tcp --interactive --read-timeout 30s 127.0.0.1:9000
  hgx tcp --tls --show-tls example.com:443
  hgx tcp --stream --output-format json --send "ping" --half-close 127.0.0.1:9000

Text output includes:
  remote address, meta timing, bytes sent/received
  optional TLS block
  sent/received payload in text or hex

JSON output includes:
  schema, mode, address, sent, received, meta
  optional tls

Stream output emits NDJSON events:
  session_start, sent, received, session_end
`) + "\n"
}

func listenHelp() string {
	return strings.TrimSpace(`
hgx listen - TCP listener / inspector

Usage:
  hgx listen [flags] <bind-address>

Listener control:
  --once
  --max-conns N
  --read-timeout duration

Response sources:
  --response string
  --response-file path

TLS listener:
  --tls
  --ca-file file.pem
  --cert file.pem
  --key file.key
  --tls-min 1.2
  --tls-max 1.3
  --show-tls

Output:
  --output-format text|json
  --output file
  --hex
  --stream
  --verbose

Examples:
  hgx listen --once 127.0.0.1:9000
  hgx listen --once --response "pong" --read-timeout 1s 127.0.0.1:9000
  hgx listen --max-conns 3 --read-timeout 2s --output-format json 127.0.0.1:9000
  hgx listen --stream --output-format json --max-conns 3 127.0.0.1:9000
  hgx listen --tls --cert server.pem --key server.key --show-tls --once 127.0.0.1:9443

Text output includes:
  local listener address, meta summary
  one block per accepted connection
  remote/local addresses, timing, bytes, payload, optional response

JSON output includes:
  schema, mode, local_address, connections, meta

Stream output emits NDJSON events:
  listener_start, connection, listener_end
`) + "\n"
}

func helpForTopic(topic string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(topic)) {
	case "", "root":
		return rootHelp(), nil
	case "http":
		return httpHelp(), nil
	case "tcp":
		return tcpHelp(), nil
	case "listen":
		return listenHelp(), nil
	default:
		return "", fmt.Errorf("unknown help topic: %s", topic)
	}
}

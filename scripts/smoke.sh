#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-local}"

TMP_DIR="$(mktemp -d)"
BG_PIDS=()

cleanup() {
  for pid in "${BG_PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  rm -rf "$TMP_DIR"
}

trap cleanup EXIT

run_hgx() {
  if [[ -n "${HGX_BIN:-}" ]]; then
    "$HGX_BIN" "$@"
  else
    go run ./cmd/hgx "$@"
  fi
}

run_case() {
  local name="$1"
  shift

  printf '\n========== %s ==========\n' "$name"
  printf '$ hgx'
  for arg in "$@"; do
    printf ' %q' "$arg"
  done
  printf '\n\n'

  run_hgx "$@"
}

wait_for_file() {
  local path="$1"
  local log_path="${2:-}"

  for _ in $(seq 1 100); do
    if [[ -s "$path" ]]; then
      return 0
    fi
    sleep 0.05
  done

  if [[ -n "$log_path" && -f "$log_path" ]]; then
    cat "$log_path" >&2
  fi

  echo "timed out waiting for ready file: $path" >&2
  return 1
}

write_helper_sources() {
  cat >"$TMP_DIR/reserve_addr.go" <<'EOF'
package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Print(listener.Addr().String())
}
EOF

  cat >"$TMP_DIR/http_server.go" <<'EOF'
package main

import (
	"io"
	"net"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: http_server <ready-file>")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"service":"local-http"}`))
	})
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/json", http.StatusFound)
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(os.Args[1], []byte(listener.Addr().String()), 0o600); err != nil {
		panic(err)
	}

	if err := http.Serve(listener, mux); err != nil {
		panic(err)
	}
}
EOF

  cat >"$TMP_DIR/tcp_server.go" <<'EOF'
package main

import (
	"io"
	"net"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		panic("usage: tcp_server <ready-file> <response>")
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	if err := os.WriteFile(os.Args[1], []byte(listener.Addr().String()), 0o600); err != nil {
		panic(err)
	}

	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	_, _ = io.ReadAll(conn)
	if _, err := conn.Write([]byte(os.Args[2])); err != nil {
		panic(err)
	}
}
EOF

  cat >"$TMP_DIR/tcp_client.go" <<'EOF'
package main

import (
	"io"
	"net"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		panic("usage: tcp_client <addr> <payload>")
	}

	conn, err := net.Dial("tcp", os.Args[1])
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte(os.Args[2])); err != nil {
		panic(err)
	}

	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		panic("expected *net.TCPConn")
	}
	if err := tcpConn.CloseWrite(); err != nil {
		panic(err)
	}

	reply, err := io.ReadAll(conn)
	if err != nil {
		panic(err)
	}

	_, _ = os.Stdout.Write(reply)
}
EOF
}

start_go_helper() {
  local name="$1"
  local ready_file="$2"
  shift 2

  local log_file="$TMP_DIR/${name}.log"
  go run "$TMP_DIR/${name}.go" "$ready_file" "$@" >"$log_file" 2>&1 &
  BG_PIDS+=("$!")

  wait_for_file "$ready_file" "$log_file"
  cat "$ready_file"
}

reserve_tcp_addr() {
  go run "$TMP_DIR/reserve_addr.go"
}

run_local_http_cases() {
  local addr
  local base_url

  addr="$(start_go_helper http_server "$TMP_DIR/http.addr")"
  base_url="http://$addr"

  run_case "http: local json response" \
    http --output-format json "$base_url/json"

  run_case "http: local redirect + raw dumps" \
    http -L --dump-request --dump-response --verbose "$base_url/redirect"

  run_case "http: local echo post" \
    http --json '{"name":"hgx"}' POST "$base_url/echo"
}

run_local_tcp_cases() {
  local addr

  addr="$(start_go_helper tcp_server "$TMP_DIR/tcp.addr" "pong")"

  run_case "tcp: local half-close + hex json" \
    tcp --send "ping" \
    --half-close \
    --connect-timeout 2s \
    --read-timeout 1s \
    --write-timeout 1s \
    --hex \
    --output-format json \
    "$addr"
}

run_local_listen_case() {
  local addr
  local out_file="$TMP_DIR/listen.out"
  local reply=""

  addr="$(reserve_tcp_addr)"

  printf '\n========== %s ==========\n' "listen: local once + response"
  printf '$ hgx listen --once --response %q --read-timeout %q %q\n\n' "pong" "1s" "$addr"

  run_hgx listen --once --response "pong" --read-timeout 1s "$addr" >"$out_file" &
  local listen_pid="$!"
  BG_PIDS+=("$listen_pid")

  for _ in $(seq 1 40); do
    if reply="$(go run "$TMP_DIR/tcp_client.go" "$addr" "ping" 2>/dev/null)"; then
      break
    fi
    sleep 0.05
  done

  if [[ "$reply" != "pong" ]]; then
    echo "listen smoke failed to get expected response" >&2
    return 1
  fi

  wait "$listen_pid"

  printf '(client reply) %s\n\n' "$reply"
  cat "$out_file"
}

run_external_cases() {
  run_case "http: external example.com" \
    http --timeout 5s https://example.com

  run_case "tcp: external tls summary" \
    tcp --tls --show-tls \
    --connect-timeout 5s \
    --read-timeout 1s \
    --write-timeout 1s \
    example.com:443
}

run_local_cases() {
  run_local_http_cases
  run_local_tcp_cases
  run_local_listen_case
}

usage() {
  cat <<'EOF'
usage: scripts/smoke.sh [local|external|all]

local:
  fully local, reproducible smoke scenarios without external network

external:
  optional network-dependent scenarios against public endpoints

all:
  run both local and external smoke cases
EOF
}

write_helper_sources

case "$MODE" in
  local)
    run_local_cases
    ;;
  external)
    run_external_cases
    ;;
  all)
    run_local_cases
    run_external_cases
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    echo "unknown mode: $MODE" >&2
    usage >&2
    exit 1
    ;;
esac

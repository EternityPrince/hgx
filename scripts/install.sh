#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"

resolve_install_dir() {
  if [[ -n "${HGX_INSTALL_DIR:-}" ]]; then
    printf '%s\n' "$HGX_INSTALL_DIR"
    return
  fi

  local gobin
  gobin="$(go env GOBIN)"
  if [[ -n "$gobin" ]]; then
    printf '%s\n' "$gobin"
    return
  fi

  printf '%s/bin\n' "$(go env GOPATH)"
}

print_size() {
  local path="$1"
  local bytes
  local human

  bytes="$(wc -c <"$path" | tr -d '[:space:]')"
  human="$(du -h "$path" | awk '{print $1}')"

  printf 'Size: %s bytes (%s)\n' "$bytes" "$human"
}

INSTALL_DIR="$(resolve_install_dir)"
INSTALL_NAME="${HGX_INSTALL_NAME:-hgx}"
INSTALL_PATH="$INSTALL_DIR/$INSTALL_NAME"
TMP_BIN="$(mktemp "${TMPDIR:-/tmp}/hgx-build.XXXXXX")"

cleanup() {
  rm -f "$TMP_BIN"
}

trap cleanup EXIT

mkdir -p "$INSTALL_DIR"

printf 'Building hgx from %s\n' "$REPO_ROOT"
(
  cd "$REPO_ROOT"
  go build -o "$TMP_BIN" ./cmd/hgx
)

install -m 0755 "$TMP_BIN" "$INSTALL_PATH"

printf 'Installed: %s\n' "$INSTALL_PATH"
print_size "$INSTALL_PATH"

#!/usr/bin/env bash
set -euo pipefail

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

  printf 'Previous size: %s bytes (%s)\n' "$bytes" "$human"
}

INSTALL_DIR="$(resolve_install_dir)"
INSTALL_NAME="${HGX_INSTALL_NAME:-hgx}"
INSTALL_PATH="$INSTALL_DIR/$INSTALL_NAME"

if [[ ! -e "$INSTALL_PATH" ]]; then
  printf 'Nothing to uninstall: %s\n' "$INSTALL_PATH"
  exit 0
fi

print_size "$INSTALL_PATH"
rm -f "$INSTALL_PATH"
printf 'Removed: %s\n' "$INSTALL_PATH"

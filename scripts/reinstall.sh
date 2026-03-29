#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

printf 'Reinstalling hgx\n'
"$SCRIPT_DIR/uninstall.sh"
"$SCRIPT_DIR/install.sh"

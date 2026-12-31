#!/usr/bin/env bash
#
# The single entry point. The loop is the Go binary (.agentloop-bin/agentloop), fetched and verified by
# install.sh; this script only starts it (docs/GO-MIGRATION.md).
#   AGENTLOOP_BIN=PATH   another binary
set -uo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_DIR" || exit 1

_bin="${AGENTLOOP_BIN:-$REPO_DIR/.agentloop-bin/agentloop}"
if [[ ! -x "$_bin" ]]; then
  echo "error: the agentloop binary is missing ($_bin)." >&2
  echo "  fetch it:  ./install.sh . --update   (from your agentloop checkout, or: curl -fsSL .../install.sh | bash -s -- --update)" >&2
  echo "  or build it yourself:  scripts/go.sh build  then  ./install.sh . --update --binary dist/agentloop" >&2
  exit 1
fi
exec "$_bin" "$@"

#!/usr/bin/env bash
#
# The single entry point. The loop itself is the Go binary (.agentloop-bin/agentloop, fetched and
# verified by install.sh); this script only chooses between it and run-legacy.sh, the bash loop it
# replaced (docs/GO-MIGRATION.md). The binary says which command lines it serves (--handles); the
# rest (--doctor, --build, --selftest) and any run without a binary go to run-legacy.sh.
#   AGENTLOOP_IMPL=bash   always the bash loop (a rollback that needs no reinstall)
#   AGENTLOOP_BIN=PATH    another binary
#   AGENTLOOP_IMPL_LOG    append "go MODE" or "bash MODE" per run (the test suite uses it)
set -uo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_DIR" || exit 1

if [[ "${AGENTLOOP_IMPL:-go}" != bash ]]; then
  _bin="${AGENTLOOP_BIN:-$REPO_DIR/.agentloop-bin/agentloop}"
  if [[ -x "$_bin" ]] && "$_bin" --handles "$@" >/dev/null 2>&1; then
    if [[ -n "${AGENTLOOP_IMPL_LOG:-}" ]]; then echo "go ${1:-plan}" >> "$AGENTLOOP_IMPL_LOG"; fi
    exec "$_bin" "$@"
  fi
fi
if [[ -n "${AGENTLOOP_IMPL_LOG:-}" ]]; then echo "bash ${1:-plan}" >> "$AGENTLOOP_IMPL_LOG"; fi
exec bash "$REPO_DIR/run-legacy.sh" "$@"

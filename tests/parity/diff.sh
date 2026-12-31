#!/usr/bin/env bash
# Differential test of the Go port: run tests/loop-test.sh once with the bash code and once with the
# Go binary taking every mode it lists, record every run.sh invocation of both, compare them.
# Takes two suite runs (about 15 minutes). Build the binary first: scripts/go.sh build.
#   tests/parity/diff.sh          exit 0 when every difference is explained in allow.txt
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
W="${TMPDIR:-/tmp}/agentloop-parity.$$"; mkdir -p "$W/bash" "$W/go"
if [[ -n "${KEEP_PARITY:-}" ]]; then echo "recordings kept in $W" >&2; else trap 'rm -rf "$W"' EXIT; fi
AGENTLOOP_IMPL=bash LOOPTEST_RECORD="$W/bash" bash "$ROOT/tests/loop-test.sh" > "$W/bash.out" 2>&1 || { tail -5 "$W/bash.out"; echo "the bash run failed"; exit 1; }
LOOPTEST_IMPL=go LOOPTEST_RECORD="$W/go" bash "$ROOT/tests/loop-test.sh" > "$W/go.out" 2>&1 || { tail -5 "$W/go.out"; echo "the Go run failed"; exit 1; }
grep 'go served' "$W/go.out" || true
bash "$ROOT/tests/parity/compare.sh" "$W/bash" "$W/go"

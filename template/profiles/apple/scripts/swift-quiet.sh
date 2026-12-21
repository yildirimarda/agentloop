#!/usr/bin/env bash
# swift-quiet.sh ARGS... — run SwiftPM or xcodebuild so that only what matters reaches the model.
#
# SwiftPM and xcodebuild logs run to thousands of lines, and every byte printed
# here is re-sent to the model on each following step. This wrapper stores the
# whole log in logs/swift-last.log (for you, not for the model) and prints only:
#   - the first error line (a compiler "error:", a failed test case, "BUILD FAILED"),
#   - the last SWIFT_QUIET_TAIL lines (default 60), each cut to 400 columns.
# It exits with the tool's own exit code (127 when the tool is not installed).
#
# The first argument chooses the tool: `xcodebuild` runs xcodebuild, anything
# else is passed to `swift`.
#
#   scripts/swift-quiet.sh test                                  # swift test
#   scripts/swift-quiet.sh build -c release                      # swift build -c release
#   scripts/swift-quiet.sh test --filter LoginTests              # one test class
#   scripts/swift-quiet.sh xcodebuild -scheme App test           # in the Tart VM only
set -uo pipefail

TAIL="${SWIFT_QUIET_TAIL:-60}"
[[ "$TAIL" =~ ^[0-9]+$ ]] && (( TAIL > 0 )) || { echo "swift-quiet: SWIFT_QUIET_TAIL must be a positive number" >&2; exit 2; }
(( $# > 0 )) || { echo "usage: swift-quiet.sh <swift args> | xcodebuild <args>" >&2; exit 2; }

if [[ "$1" == xcodebuild ]]; then TOOL=(xcodebuild); shift; else TOOL=(swift); fi
command -v "${TOOL[0]}" >/dev/null 2>&1 || { echo "swift-quiet: ${TOOL[0]} not found on PATH" >&2; exit 127; }

mkdir -p logs
LOG=logs/swift-last.log
"${TOOL[@]}" "$@" > "$LOG" 2>&1
rc=$?

first="$(grep -m1 -E ': error:|^error:|Fatal error|error: .*failed|Test Case .* failed|\*\* (BUILD|TEST) FAILED \*\*' "$LOG" | cut -c1-400 || true)"
total="$(wc -l < "$LOG" | tr -d ' ')"
if (( rc != 0 )) && [[ -n "$first" ]]; then echo "first error: $first"; fi
if (( total > TAIL )); then echo "... ($((total - TAIL)) earlier lines omitted; full log: $LOG)"; fi
tail -n "$TAIL" "$LOG" | cut -c1-400
if (( rc == 0 )); then echo "swift-quiet: OK (${TOOL[0]} $*)"; else echo "swift-quiet: FAILED with exit code $rc (${TOOL[0]} $*)"; fi
exit "$rc"

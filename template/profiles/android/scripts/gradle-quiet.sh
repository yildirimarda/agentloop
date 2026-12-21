#!/usr/bin/env bash
# gradle-quiet.sh TASK... — run Gradle so that only what matters reaches the model.
#
# A full Gradle log is thousands of lines; every byte printed here is re-sent to
# the model on each following step. This wrapper runs ./gradlew with
# `--console=plain -q`, stores the whole log in logs/gradle-last.log (for you,
# not for the model) and prints only:
#   - the first failure line (a "FAILED" task or "Execution failed for task"),
#   - the last GRADLE_QUIET_TAIL lines (default 60), each cut to 400 columns.
# It exits with Gradle's own exit code (127 when there is no Gradle at all).
#
#   scripts/gradle-quiet.sh build                     # assemble + unit tests + lint
#   scripts/gradle-quiet.sh :app:testDebugUnitTest --tests '*LoginTest'
set -uo pipefail

TAIL="${GRADLE_QUIET_TAIL:-60}"
[[ "$TAIL" =~ ^[0-9]+$ ]] && (( TAIL > 0 )) || { echo "gradle-quiet: GRADLE_QUIET_TAIL must be a positive number" >&2; exit 2; }

if [[ -x ./gradlew ]]; then GRADLE=(./gradlew)
elif command -v gradle >/dev/null 2>&1; then GRADLE=(gradle)
else echo "gradle-quiet: no ./gradlew and no gradle on PATH" >&2; exit 127; fi

mkdir -p logs
LOG=logs/gradle-last.log
"${GRADLE[@]}" --console=plain -q "$@" > "$LOG" 2>&1
rc=$?

first="$(grep -m1 -E '(^> Task .* FAILED$|Execution failed for task|^FAILURE: )' "$LOG" | cut -c1-400 || true)"
total="$(wc -l < "$LOG" | tr -d ' ')"
if (( rc != 0 )) && [[ -n "$first" ]]; then echo "first failure: $first"; fi
if (( total > TAIL )); then echo "... ($((total - TAIL)) earlier lines omitted; full log: $LOG)"; fi
tail -n "$TAIL" "$LOG" | cut -c1-400
if (( rc == 0 )); then echo "gradle-quiet: OK ($*)"; else echo "gradle-quiet: FAILED with exit code $rc ($*)"; fi
exit "$rc"

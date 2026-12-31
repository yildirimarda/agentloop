#!/usr/bin/env bash
# Compare two recordings of tests/loop-test.sh (LOOPTEST_RECORD=DIR): exit 1 when an
# invocation differs in a way tests/parity/allow.txt does not explain.
#   usage: tests/parity/compare.sh DIR_A DIR_B
# allow.txt lines:  SEQ/FILE  reason     (SEQ may be * for every invocation)
set -euo pipefail
A="${1:?first recording}"; B="${2:?second recording}"
ALLOW="$(cd "$(dirname "$0")" && pwd)/allow.txt"
bad=0; seen=0
allowed() {   # allowed SEQ FILE
  [[ -f "$ALLOW" ]] || return 1
  grep -qE "^(\*|$1)/$2( |$)" "$ALLOW"
}
seqs="$( { (cd "$A" && ls); (cd "$B" && ls); } | sort -u )"
for s in $seqs; do
  files="$( { [[ -d "$A/$s" ]] && (cd "$A/$s" && ls); [[ -d "$B/$s" ]] && (cd "$B/$s" && ls); } | sort -u )"
  for f in $files; do
    seen=$((seen + 1))
    if ! diff -q "$A/$s/$f" "$B/$s/$f" >/dev/null 2>&1; then
      if allowed "$s" "$f"; then continue; fi
      bad=$((bad + 1))
      if (( bad <= 5 )); then
        echo "DIFFERENT: invocation $s, $f (args: $(tr '\n' ' ' < "$A/$s/args" 2>/dev/null || true))"
        diff "$A/$s/$f" "$B/$s/$f" 2>&1 | head -8 || true
      fi
    fi
  done
done
echo "compared $seen files, $bad unexplained differences"
(( bad == 0 ))

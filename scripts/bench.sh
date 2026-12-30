#!/usr/bin/env bash
# scripts/bench.sh — run a fixed plan through the loop and print what happened.
#
# Purpose: tell whether a change (a prompt, a loop setting, a model) helps, by
# running the same work every time. The fixture is tests/bench/taskbox: the
# eleven-item plan of the first real end-to-end run.
#
#   scripts/bench.sh --repo OWNER/NAME --model ID [--engine NAME] [--small-model ID]
#                    [--items N] [--dir DIR]       run it (needs a key and Docker)
#   scripts/bench.sh --dry-run --repo OWNER/NAME … print the steps, do nothing
#   scripts/bench.sh --table logs/history.tsv      print the table of a finished run
#
# --repo must be an EMPTY repository you created for this (private is best): the
# script pushes the fixture to its main branch, sets up GitHub with
# ./run.sh --github-setup and lets the loop open and merge real pull requests
# there. It never runs in CI. It uses your keychain keys like any run.
# The result line it prints is meant to be pasted by hand into docs/SETUP.md
# (Recorded results); nothing is written outside the scratch directory.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FIXTURE="$ROOT/tests/bench/taskbox"

usage() { sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; }

REPO="" ENGINE="" MODEL="" SMALL="" DIR="" ITEMS="all" DRY=0 TABLE=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --repo)        REPO="${2:?--repo needs OWNER/NAME}"; shift 2 ;;
    --engine)      ENGINE="${2:?--engine needs a name}"; shift 2 ;;
    --model)       MODEL="${2:?--model needs an id}"; shift 2 ;;
    --small-model) SMALL="${2:?--small-model needs an id}"; shift 2 ;;
    --items)       ITEMS="${2:?--items needs a number or all}"; shift 2 ;;
    --dir)         DIR="${2:?--dir needs a directory}"; shift 2 ;;
    --dry-run)     DRY=1; shift ;;
    --table)       TABLE="${2:?--table needs a history.tsv}"; shift 2 ;;
    -h|--help)     usage; exit 0 ;;
    *)             echo "error: unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

# ── The table ────────────────────────────────────────────────────────────────
# logs/history.tsv columns: ts mode engine model outcome pr fixes sessions
# tokens cost secs graph item. Only plan items count; an item that was tried
# more than once is one row: its latest outcome, the sum of its time, tokens
# and fix sessions.
print_table() {
  local hist="$1"
  [[ -s "$hist" ]] || { echo "error: no history at $hist" >&2; exit 1; }
  tail -n +2 "$hist" | awk -F'\t' -v engine="$ENGINE" -v model="$MODEL" -v today="$(date +%Y-%m-%d)" '
    $2 != "item" { next }
    {
      it = $13
      if (!(it in seen)) { seen[it] = 1; order[++n] = it }
      out[it] = $5; pr[it] = $6
      fixes[it] += $7; sess[it] += $8; tok[it] += $9; secs[it] += $11
      if (eng == "") { eng = $3; mdl = $4 }
    }
    END {
      if (n == 0) { print "no plan items in the history"; exit 1 }
      printf "bench: %s · %s\n\n", (engine != "" ? engine : eng), (model != "" ? model : mdl)
      printf " %2s  %-12s %-6s %6s %10s %4s %5s  %s\n", "#", "result", "PR", "min", "tokens", "sess", "fixes", "item"
      for (i = 1; i <= n; i++) {
        it = order[i]
        printf " %2d  %-12s %-6s %6.1f %10d %4d %5d  %s\n", i, out[it], (pr[it] == "-" || pr[it] == "" ? "" : "#" pr[it]), secs[it] / 60, tok[it], sess[it], fixes[it], substr(it, 1, 60)
        if (out[it] == "merged") merged++
        tsum += secs[it]; toks += tok[it]; fx += fixes[it]; ss += sess[it]
      }
      printf "\n%d items: %d merged, %d not merged · %.1f min in all, %.1f min per item · %d tokens · %d sessions, %d CI fix sessions\n", \
        n, merged, n - merged, tsum / 60, tsum / 60 / n, toks, ss, fx
      printf "\npaste into docs/SETUP.md (Recorded results):\n| %s | %s · %s | %d of %d merged | %.1f min per item | %d tokens | %d CI fixes |\n", \
        today, (engine != "" ? engine : eng), (model != "" ? model : mdl), merged, n, tsum / 60 / n, toks, fx
    }'
}

if [[ -n "$TABLE" ]]; then print_table "$TABLE"; exit 0; fi

# ── The run ──────────────────────────────────────────────────────────────────
[[ -n "$REPO" ]]  || { echo "error: --repo OWNER/NAME is required (an empty repository made for this)" >&2; usage >&2; exit 2; }
[[ "$REPO" == */* ]] || { echo "error: --repo must look like OWNER/NAME (got '$REPO')" >&2; exit 2; }
[[ -n "$MODEL" ]] || { echo "error: --model is required, so a result says what produced it" >&2; exit 2; }
[[ "$ITEMS" == all || "$ITEMS" =~ ^[0-9]+$ ]] || { echo "error: --items must be a number or all (got '$ITEMS')" >&2; exit 2; }
[[ -f "$FIXTURE/PLAN.md" ]] || { echo "error: fixture missing: $FIXTURE/PLAN.md" >&2; exit 1; }
[[ -n "$DIR" ]] || DIR="${TMPDIR:-/tmp}/agentloop-bench-$(date +%Y%m%d-%H%M%S)"
VERIFY="$(cat "$FIXTURE/VERIFY_CMD")"

step() { printf '> %s\n' "$*"; }
run()  { if (( DRY )); then printf '    would run: %s\n' "$*"; else "$@"; fi; }

echo "bench: ${ENGINE:-opencode} · $MODEL · items: $ITEMS · repo: $REPO · scratch: $DIR"
(( DRY )) && echo "(dry run: nothing below is executed)"

step "clone the empty repository"
run git clone "https://github.com/$REPO.git" "$DIR"
if (( ! DRY )) && [[ -n "$(git -C "$DIR" rev-parse --verify -q HEAD 2>/dev/null || true)" ]]; then
  echo "error: $REPO is not empty — the benchmark needs a repository made for it" >&2; exit 1
fi

step "copy the fixture and install agentloop from this checkout"
if (( DRY )); then
  echo "    would copy $FIXTURE/PLAN.md and install.sh from $ROOT"
else
  cp "$FIXTURE/PLAN.md" "$DIR/PLAN.md"
  "$ROOT/install.sh" "$DIR" >/dev/null   # PLAN.md is a user file: the copy above stays
  { echo; cat "$FIXTURE/AGENTS.reference.md"; } >> "$DIR/AGENTS.md"
fi

step "save the settings (engine, models, local gate)"
run bash -c "cd '$DIR' && ./run.sh --save MODEL='$MODEL' ${SMALL:+--save SMALL_MODEL='$SMALL'} ${ENGINE:+--save ENGINE='$ENGINE'} --save VERIFY_CMD='$VERIFY'"

step "commit and publish the starting point (main)"
run bash -c "cd '$DIR' && git add -A && git commit -qm 'chore: install agentloop and the benchmark plan' && git push -q -u origin HEAD:main"

step "labels and auto-merge on the repository"
run bash -c "cd '$DIR' && ./run.sh --github-setup"

step "run the plan"
run bash -c "cd '$DIR' && mkdir -p logs && ./run.sh -n '$ITEMS' 2>&1 | tee logs/bench-run.out | tail -40"

step "result"
if (( DRY )); then
  echo "    would print the table from $DIR/logs/history.tsv"
else
  print_table "$DIR/logs/history.tsv"
fi

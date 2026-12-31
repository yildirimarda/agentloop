#!/usr/bin/env bash
# Generates internal/prompts/tmpl/*.tmpl from the prompt functions of tests/oracle/run-legacy.sh: each function
# runs with sentinel values (@@NAME@@) in place of its inputs, and the output is the template the
# Go code fills in. The source of the prompt texts is the frozen oracle, tests/oracle/run-legacy.sh.
#   scripts/gen-prompts.sh           rewrite the templates
#   scripts/gen-prompts.sh --check   exit 1 when the committed templates are out of date
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="$ROOT/tests/oracle/run-legacy.sh"
OUT="$ROOT/internal/prompts/tmpl"
if [[ "${1:-}" == "--check" ]]; then
  TMPOUT="$(mktemp -d)"; trap 'rm -rf "$TMPOUT"' EXIT
  OUT="$TMPOUT"
fi
mkdir -p "$OUT"

fn() {   # print a top-level function of run.sh: up to the first closing brace that completes it
  # (a heredoc may hold a line that is only "}", so each candidate end is syntax-checked)
  local acc="" line started=0 chk
  chk="$(mktemp)"
  while IFS= read -r line; do
    if (( ! started )); then
      [[ "$line" == "$1() {"* ]] || continue
      started=1
    fi
    acc="$acc$line"$'\n'
    if [[ "$line" == "}" ]]; then
      printf '%s' "$acc" > "$chk"
      if bash -n "$chk" 2>/dev/null; then printf '%s' "$acc"; rm -f "$chk"; return 0; fi
    fi
  done < "$SRC"
  rm -f "$chk"; return 1
}

# render NAME 'function call' [setup]: run the call with the given functions defined
render() {
  local call="$2" setup="${3:-}" file="$OUT/$1.tmpl"
  local defs=""
  for f in $FUNCS; do defs="$defs$(fn "$f")"$'\n'; done
  bash -c "$setup
$defs
$call" > "$file"
}

FUNCS="prompt_nudge prompt_ci_fix prompt_conflict prompt_verify_fix prompt_item_verify_fix prompt_host_verify_fix prompt_pr_review prompt_lint prompt_init prompt_replan graph_section prompt_issue prompt_review learn_clause discovery_clause branch_clause prompt_item"
STUBS='
skill_load_line() { printf "@@SKILL_LOAD:%s@@" "$1"; }
skills_present() { printf "@@SKILLS_PRESENT@@"; }
BASE_BRANCH=@@BASE_BRANCH@@; SKILLS_DIR=@@SKILLS_DIR@@; ISSUE_NUM=@@ISSUE_NUM@@; REVIEW_PR=@@REVIEW_PR@@
ARG_TEXT=@@ARG_TEXT@@; _title=@@TITLE@@; _author=@@AUTHOR@@; _body=@@BODY@@; _comments=@@COMMENTS@@; _branch=@@BRANCH@@; _feedback=@@FEEDBACK@@
TRUST_INPUT=1; LEARN=1; DISCOVER=1; RESUME_ACTIVE=0; AMBITIOUS=0; _plan_pr=0; ITEM_ROLE_TEXT=""'

render nudge          'prompt_nudge @@ITEM@@' "$STUBS"
render nudge_noitem   'prompt_nudge' "$STUBS"
render ci_fix         'prompt_ci_fix @@ITEM@@ @@PR@@ @@LOG@@' "$STUBS"
render conflict       'prompt_conflict @@ITEM@@ @@PR@@ @@FILES@@' "${STUBS//skill_load_line() \{ printf \"@@SKILL_LOAD:%s@@\" \"\$1\"; \}/skill_load_line() \{ printf \"@@SKILL_TOP@@\"; \}}"
render verify_fix     'prompt_verify_fix @@ITEM@@ @@PR@@ @@LOG@@' "$STUBS"
render item_verify_fix 'prompt_item_verify_fix @@ITEM@@ @@PR@@ @@LOG@@' "$STUBS"
render host_verify_fix 'prompt_host_verify_fix @@ITEM@@ @@PR@@' "$STUBS"
render pr_review      'prompt_pr_review @@ITEM@@ @@PR@@' "$STUBS"
render lint           'prompt_lint' "$STUBS"
render init           'prompt_init' "$STUBS"
render replan         'prompt_replan' "$STUBS"
render replan_ambitious 'prompt_replan' "$STUBS; AMBITIOUS=1"
render graph_section  'graph_section @@GRAPH@@' "$STUBS"
render issue          'prompt_issue' "$STUBS; _comments=''"
render issue_comments 'prompt_issue' "$STUBS"
render issue_comments_maint 'prompt_issue' "$STUBS; TRUST_INPUT=0"
render review         'prompt_review' "$STUBS"
render review_plan    'prompt_review' "$STUBS; _plan_pr=1"
render learn_on       'learn_clause' "$STUBS"
render learn_off      'learn_clause' "$STUBS; LEARN=0"
render discovery_on   'discovery_clause' "$STUBS"
render discovery_off  'discovery_clause' "$STUBS; DISCOVER=0"
render branch_fresh   'branch_clause' "$STUBS"
render branch_resume  'branch_clause' "$STUBS; RESUME_ACTIVE=1"
# prompt_item with its fragments as markers: the Go code composes the optional parts
render item           'learn_clause() { printf "@@LEARN@@"; }; discovery_clause() { printf "@@DISCOVERY@@"; }; branch_clause() { printf "@@BRANCH_CLAUSE@@"; }; graph_section() { printf "@@GRAPH_SECTION@@"; }
prompt_item @@ITEM@@ @@DETAILS@@ @@GRAPH@@' "$STUBS; ITEM_ROLE_TEXT=@@ROLE@@"

if [[ "${1:-}" == "--check" ]]; then
  diff -rq "$ROOT/internal/prompts/tmpl" "$OUT" >/dev/null 2>&1 || { echo "internal/prompts/tmpl is out of date: run scripts/gen-prompts.sh" >&2; exit 1; }
fi

#!/usr/bin/env bash
# Installer test suite. Run from anywhere: bash tests/install-test.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

# The suite creates throwaway repos and commits in them. CI runners have no
# git identity configured, so carry one via environment — repo- and
# machine-config independent, and it never touches the runner's global config.
export GIT_AUTHOR_NAME="agentloop-test"  GIT_AUTHOR_EMAIL="test@agentloop.local"
export GIT_COMMITTER_NAME="agentloop-test" GIT_COMMITTER_EMAIL="test@agentloop.local"

# no test may reach the network for the Go binary: point the release URL at a folder that is not there
export AGENTLOOP_BIN_BASE_URL="file://$TMP/no-assets"

# the loop is the Go binary: build it through Docker (scripts/go.sh) and let every installed run.sh use it
if ! "$ROOT/scripts/go.sh" build >"$TMP/gobuild.out" 2>&1; then
  if [[ -x "$ROOT/dist/agentloop" ]] && ! docker info >/dev/null 2>&1 && ! command -v go >/dev/null 2>&1; then
    echo "note: no Docker and no go here: testing the existing dist/agentloop (it may not match the source)" >&2
  else
    tail -5 "$TMP/gobuild.out" >&2; fail "the Go binary could not be built: scripts/go.sh build (it needs Docker or a go on the PATH)"
  fi
fi
export AGENTLOOP_BIN="$ROOT/dist/agentloop"

cd "$TMP"
git init -q proj
cd proj
git commit --allow-empty -q -m init

# ── 1. Fresh install ─────────────────────────────────────────────────────────
"$ROOT/install.sh" . >/dev/null

EXPECTED=(
  run.sh setup-github.sh CLAUDE.md .mcp.json .claude/settings.json
  .github/workflows/automerge.yml .github/workflows/release.yml
  PLAN.md AGENTS.md opencode.json Dockerfile.agent .github/workflows/ci.yml
  .agentloop .gitignore ci-proposals/agentloop-run.yml
  .agents/roles/developer.md .agents/roles/tester.md .agents/roles/analyst.md .agents/roles/reviewer.md .agents/roles/security.md
  .agents/roles/debugger.md .agents/roles/refactorer.md .agents/roles/docs.md .agents/roles/architect.md .agents/roles/devops.md
  .agents/skills/agentloop-ci-fix/SKILL.md
  .agents/skills/agentloop-ci-proposals/SKILL.md
  .agents/skills/agentloop-dependencies/SKILL.md
  .agents/skills/agentloop-graph-navigation/SKILL.md
  .agents/skills/agentloop-merge-conflicts/SKILL.md
  .agents/skills/agentloop-plan-items/SKILL.md
  .agents/skills/agentloop-pull-request/SKILL.md
  .agents/skills/agentloop-skill-authoring/SKILL.md
  .agents/skills/agentloop-testing/SKILL.md
)
for f in "${EXPECTED[@]}"; do
  [[ -e "$f" ]] || fail "missing after install: $f"
done
[[ -x run.sh && -x setup-github.sh ]] || fail "scripts not executable"

bash -n run.sh && bash -n setup-github.sh || fail "installed scripts have syntax errors"
python3 -c "import json;[json.load(open(f)) for f in ['opencode.json','.mcp.json','.claude/settings.json']]" \
  || fail "installed JSON invalid"

grep -qxF "logs/" .gitignore           || fail ".gitignore missing logs/"
grep -qxF "*.agentloop-new" .gitignore || fail ".gitignore missing *.agentloop-new"
grep -q "^version=" .agentloop         || fail ".agentloop stamp malformed"

# run.sh --next works pre-docker (exits before any docker/keychain check)
./run.sh --next >/dev/null || fail "run.sh --next failed on fresh install"

# ── The cloud-run proposal: a user file, valid YAML, never a live workflow, not re-added once applied ─
grep -q '^  ci-proposals/agentloop-run.yml$' "$ROOT/install.sh" || fail "agentloop-run.yml is not listed in USER_FILES"
[[ ! -e .github/workflows/agentloop-run.yml ]] || fail "the installer must never write the cloud-run workflow itself"
_y="ci-proposals/agentloop-run.yml"
grep -q '^name: agentloop-run$' "$_y" && grep -q '^on:' "$_y" && grep -q '^jobs:' "$_y" || fail "agentloop-run.yml lacks name, on or jobs"
grep -q "$(printf '\t')" "$_y" && fail "agentloop-run.yml contains a tab (invalid YAML)"
grep -q 'persist-credentials: false' "$_y" || fail "agentloop-run.yml must not leave GITHUB_TOKEN credentials in the checkout"
if python3 -c "import yaml" 2>/dev/null; then
  python3 - "$_y" <<'PY' || fail "agentloop-run.yml does not parse as the expected workflow"
import sys, yaml
d = yaml.safe_load(open(sys.argv[1]))
on = d.get("on", d.get(True))          # YAML 1.1 reads the key "on" as True
assert "workflow_dispatch" in on, on
steps = d["jobs"]["loop"]["steps"]
assert any("run.sh -n" in (s.get("run") or "") for s in steps), "no loop step"
PY
elif command -v ruby >/dev/null 2>&1 && ruby -ryaml -e 'exit 0' 2>/dev/null; then
  ruby -ryaml -e 'd = YAML.load_file(ARGV[0]); abort "no jobs" unless d["jobs"] && d["jobs"]["loop"]' "$_y" \
    || fail "agentloop-run.yml does not parse (ruby)"
fi
# once a human moved it into .github/workflows/, --update must not bring the proposal back
_ap="$TMP/applied"
git init -q "$_ap" && ( cd "$_ap" && git commit --allow-empty -q -m init && "$ROOT/install.sh" . >/dev/null )
[[ -f "$_ap/ci-proposals/agentloop-run.yml" ]] || fail "fresh install did not add the cloud-run proposal"
( cd "$_ap" && mkdir -p .github/workflows && git mv -f ci-proposals/agentloop-run.yml .github/workflows/agentloop-run.yml 2>/dev/null || mv ci-proposals/agentloop-run.yml .github/workflows/agentloop-run.yml )
( cd "$_ap" && "$ROOT/install.sh" . --update > "$TMP/applied.out" 2>&1 )
[[ ! -e "$_ap/ci-proposals/agentloop-run.yml" ]] || fail "--update re-added a proposal that was already applied"
grep -q 'applied    ci-proposals/agentloop-run.yml' "$TMP/applied.out" || fail "--update did not say the proposal was already applied"
# a proposal that was removed without being applied comes back (it is still on offer)
rm -rf "$_ap/.github/workflows/agentloop-run.yml"
( cd "$_ap" && "$ROOT/install.sh" . --update >/dev/null )
[[ -f "$_ap/ci-proposals/agentloop-run.yml" ]] || fail "--update did not restore a proposal that was never applied"

# ── The quick start only shows flags that exist (checked against --help) ─────
_qs="$(awk '/^## Quick start/{f=1; next} /^\*\*Contents\*\*/{f=0} f' "$ROOT/docs/SETUP.md")"
[[ -n "$_qs" ]] || fail "docs/SETUP.md has no quick start section"
_run_help="$(./run.sh --help 2>&1)"
for _fl in $(grep -oE '\./run\.sh --[a-z-]+' <<< "$_qs" | sed 's#\./run\.sh ##' | sort -u); do
  grep -qF -- "$_fl" <<< "$_run_help" || fail "quick start uses ./run.sh $_fl, which is not in ./run.sh --help"
done
grep -qE '\./run\.sh --save' <<< "$_qs" && grep -qF -- '--save' <<< "$_run_help" || fail "quick start must use --save to keep the model"
[[ "$(grep -c '^[0-9]\. \*\*' <<< "$_qs")" == 8 ]] || fail "quick start should have its eight numbered steps"

# ── Every setting key of run.sh is documented (SETUP.md or README.md) ──────────
_keys="$(python3 - "$ROOT/tests/oracle/run-legacy.sh" <<'PY'
import re, sys
m = re.search(r'SETTING_KEYS="(.*?)"\n', open(sys.argv[1]).read(), re.S)
print(m.group(1))
PY
)"
[[ -n "$_keys" ]] || fail "could not read SETTING_KEYS from run.sh"
for _k in $_keys; do
  grep -qw -- "$_k" "$ROOT/docs/SETUP.md" "$ROOT/README.md" || fail "setting $_k is in run.sh but documented nowhere (docs/SETUP.md or README.md)"
done

# ── Every role shipped in template/.agents/roles is installed (listed in USER_FILES)
for _r in "$ROOT"/template/.agents/roles/*.md; do
  grep -q "^  .agents/roles/$(basename "$_r")\$" "$ROOT/install.sh" || fail "role $(basename "$_r") is in template/.agents/roles but not in USER_FILES"
  [[ -s "$_r" ]] || fail "role $(basename "$_r") is empty"
done

# ── 2. Re-install without --update must refuse ───────────────────────────────
if "$ROOT/install.sh" . >/dev/null 2>&1; then
  fail "second install should refuse without --update"
fi

# ── 3. --update refreshes and preserves ──────────────────────────────────────
"$ROOT/install.sh" . --update >/dev/null || fail "--update failed"

# User customisation + UNCHANGED template → kept, and NO .agentloop-new spam
echo "# local customisation" >> AGENTS.md
"$ROOT/install.sh" . --update >/dev/null
grep -q "local customisation" AGENTS.md || fail "--update clobbered a user file"
[[ -f AGENTS.md.agentloop-new ]] && fail "unwanted .agentloop-new when template did not change"

# User customisation + CHANGED template → kept, and .agentloop-new offered
cp -R "$ROOT" "$TMP/src2"
echo "# template evolved" >> "$TMP/src2/template/AGENTS.md"
"$TMP/src2/install.sh" . --update >/dev/null
grep -q "local customisation" AGENTS.md || fail "changed-template update clobbered a user file"
[[ -f AGENTS.md.agentloop-new ]] || fail "expected AGENTS.md.agentloop-new after template change"
grep -q "template evolved" AGENTS.md.agentloop-new || fail ".agentloop-new is not the new template"
rm -f AGENTS.md.agentloop-new

# Managed file: local edits are overwritten by --update (stamp marks it ours)
echo "# tamper" >> run.sh
"$ROOT/install.sh" . --update >/dev/null
grep -q "tamper" run.sh && fail "--update did not refresh a managed file"

# ── 4. Model flags ────────────────────────────────────────────────────────────
"$ROOT/install.sh" . --update --model foo/bar --small-model openrouter/foo/baz >/dev/null
python3 - <<'PY' || fail "model flags not applied"
import json
d = json.load(open("opencode.json"))
assert d["model"] == "openrouter/foo/bar", d["model"]
assert d["small_model"] == "openrouter/foo/baz", d["small_model"]
PY
# provider-qualified ids are kept as given (a first real run got openrouter/nvidia-nim/...)
"$ROOT/install.sh" . --update --model nvidia-nim/nvidia/some-model --small-model nvidia-nim/nvidia/small-model >/dev/null
python3 - <<'PY' || fail "provider-qualified model ids were rewritten"
import json
d = json.load(open("opencode.json"))
assert d["model"] == "nvidia-nim/nvidia/some-model", d["model"]
assert d["small_model"] == "nvidia-nim/nvidia/small-model", d["small_model"]
PY
# a provider the project declares itself counts too; a plain vendor id still gets the prefix
python3 - <<'PY'
import json
d = json.load(open("opencode.json"))
d.setdefault("provider", {})["my-gateway"] = {"npm": "@ai-sdk/openai-compatible", "options": {}}
open("opencode.json", "w").write(json.dumps(d, indent=2) + "\n")
PY
"$ROOT/install.sh" . --update --model my-gateway/team/model --small-model plain/vendor-model >/dev/null
python3 - <<'PY' || fail "declared provider or plain id handled wrongly"
import json
d = json.load(open("opencode.json"))
assert d["model"] == "my-gateway/team/model", d["model"]
assert d["small_model"] == "openrouter/plain/vendor-model", d["small_model"]
PY
"$ROOT/install.sh" . --update --model foo/bar --small-model openrouter/foo/baz >/dev/null

# ── 5. --dry-run changes nothing ──────────────────────────────────────────────
before="$(find . -type f | sort | md5sum 2>/dev/null || find . -type f | sort | md5)"
"$ROOT/install.sh" . --update --dry-run >/dev/null
after="$(find . -type f | sort | md5sum 2>/dev/null || find . -type f | sort | md5)"
[[ "$before" == "$after" ]] || fail "--dry-run created or removed files"

# ── 6. Non-git target refused without --force ─────────────────────────────────
mkdir "$TMP/notgit"
if "$ROOT/install.sh" "$TMP/notgit" >/dev/null 2>&1; then
  fail "install into non-git dir should refuse without --force"
fi
"$ROOT/install.sh" "$TMP/notgit" --force >/dev/null || fail "--force into non-git dir failed"

# ── 7. Fresh install into a project that ALREADY has these files ─────────────
cd "$TMP"
git init -q proj2 && cd proj2 && git commit --allow-empty -q -m init

echo "# my project rules" > CLAUDE.md
printf '%s\n' '{"mcpServers":{"mydb":{"command":"db-mcp","args":[]}}}' > .mcp.json
mkdir -p .claude
printf '%s\n' '{"permissions":{"allow":["Bash(ls)"],"deny":["Bash(rm -rf /)"]},"other":"keep-me"}' > .claude/settings.json
printf '%s\n' '# Plan' '- [ ] my existing item' > PLAN.md
printf '%s\n' '#!/bin/bash' 'echo my own runner' > run.sh
mkdir -p .github/workflows
printf '%s\n' 'name: my-pipeline' 'on: [push]' 'jobs:' '  build-and-test:' '    runs-on: ubuntu-latest' '    steps:' '      - run: echo hi' > .github/workflows/ci.yml

"$ROOT/install.sh" . >/dev/null 2>&1 || fail "install into pre-populated project failed"

# CLAUDE.md: merged, both contents present, exactly one import line
grep -q "my project rules" CLAUDE.md         || fail "CLAUDE.md lost user content"
grep -q '^@AGENTS.md' CLAUDE.md              || fail "CLAUDE.md missing @AGENTS.md import"
# .mcp.json: both servers
python3 - <<'PY' || fail ".mcp.json merge wrong"
import json
d = json.load(open(".mcp.json"))
assert "mydb" in d["mcpServers"], "user server lost"
assert "graphify" not in d["mcpServers"], "graphify belongs in the agent image, not in .mcp.json"
PY
# settings.json: user rules + ours, unrelated keys preserved
python3 - <<'PY' || fail ".claude/settings.json merge wrong"
import json
d = json.load(open(".claude/settings.json"))
assert "Bash(ls)" in d["permissions"]["allow"], "user allow lost"
assert "Bash(rm -rf /)" in d["permissions"]["deny"], "user deny lost"
assert "Bash(terraform apply)" in d["permissions"]["deny"], "template deny not merged"
assert d.get("other") == "keep-me", "unrelated key lost"
for rule in ("Edit(.agents/skills/agentloop-*/**)", "Write(.agents/skills/agentloop-*/**)", "Edit(.github/workflows/**)"):
    assert rule in d["permissions"]["deny"], "template deny missing: " + rule
PY
# PLAN.md: authoritative, untouched, no .new
grep -q "my existing item" PLAN.md           || fail "PLAN.md was modified"
[[ -f PLAN.md.agentloop-new ]] && fail "PLAN.md should never get a .agentloop-new"
# foreign run.sh: kept, ours as .new
grep -q "my own runner" run.sh               || fail "foreign run.sh was clobbered"
# the second install (--update, stamped) must not turn the foreign run.sh into ours either
"$ROOT/install.sh" . --update >/dev/null 2>&1 || true
grep -q "my own runner" run.sh               || fail "foreign run.sh was overwritten by --update"
# and --uninstall must leave it alone as well
"$ROOT/install.sh" . --uninstall >/dev/null 2>&1 || true
grep -q "my own runner" run.sh               || fail "foreign run.sh was removed by --uninstall"
[[ ! -e .agentloop ]]                        || fail "--uninstall left the stamp"
"$ROOT/install.sh" . >/dev/null 2>&1 || true   # back to an installed state for the sections below
[[ -f run.sh.agentloop-new ]]                || fail "expected run.sh.agentloop-new for foreign file"
# existing CI: authoritative — kept untouched, and NO .agentloop-new noise
grep -q "build-and-test" .github/workflows/ci.yml || fail "existing ci.yml was clobbered"
[[ -f .github/workflows/ci.yml.agentloop-new ]] && fail "existing CI should not get a .agentloop-new"

# ── 8. Merges are idempotent ──────────────────────────────────────────────────
"$ROOT/install.sh" . --update >/dev/null 2>&1
n="$(grep -c '^@AGENTS.md' CLAUDE.md)"
[[ "$n" == "1" ]] || fail "CLAUDE.md import duplicated on re-run (count=$n)"
python3 - <<'PY' || fail "mcp merge not idempotent"
import json
d = json.load(open(".mcp.json"))
assert set(d["mcpServers"]) == {"mydb"}, sorted(d["mcpServers"])
PY

# an earlier release's graphify entry is removed on update (the agent image carries the server now), the user's own stay
printf '%s\n' '{"mcpServers":{"mydb":{"command":"db-mcp","args":[]},"graphify":{"command":"/opt/graphify/bin/python","args":["-m","graphify.serve","graphify-out/graph.json"]}}}' > .mcp.json
"$ROOT/install.sh" . --update >/dev/null 2>&1
python3 - <<'PY' || fail "the old graphify entry of .mcp.json was not migrated"
import json
d = json.load(open(".mcp.json"))
assert set(d["mcpServers"]) == {"mydb"}, sorted(d["mcpServers"])
PY

# ── 9. --dry-run announces the right actions on a fresh target ────────────────
cd "$TMP"
git init -q proj3 && cd proj3 && git commit --allow-empty -q -m init
dryout="$("$ROOT/install.sh" . --dry-run)"
grep -q '\[dry\] install   run.sh' <<< "$dryout"   || fail "dry-run: missing install action for run.sh"
grep -q '\[dry\] install   PLAN.md' <<< "$dryout"  || fail "dry-run: missing install action for PLAN.md"
[[ -e run.sh || -e PLAN.md || -e .agentloop ]] && fail "dry-run created files on a fresh target"

# ── 10. --check reports installed version; --uninstall removes only ours ─────
cd "$TMP/proj"
# capture-then-grep: grep -q on a live pipe would SIGPIPE the installer's
# later output lines and trip pipefail
chk_out="$("$ROOT/install.sh" . --check)"
grep -q '^installed: ' <<< "$chk_out" || fail "--check did not report installed version"
"$ROOT/install.sh" . --uninstall >/dev/null
[[ -e run.sh ]] && fail "--uninstall left run.sh behind"
[[ -e setup-github.sh ]] && fail "--uninstall left setup-github.sh behind"
[[ -e .agentloop ]] && fail "--uninstall left the stamp behind"
[[ -e AGENTS.md.agentloop-new ]] && fail "--uninstall left .agentloop-new files behind"
grep -q "local customisation" AGENTS.md || fail "--uninstall touched a user file (AGENTS.md)"
[[ -e PLAN.md && -e opencode.json && -e Dockerfile.agent ]] || fail "--uninstall removed user files"

# the installer refuses to run against its own source repository (a missing target defaults to the
# current directory, so --update or --uninstall from a clone used to rewrite the clone)
if out="$("$ROOT/install.sh" "$ROOT" --uninstall 2>&1)"; then fail "install.sh --uninstall accepted its own source repository as the target"; fi
case "$out" in *"source repository"*) ;; *) fail "refusal for the source repository is not explained: $out" ;; esac
[[ -f "$ROOT/run.sh" && -f "$ROOT/setup-github.sh" ]] || fail "the refused uninstall still deleted files in the source repository"
[[ -e CLAUDE.md && -e .mcp.json && -e .claude/settings.json ]] || fail "--uninstall removed merged files"
"$ROOT/install.sh" . >/dev/null 2>&1 || fail "reinstall after --uninstall failed"
[[ -x run.sh && -f .agentloop ]] || fail "reinstall incomplete"

# ── 11. Live-stream parsers handle both engines' recorded event shapes ───────
# Extract stream_view from the installed run.sh and feed it fixture lines
# captured from real sessions. Guards the parsers against schema regressions.
eval "$(sed -n '/^stream_view()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
sv_out="$(printf '%s\n' \
  '{"type":"tool_use","part":{"type":"tool","tool":"bash","state":{"status":"completed","input":{"command":"git status"}},"metadata":{"openrouter":{"reasoning_details":[{"type":"reasoning.text","text":"Check the branch first."}]}}}}' \
  '{"type":"step_finish","part":{"type":"step-finish","tokens":{"total":10309}}}' \
  '{"type":"text","part":{"type":"text","text":"All done."}}' \
  '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash"},{"type":"text","text":"claude says hi"}]}}' \
  '{"type":"error","error":{"message":"rate limited"}}' \
  'not json at all' \
  | stream_view)"
grep -q '⋯ Check the branch first.' <<< "$sv_out" || fail "stream_view: reasoning not shown"
grep -q '→ bash: git status' <<< "$sv_out"        || fail "stream_view: tool+input not shown"
grep -q 'step done (10k tok)' <<< "$sv_out"       || fail "stream_view: step tokens not shown"
grep -q 'All done.' <<< "$sv_out"                 || fail "stream_view: opencode text not shown"
grep -q '→ Bash' <<< "$sv_out"                    || fail "stream_view: claude tool_use not shown"
grep -q '✖ rate limited' <<< "$sv_out"            || fail "stream_view: error not shown"

# Claude Code: tool inputs, MCP status, thinking, failed results; OpenCode skills
cl_out="$(printf '%s\n' \
  '{"type":"system","subtype":"init","model":"claude-sonnet-x","mcp_servers":[{"name":"graphify","status":"connected"}]}' \
  '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"uv run pytest -q"}}]}}' \
  '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/work/src/app.py"}}]}}' \
  '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"agentloop-ci-fix"}}]}}' \
  '{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"The test fails on Windows."}]}}' \
  '{"type":"result","subtype":"error_max_turns","is_error":true,"result":"Reached max turns"}' \
  '{"type":"tool_use","part":{"tool":"skill","state":{"input":{"name":"agentloop-testing"}}}}' \
  | stream_view)"
grep -q '· claude-sonnet-x · mcp: graphify connected' <<< "$cl_out" || fail "stream_view: claude init/MCP status not shown"
grep -q '→ Bash: uv run pytest -q' <<< "$cl_out"          || fail "stream_view: claude Bash command not shown"
grep -q '→ Read: /work/src/app.py' <<< "$cl_out"          || fail "stream_view: claude file path not shown"
grep -q '→ Skill: agentloop-ci-fix' <<< "$cl_out"         || fail "stream_view: claude skill load not shown"
grep -q '⋯ The test fails on Windows.' <<< "$cl_out"      || fail "stream_view: claude thinking not shown"
grep -q '✖ Reached max turns' <<< "$cl_out"               || fail "stream_view: claude failed result not shown"
grep -q '→ skill: agentloop-testing' <<< "$cl_out"        || fail "stream_view: opencode skill load not shown"

# Codex fixtures (shapes verbatim from the official --json docs)
cx_out="$(printf '%s\n' \
  '{"type":"thread.started","thread_id":"0199a213-81c0-7800-8aa1-bbab2a035a53"}' \
  '{"type":"item.started","item":{"id":"item_1","type":"command_execution","command":"bash -lc ls","status":"in_progress"}}' \
  '{"type":"item.completed","item":{"id":"item_2","type":"reasoning","text":"List the repo first."}}' \
  '{"type":"item.completed","item":{"id":"item_3","type":"agent_message","text":"Repo contains docs and examples."}}' \
  '{"type":"turn.completed","usage":{"input_tokens":24763,"cached_input_tokens":24448,"output_tokens":122}}' \
  '{"type":"turn.failed","error":{"message":"model overloaded"}}' \
  | stream_view)"
grep -q '→ exec: bash -lc ls' <<< "$cx_out"              || fail "stream_view: codex command not shown"
grep -q '⋯ List the repo first.' <<< "$cx_out"           || fail "stream_view: codex reasoning not shown"
grep -q 'Repo contains docs and examples.' <<< "$cx_out" || fail "stream_view: codex agent_message not shown"
grep -q 'turn done (24k tok)' <<< "$cx_out"              || fail "stream_view: codex turn tokens not shown"
grep -q '✖ turn failed: model overloaded' <<< "$cx_out"  || fail "stream_view: codex turn.failed not shown"

# ── 12. --only installs the requested subset and nothing else ─────────────────
mkdir -p "$TMP/only" && cd "$TMP/only"
git init -q . && git commit -q --allow-empty -m init
"$ROOT/install.sh" . --only workflows,claude >/dev/null
[[ -e .github/workflows/automerge.yml ]] || fail "--only workflows: automerge.yml missing"
[[ -e .github/workflows/ci.yml ]]        || fail "--only workflows: ci.yml missing"
[[ -e .github/workflows/release.yml ]]   || fail "--only workflows: release.yml missing"
[[ -e CLAUDE.md && -e .mcp.json && -e .claude/settings.json ]] || fail "--only claude: merge files missing"
[[ -e run.sh ]]        && fail "--only: run.sh installed outside subset"
[[ -e PLAN.md ]]       && fail "--only: PLAN.md installed outside subset"
[[ -e opencode.json ]] && fail "--only: opencode.json installed outside subset"
grep -q '^only=workflows,claude' .agentloop || fail "--only: subset not recorded in stamp"
# invalid group must die
"$ROOT/install.sh" . --only nonsense >/dev/null 2>&1 && fail "--only accepted an unknown group"
# a later full --update fills in the rest
"$ROOT/install.sh" . --update >/dev/null
[[ -x run.sh && -e PLAN.md && -e opencode.json ]] || fail "--update after --only did not complete the install"

# ── 13. Token-budget config landed intact ─────────────────────────────────────
cd "$TMP/proj"
grep -q -- "--headroom" "$ROOT/tests/oracle/run-legacy.sh" || fail "run.sh lacks --headroom flag"
grep -q "OPENCODE_CONFIG_CONTENT" "$ROOT/tests/oracle/run-legacy.sh" || fail "run.sh lacks headroom config override"
# ── 13b. Failure handling, watchdog, NVIDIA wiring ───────────────────────────
grep -q "NVIDIA_API_KEY" "$ROOT/tests/oracle/run-legacy.sh"      || fail "run.sh lacks NVIDIA_API_KEY passthrough"
grep -q -- "--stall-timeout" "$ROOT/tests/oracle/run-legacy.sh"  || fail "run.sh lacks --stall-timeout"
grep -q "agentloop.run" "$ROOT/tests/oracle/run-legacy.sh"       || fail "run.sh does not label its containers"
grep -q -- "--stall-timeout" <<< "$(./run.sh --help)" || fail "--help does not document --stall-timeout"
# keep_branch_and_return: back on main, branch kept, dirty leftovers stashed
mkdir -p "$TMP/kb" && cd "$TMP/kb"
git init -q -b main . && git commit -q --allow-empty -m init
git switch -q -c agent/demo && echo x > f.txt && git add f.txt && git commit -q -m work && echo y > dirty.txt
# shellcheck disable=SC2034  # read and set by the eval'd keep_branch_and_return
BASE_BRANCH=main MODE=plan KEPT_BRANCH=""
eval "$(sed -n '/^keep_branch_and_return()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
kb_out="$(keep_branch_and_return "CI failing" 7)"
[[ "$(git rev-parse --abbrev-ref HEAD)" == "main" ]] || fail "keep_branch_and_return: not back on main"
git rev-parse --verify -q agent/demo >/dev/null     || fail "keep_branch_and_return: work branch was deleted"
[[ -z "$(git status --porcelain)" ]]                || fail "keep_branch_and_return: tree not clean"
[[ -n "$(git stash list)" ]]                        || fail "keep_branch_and_return: leftovers not stashed"
grep -q "git switch agent/demo" <<< "$kb_out"    || fail "keep_branch_and_return: missing inspect hint"
grep -q "start again from main" <<< "$kb_out" || fail "keep_branch_and_return: missing restart hint"
grep -q "gh pr close 7" <<< "$kb_out"            || fail "keep_branch_and_return: missing PR close hint"
grep -q "./run.sh --resume agent/demo all" <<< "$kb_out" || fail "keep_branch_and_return: missing resume-all hint"
grep -q "re-applies the stashed leftovers" <<< "$kb_out"  || fail "keep_branch_and_return: resume hint does not mention the stash"
# ci_fail_log: per-job log, noise stripped, retried when the first pass is empty
mkdir -p "$TMP/cf" && cd "$TMP/cf"
info() { echo "  $*"; }
sleep() { :; }
CF_CALLS="$TMP/cf/calls"; : > "$CF_CALLS"
gh_c() {
  case "$*" in
    "pr view 9 --json headRefOid -q .headRefOid") echo abc123 ;;
    api*) echo x >> "$CF_CALLS"; [[ "$(wc -l < "$CF_CALLS")" -ge 2 ]] && printf '41\trust\n' ;;
    "run view 41 --json jobs"*) printf '77\trust (windows-latest)\n' ;;
    "run view --job 77 --log-failed")
      printf 'rust (windows-latest)\tUNKNOWN STEP\t2026-10-30T11:30:30.8Z error: unused imports: `Arch`\n'
      printf 'rust (windows-latest)\tUNKNOWN STEP\t2026-10-30T11:30:34.9Z Post job cleanup.\n'
      printf 'rust (windows-latest)\tUNKNOWN STEP\t2026-10-30T11:30:35.2Z git version 2.56.0.windows.2\n' ;;
  esac
}
eval "$(sed -n '/^_clean_job_log()/,/^}$/p;/^_ci_fail_log_once()/,/^}$/p;/^ci_fail_log()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
cf_out="$(ci_fail_log 9 2>/dev/null)"
grep -q "FAILED JOB: rust / rust (windows-latest)" <<< "$cf_out" || fail "ci_fail_log: job header missing (empty first pass not retried?)"
grep -q 'error: unused imports: `Arch`' <<< "$cf_out"          || fail "ci_fail_log: compiler error missing"
grep -q "UNKNOWN STEP" <<< "$cf_out"                             && fail "ci_fail_log: column prefix not stripped"
grep -q "git version" <<< "$cf_out"                              && fail "ci_fail_log: post-job cleanup noise not cut"
ls "$TMP"/cf/logs/*-cifail.txt >/dev/null 2>&1                      || fail "ci_fail_log: no trace file written"
unset -f gh_c sleep info
cd "$TMP/proj"

# require_secret: a missing keychain entry must stop the run in the MAIN shell
# (a die inside "$(...)" only ends the subshell and the run went on with an
# empty token), and a present one is assigned without a subshell.
rs_out="$(
  eval "$(sed -n '/^die()/p;/^secret_env_name()/,/^}$/p;/^secret_optional()/,/^}$/p;/^require_secret()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  security() { [[ "$3" == "present" ]] && echo "s3cret" || return 44; }
  require_secret GOT present
  echo "got=$GOT"
  require_secret NOPE missing-entry 2>/dev/null
  echo "SHOULD-NOT-REACH"
)" && fail "require_secret: missing secret did not exit non-zero"
grep -q "got=s3cret" <<< "$rs_out"        || fail "require_secret: present secret not assigned"
grep -q "SHOULD-NOT-REACH" <<< "$rs_out"  && fail "require_secret: run continued after a missing secret"
grep -q 'mktemp -t' "$ROOT/tests/oracle/run-legacy.sh" && fail "run.sh uses BSD-only 'mktemp -t' (breaks on GNU/Linux)"

# ensure_automerge_label: bash (not the model) guarantees the "automated"
# label, and a PR the agent flagged for a human is reported instead of waited on.
(
  eval "$(sed -n '/^info()/p;/^pr_labels()/p;/^PR_TITLE_RE=/p;/^pr_title_and_body()/,/^}$/p;/^size_hold()/,/^}$/p;/^risk_hold()/,/^}$/p;/^pr_flag_phrase()/,/^}$/p;/^ensure_automerge_label()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  # read by the functions eval'd above; risk policy off, the label logic is under test
  export ITEM_APPROVE="" HUMAN_PATHS="" MAX_PR_LINES=0
  PR_FLAG=""
  EDITS="$TMP/label-edits"; : > "$EDITS"
  gh_c() {
    case "$*" in
      "pr view "*"--json labels"*) printf '%s\n' $FAKE_LABELS ;;
      "pr edit "*) echo "$*" >> "$EDITS" ;;
    esac
  }
  FAKE_LABELS="" ensure_automerge_label 5 >/dev/null || fail "label: unlabelled PR reported as flagged"
  grep -q "pr edit 5 --add-label automated" "$EDITS" || fail "label: 'automated' not added to an unlabelled PR"
  : > "$EDITS"
  FAKE_LABELS="automated" ensure_automerge_label 6 >/dev/null || fail "label: automated PR reported as flagged"
  [[ -s "$EDITS" ]] && fail "label: relabelled a PR that already had 'automated'"
  FAKE_LABELS="automated blocked" ensure_automerge_label 7 >/dev/null && fail "label: blocked PR not reported"
  [[ "$PR_FLAG" == "blocked" ]] || fail "label: PR_FLAG not set to blocked"
  FAKE_LABELS="plan" ensure_automerge_label 8 >/dev/null && fail "label: plan-labelled item PR not reported"
  exit 0
) || exit 1
grep -q 'PROT_RC=\$?' setup-github.sh || fail "setup-github.sh lost the branch-protection status capture"
awk '/PROT_RC=\$\?/{found=NR} /gh api -X PUT/{api=NR} END{exit !(found>api && found-api<25)}' setup-github.sh \
  || fail "setup-github.sh: PROT_RC must be captured right after the protection API call"

python3 -c "
import json
d = json.load(open('opencode.json'))
assert d['compaction']['prune'] is True
assert d['tool_output']['max_lines'] == 500
assert d['provider']['openrouter']['options']['setCacheKey'] is True
" || fail "opencode.json token-budget settings missing"
grep -q "Output discipline" AGENTS.md || fail "AGENTS.md lacks output-discipline section"

# ── 13a. Git guard: force/delete/main pushes and leaked secrets are refused ──
mkdir -p "$TMP/gg" && cd "$TMP/gg"
git init -q --bare remote.git
git clone -q remote.git work 2>/dev/null && cd work
git symbolic-ref HEAD refs/heads/main
git commit -q --allow-empty -m init && git push -q origin main 2>/dev/null
mkdir -p logs
(
  # shellcheck disable=SC2034  # REPO_DIR is read by the eval'd write_git_guard
  REPO_DIR="$PWD"; GUARD_MOUNT=""
  eval "$(sed -n '/^write_git_guard()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  write_git_guard
  [[ "$GUARD_MOUNT" == "$PWD/logs/.git-guard:/usr/local/sbin/git:ro" ]] || fail "git guard: wrong mount spec: $GUARD_MOUNT"
) || exit 1
G="$PWD/logs/.git-guard"
[[ -x "$G" ]] || fail "git guard: not written/executable"
refused() { if "$G" "$@" >/dev/null 2>&1; then fail "git guard let through: git $*"; fi; }
"$G" status >/dev/null || fail "git guard: non-push command not passed through"
refused push origin main            # on main
refused push -u origin HEAD         # HEAD is main
git switch -q -c agent/work && echo ok > f.txt && git add f.txt && git commit -qm work
refused push --force origin HEAD
refused push -f origin HEAD
refused push -uf origin HEAD
refused push origin +HEAD
refused push origin HEAD:main
refused push origin agent/work:refs/heads/master
refused push origin :agent/work
refused push --delete origin agent/work
refused -C "$PWD" push --force origin HEAD
"$G" push -q -u origin HEAD 2>/dev/null || fail "git guard: refused a normal work-branch push"
git --git-dir=../remote.git rev-parse -q --verify refs/heads/agent/work >/dev/null || fail "git guard: normal push did not reach the remote"
# routes to main the command line does not spell out: --all, wildcards,
# push config, aliases — with local main ahead of the remote, each would move it
git switch -q main && git commit -q --allow-empty -m "local main commit" && git switch -q agent/work
refused push --all origin
refused push origin 'refs/heads/*:refs/heads/*'
refused -c push.default=matching push origin
refused -c remote.origin.push=main:main push origin
refused -c alias.p=push p origin main
[[ "$(git --git-dir=../remote.git rev-parse main)" == "$(git rev-parse main~1)" ]] || fail "git guard: remote main moved"
"$G" push -q origin HEAD 2>/dev/null || fail "git guard: refused a plain push of the work branch"
# the guard must find the real git even when its own directory is on PATH
# under another spelling (trailing slash) — no exec loop
if command -v timeout >/dev/null 2>&1; then
  mkdir -p "$TMP/ggbin" && cp "$G" "$TMP/ggbin/git"
  timeout 10 env PATH="$TMP/ggbin/:$PATH" "$TMP/ggbin/git" --version >/dev/null \
    || fail "git guard: could not find the real git past itself on PATH"
fi
export OPENROUTER_API_KEY="sk-or-v1-testsecretvalue0123456789"
echo "key=$OPENROUTER_API_KEY" > leaked.txt && git add leaked.txt && git commit -qm "oops"
gg_err="$("$G" push origin HEAD 2>&1)" && fail "git guard: pushed a commit containing a secret"
grep -q 'OPENROUTER_API_KEY' <<< "$gg_err" || fail "git guard: secret refusal does not name the variable"
grep -q 'testsecretvalue' <<< "$gg_err"    && fail "git guard: refusal message leaked the secret itself"
unset OPENROUTER_API_KEY
"$G" push -q origin HEAD 2>/dev/null || fail "git guard: push refused once the secret is gone from the env"
cd "$TMP/proj"

# ── 13b'. Item details: indented lines under the next item ───────────────────
(
  eval "$(sed -n '/^SKIP_ITEMS=/p;/^plan_pick()/,/^}$/p;/^plan_details()/p' "$ROOT/tests/oracle/run-legacy.sh")"
  PLAN="$TMP/details-plan.md"
  printf '%s\n' '# Plan' '- [x] done item' '  - detail of a DONE item' \
    '- [ ] next item' '  - limit 5 per minute' '	- tab-indented detail' '    - nested detail' \
    '  - [ ] nested checkbox ends the details' '  - not reached' > "$PLAN"
  got="$(plan_details)"
  [[ "$got" == "$(printf '%s\n' '- limit 5 per minute' '- tab-indented detail' '  - nested detail')" ]] \
    || fail "plan_details: unexpected details: [$got]"
  printf '%s\n' '- [ ] item' '  - first' '' '  - after a blank line' > "$PLAN"
  [[ "$(plan_details)" == "- first" ]] || fail "plan_details: a blank line must end the details"
  printf '%s\n' '- [ ] item' 'not indented' > "$PLAN"
  [[ -z "$(plan_details)" ]] || fail "plan_details: an unindented line is not a detail"
  exit 0
) || exit 1

# ── 13d. MAX_ITEM_TOKENS: token totals per engine; the watchdog kills at the cap ─
if command -v jq >/dev/null 2>&1; then
# the settings below are read by the functions eval'd out of run.sh
# shellcheck disable=SC2034
(
  eval "$(sed -n '/^session_tokens()/,/^}$/p;/^repeat_tail()/,/^}$/p;/^agent_watchdog()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  log="$TMP/tok.jsonl"
  printf '%s\n' '{"type":"step_finish","part":{"tokens":{"total":1000}}}' \
    '{"type":"step_finish","part":{"tokens":{"total":2500}}}' 'not json {' > "$log"
  [[ "$(session_tokens "$log")" == 3500 ]] || fail "session_tokens: opencode step totals wrong ($(session_tokens "$log"))"
  printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":700,"output_tokens":300}}' > "$log"
  [[ "$(session_tokens "$log")" == 1000 ]] || fail "session_tokens: codex usage wrong"
  printf '%s\n' '{"type":"assistant","message":{"usage":{"input_tokens":400,"output_tokens":100},"content":[]}}' \
    '{"type":"result","usage":{"input_tokens":400,"output_tokens":100}}' > "$log"
  [[ "$(session_tokens "$log")" == 500 ]] || fail "session_tokens: claude usage wrong (the result event must not count twice)"
  : > "$log"
  [[ "$(session_tokens "$log")" == 0 ]] || fail "session_tokens: an empty log is not 0"
  # the watchdog: three loop turns, then the stubbed sleep ends the loop
  docker() { case "$1" in kill) echo "$2" >> "$TMP/killed" ;; esac; return 0; }
  _turns=0; sleep() { _turns=$(( _turns + 1 )); (( _turns <= 3 )); }
  flag="$TMP/wdflag"; : > "$flag"; rm -f "$TMP/killed"
  printf '%s\n' '{"type":"step_finish","part":{"tokens":{"total":3000}}}' > "$log"
  STALL_MIN=0; ITEM_TOKENS=0; MAX_ITEM_TOKENS=4000; LOOP_REPEAT=0
  agent_watchdog box "$log" "$flag"
  [[ ! -s "$flag" && ! -e "$TMP/killed" ]] || fail "watchdog: killed a session under the cap"
  _turns=0; ITEM_TOKENS=1500
  agent_watchdog box "$log" "$flag"
  grep -q 'item token cap reached: 4500 tokens used, over MAX_ITEM_TOKENS=4000' "$flag" || fail "watchdog: cap reason missing ($(cat "$flag"))"
  grep -qx box "$TMP/killed" || fail "watchdog: the container was not killed at the cap"
  : > "$flag"; rm -f "$TMP/killed"; _turns=0; MAX_ITEM_TOKENS=0
  agent_watchdog box "$log" "$flag"
  [[ ! -s "$flag" && ! -e "$TMP/killed" ]] || fail "watchdog: MAX_ITEM_TOKENS=0 must never kill"
  # LOOP_REPEAT: repeat_tail counts the trailing run of identical calls, per engine
  oc() { printf '{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"%s"}}}}\n' "$1"; }
  { oc "ls"; oc "uv run pytest"; oc "uv run pytest"; oc "uv run pytest"; } > "$log"
  [[ "$(repeat_tail "$log")" == "$(printf '3\tbash {"command":"uv run pytest"}')" ]] || fail "repeat_tail: opencode run wrong ($(repeat_tail "$log"))"
  { oc "uv run pytest"; oc "uv run pytest"; oc "ls"; } > "$log"
  [[ "$(repeat_tail "$log" | cut -f1)" == 1 ]] || fail "repeat_tail: an earlier run must not count once another call follows"
  printf '%s\n' '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/a"}}]}}' \
    '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/a"}}]}}' > "$log"
  [[ "$(repeat_tail "$log" | cut -f1)" == 2 ]] || fail "repeat_tail: claude tool_use blocks not counted"
  printf '%s\n' '{"type":"item.started","item":{"type":"command_execution","command":"make"}}' \
    '{"type":"item.completed","item":{"type":"command_execution","command":"make"}}' \
    '{"type":"item.started","item":{"type":"command_execution","command":"make"}}' > "$log"
  [[ "$(repeat_tail "$log" | cut -f1)" == 2 ]] || fail "repeat_tail: codex command_execution not counted"
  : > "$log"
  [[ "$(repeat_tail "$log" | cut -f1)" == 0 ]] || fail "repeat_tail: an empty log is not 0"
  # the watchdog kills at the limit and not below it
  { for _k in 1 2 3 4 5; do oc "same"; done; } > "$log"
  : > "$flag"; rm -f "$TMP/killed"; _turns=0; MAX_ITEM_TOKENS=0; LOOP_REPEAT=6
  agent_watchdog box "$log" "$flag"
  [[ ! -s "$flag" && ! -e "$TMP/killed" ]] || fail "watchdog: killed a session below LOOP_REPEAT"
  _turns=0; LOOP_REPEAT=5
  agent_watchdog box "$log" "$flag"
  grep -q 'loop detected: the same tool call 5 times in a row (bash {"command":"same"})' "$flag" || fail "watchdog: loop reason missing ($(cat "$flag"))"
  grep -qx box "$TMP/killed" || fail "watchdog: the container was not killed on a loop"
  : > "$flag"; rm -f "$TMP/killed"; _turns=0; LOOP_REPEAT=0
  agent_watchdog box "$log" "$flag"
  [[ ! -s "$flag" && ! -e "$TMP/killed" ]] || fail "watchdog: LOOP_REPEAT=0 must never kill"
  exit 0
) || exit 1
fi

# ── 13c. Skills: shipped, valid, listed, owned correctly ─────────────────────
# Every template skill directory is registered in install.sh (and vice versa)
# and passes the same checks the engines apply (name = dir, description).
for d in "$ROOT"/template/.agents/skills/*/; do
  s="$(basename "$d")"
  grep -q "^  .agents/skills/$s/SKILL.md$" "$ROOT/install.sh" || fail "skill $s is not in install.sh MANAGED_FILES"
done
(
  eval "$(sed -n '/^skill_field()/,/^}$/p;/^skill_problems()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  for f in "$ROOT"/template/.agents/skills/*/SKILL.md; do
    probs="$(skill_problems "$f")"
    [[ -z "$probs" ]] || fail "template skill $f: $probs"
    case "$(basename "$(dirname "$f")")" in agentloop-*) : ;; *) fail "template skill without agentloop- prefix: $f" ;; esac
    lines="$(wc -l < "$f" | tr -d ' ')"
    (( lines <= 120 )) || fail "template skill $f has $lines lines — keep skills short (progressive disclosure)"
  done
  exit 0
) || exit 1
sk_out="$(./run.sh --skills)" || fail "run.sh --skills failed on a fresh install"
grep -q "agentloop-ci-fix" <<< "$sk_out" || fail "--skills does not list agentloop-ci-fix"
# a malformed project skill is flagged (and makes --skills exit 1)
mkdir -p .agents/skills/Bad_Skill && printf '%s\n' '---' 'name: other' '---' 'body' > .agents/skills/Bad_Skill/SKILL.md
if ./run.sh --skills > "$TMP/sk.txt" 2>&1; then fail "--skills accepted a malformed skill"; fi
grep -q "does not match its directory" "$TMP/sk.txt" || fail "--skills did not explain the name mismatch"
rm -rf .agents/skills/Bad_Skill
# a managed skill is refreshed on --update; a project skill is never touched
echo "tamper" >> .agents/skills/agentloop-testing/SKILL.md
mkdir -p .agents/skills/run-db && printf '%s\n' '---' 'name: run-db' 'description: Start the local db.' '---' > .agents/skills/run-db/SKILL.md
"$ROOT/install.sh" . --update >/dev/null
grep -q "^tamper" .agents/skills/agentloop-testing/SKILL.md && fail "--update did not refresh a managed skill"
[[ -f .agents/skills/run-db/SKILL.md ]] || fail "--update touched a project skill"
# --only skills installs the skills and nothing else
mkdir -p "$TMP/onlysk" && (cd "$TMP/onlysk" && git init -q . && git commit -q --allow-empty -m init \
  && "$ROOT/install.sh" . --only skills >/dev/null) || fail "--only skills failed"
[[ -f "$TMP/onlysk/.agents/skills/agentloop-ci-fix/SKILL.md" ]] || fail "--only skills: skills missing"
[[ -e "$TMP/onlysk/run.sh" ]] && fail "--only skills installed run.sh"
# an untouched skeleton PLAN.md follows the template on --update (so --init
# still recognises it); a plan someone wrote in is never touched
mkdir -p "$TMP/skel" && (cd "$TMP/skel" && git init -q . && git commit -q --allow-empty -m init \
  && "$ROOT/install.sh" . >/dev/null) || fail "skeleton test: install failed"
cp -R "$ROOT" "$TMP/src3" && printf '%s\n' '' '<!-- a newer skeleton -->' >> "$TMP/src3/template/PLAN.md"
"$TMP/src3/install.sh" "$TMP/skel" --update >/dev/null || fail "skeleton test: update failed"
grep -q "a newer skeleton" "$TMP/skel/PLAN.md" || fail "--update did not refresh an untouched skeleton PLAN.md"
init_out="$(cd "$TMP/skel" && ./run.sh --init "x" 2>&1 || true)"
grep -q "untouched installer skeleton" <<< "$init_out" || fail "--init no longer recognises the skeleton after --update"
echo "- [ ] my real item" >> "$TMP/skel/PLAN.md"
printf '%s\n' '<!-- newer still -->' >> "$TMP/src3/template/PLAN.md"
"$TMP/src3/install.sh" "$TMP/skel" --update >/dev/null || fail "skeleton test: second update failed"
grep -q "my real item" "$TMP/skel/PLAN.md" || fail "--update overwrote a PLAN.md someone wrote in"
grep -q "newer still" "$TMP/skel/PLAN.md" && fail "--update templated over an edited PLAN.md"
# an agentloop-new copy of a skill (depth 4) is removed by --uninstall too
mkdir -p "$TMP/skel/.agents/skills/agentloop-testing" && echo x > "$TMP/skel/.agents/skills/agentloop-testing/SKILL.md.agentloop-new"
"$ROOT/install.sh" "$TMP/skel" --uninstall >/dev/null
[[ -e "$TMP/skel/.agents/skills/agentloop-testing/SKILL.md.agentloop-new" ]] && fail "--uninstall left a skill's .agentloop-new"
# an older template without skills (installer from main + --ref <old tag>)
cp -R "$ROOT" "$TMP/oldsrc" && rm -rf "$TMP/oldsrc/template/.agents"
mkdir -p "$TMP/oldref" && (cd "$TMP/oldref" && git init -q . && git commit -q --allow-empty -m init)
old_out="$("$TMP/oldsrc/install.sh" "$TMP/oldref")" || fail "install from a template without skills failed"
grep -q "skipped    .agents/skills/agentloop-ci-fix/SKILL.md" <<< "$old_out" || fail "missing template file not reported as skipped"
[[ -x "$TMP/oldref/run.sh" ]] || fail "install from an older template did not install run.sh"
# --uninstall removes agentloop's skills, keeps the project's
"$ROOT/install.sh" . --uninstall >/dev/null
[[ -e .agents/skills/agentloop-ci-fix ]] && fail "--uninstall left an agentloop skill directory"
[[ -f .agents/skills/run-db/SKILL.md ]] || fail "--uninstall removed a project skill"
"$ROOT/install.sh" "$TMP/onlysk" --uninstall >/dev/null
[[ -e "$TMP/onlysk/.agents" ]] && fail "--uninstall left an empty .agents/ behind"
"$ROOT/install.sh" . >/dev/null 2>&1 || fail "reinstall after skills uninstall failed"

# ── 13d. Rate-limit arithmetic ───────────────────────────────────────────────
# shellcheck disable=SC2034  # read by the eval'd functions
RPM=0 RPD=0 TPM=0 TPD=0 ITPM=0 OTPM=0
# shellcheck disable=SC2034  # set and read by the eval'd rate functions
RATE_WHY=""
mkdir -p "$TMP/rate" && cd "$TMP/rate"
RATE_LEDGER="$TMP/rate/ledger"
eval "$(sed -n '/^rate_wait_for()/,/^}$/p;/^rate_wait_secs()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
now="$(date +%s)"
printf '%s\n' "$((now - 50)) 100 10" "$((now - 20)) 300 30" > "$RATE_LEDGER"
w="$(rate_wait_for req 60 2 1)"
[[ "$w" -ge 10 && "$w" -le 12 ]] || fail "rate: 2 requests in the last minute, RPM 2 — expected ~11s, got $w"
[[ "$(rate_wait_for req 60 3 1)" == 0 ]] || fail "rate: RPM 3 still has room for one more"
[[ "$(rate_wait_for in 60 500 150)" -gt 0 ]] || fail "rate: 400 input tokens + 150 expected must wait under ITPM 500"
[[ "$(rate_wait_for in 60 600 150)" == 0 ]] || fail "rate: ITPM 600 fits 400 + 150"
[[ "$(rate_wait_for out 60 40 20)" -gt 0 ]] || fail "rate: OTPM 40 cannot fit 40 + 20"
[[ "$(rate_wait_for tok 60 100 500)" == 0 ]] || fail "rate: one request larger than the limit must not wait forever"
# shellcheck disable=SC2034  # read by the eval'd rate_wait_secs
RPM=0
# shellcheck disable=SC2034
TPM=450
r="$(rate_wait_secs 100 50)"
[[ "${r%%|*}" -gt 0 && "${r#*|}" == "TPM (450)" ]] || fail "rate: wait_secs gave '$r'"
: > "$RATE_LEDGER"
[[ "$(rate_wait_secs 1 1)" == "0|" ]] || fail "rate: an empty ledger must never wait"
# Cached prompt tokens: what each engine's usage event adds up to in the ledger.
if command -v jq >/dev/null 2>&1; then
  eval "$(sed -n '/^rate_gate()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  rate_record() { echo "$1 $2" >> "$TMP/rate/seen"; }
  rate_hold() { :; }
  gate_lines() {   # RATE_CACHE value; stdin = engine events → prints "in out" per request
    # shellcheck disable=SC2034  # read by the eval'd rate_gate
    RATE_CACHE="$1"; : > "$TMP/rate/seen"; rate_gate >/dev/null; cat "$TMP/rate/seen"
  }
  oc='{"type":"step_finish","part":{"tokens":{"input":100,"output":50,"cache":{"read":5000,"write":200},"total":5350}}}'
  cx='{"type":"turn.completed","usage":{"input_tokens":6000,"cached_input_tokens":5000,"output_tokens":40}}'
  cl='{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"cache_read_input_tokens":4000,"cache_creation_input_tokens":300,"output_tokens":20}}}'
  ol='{"type":"step_finish","part":{"tokens":{"total":900}}}'
  [[ "$(printf '%s\n' "$oc" | gate_lines 1)" == "5300 50" ]] || fail "rate cache: opencode cache read+write must count as input"
  [[ "$(printf '%s\n' "$oc" | gate_lines 0)" == "100 50"  ]] || fail "rate cache: RATE_CACHE=0 must ignore opencode cache tokens"
  [[ "$(printf '%s\n' "$cx" | gate_lines 1)" == "6000 40" ]] || fail "rate cache: codex input already includes the cache"
  [[ "$(printf '%s\n' "$cx" | gate_lines 0)" == "1000 40" ]] || fail "rate cache: RATE_CACHE=0 must subtract codex cached tokens"
  [[ "$(printf '%s\n' "$cl" | gate_lines 1)" == "4310 20" ]] || fail "rate cache: claude cache read+creation must count as input"
  [[ "$(printf '%s\n' "$cl" | gate_lines 0)" == "10 20"   ]] || fail "rate cache: RATE_CACHE=0 must ignore claude cache tokens"
  [[ "$(printf '%s\n' "$ol" | gate_lines 1)" == "900 0"   ]] || fail "rate cache: a total-only event must still be recorded"
  unset -f rate_record rate_hold gate_lines rate_gate
  # Transient provider errors: which session endings are worth a retry.
  eval "$(sed -n '/^session_transient_error()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"
  mkdir -p "$TMP/ste"
  ste() {   # LOG CONTENT → "code|message|retry-after" or "no"
    printf '%s\n' "$1" > "$TMP/ste/log"
    session_transient_error "$TMP/ste/log" | tr '\t' '|' || echo no
  }
  [[ "$(ste '{"type":"step_start"}
{"type":"error","error":{"name":"APIError","data":{"message":"Too Many Requests","statusCode":429,"isRetryable":true,"responseHeaders":{"retry-after":"7"}}}}')" == "429|Too Many Requests|7" ]] \
    || fail "transient: a 429 with retry-after must be retried and report the header"
  [[ "$(ste '{"type":"error","error":{"name":"APIError","data":{"message":"Cannot connect to API","isRetryable":true}}}')" == "error|Cannot connect to API|0" ]] \
    || fail "transient: a retryable connection error must be retried"
  [[ "$(ste '{"type":"error","error":{"name":"UnknownError","data":{"message":"The operation timed out."}}}')" == "error|The operation timed out.|0" ]] \
    || fail "transient: a timeout must be retried"
  [[ "$(ste '{"type":"result","is_error":true,"result":"API Error: 529 overloaded"}')" == "error|API Error: 529 overloaded|0" ]] \
    || fail "transient: claude's overloaded result must be retried"
  [[ "$(ste '{"type":"error","error":{"data":{"message":"Unauthorized","statusCode":401,"isRetryable":false}}}')" == no ]] \
    || fail "transient: an auth error must NOT be retried"
  [[ "$(ste '{"type":"error","error":{"data":{"message":"Insufficient credits","statusCode":402}}}')" == no ]] \
    || fail "transient: a billing error must NOT be retried"
  [[ "$(ste '{"type":"error","error":{"data":{"message":"x","statusCode":429,"isRetryable":true}}}
{"type":"step_finish","part":{"tokens":{"total":5}}}')" == no ]] \
    || fail "transient: an error the session recovered from is not a reason to retry"
  [[ "$(ste '{"type":"result","is_error":true,"result":"Reached max turns"}')" == no ]] \
    || fail "transient: max turns is not a provider hiccup"
  [[ "$(ste '{"type":"error","error":{"message":"push failed"}}')" == no ]] \
    || fail "transient: an arbitrary failure must NOT be retried"
  [[ "$(ste 'garbage
{"type":"step_fin')" == no ]] || fail "transient: a truncated log must not match"
  [[ "$(ste '{"type":"step_start"}
{"type":"step_finish","part":{"reason":"length","tokens":{"output":0,"reasoning":16384}}}')" == length\|* ]] \
    || fail "transient: a session ending on a length-truncated step must be retried"
  [[ "$(ste '{"type":"step_finish","part":{"reason":"length","tokens":{}}}
{"type":"step_start"}
{"type":"step_finish","part":{"reason":"stop","tokens":{}}}')" == no ]] \
    || fail "transient: a length step the session moved past is not a reason to retry"
  unset -f ste session_transient_error
fi
cd "$TMP"

# ── 13b. Platform profiles: install --profile, remembered on --update, uninstall ──
# A fixture source (copy of this repo's installer + template) with a demo profile.
FIX="$TMP/fixsrc"; mkdir -p "$FIX"
cp "$ROOT/install.sh" "$FIX/"; cp -R "$ROOT/template" "$FIX/template"; cp "$ROOT/version.txt" "$FIX/" 2>/dev/null || echo 0.0.0 > "$FIX/version.txt"
P="$FIX/template/profiles/demo"; mkdir -p "$P/skills/agentloop-demo"
printf 'IMAGE=agent-demo\nPLATFORM=linux/amd64\n' > "$P/profile.env"
printf 'FROM ubuntu:24.04\n# demo profile image\n' > "$P/Dockerfile.agent"
printf '## Demo profile\n\nRun demo-test.\n' > "$P/AGENTS.section.md"
printf -- '---\nname: agentloop-demo\ndescription: demo\n---\nv1\n' > "$P/skills/agentloop-demo/SKILL.md"
cd "$TMP"; git init -q proj4 && cd proj4 && git commit --allow-empty -q -m init
"$FIX/install.sh" . --profile demo >/dev/null || fail "profile: install failed"
[[ -f profiles/demo.env ]] || fail "profile: profiles/demo.env missing"
[[ -f .agents/skills/agentloop-demo/SKILL.md ]] || fail "profile: skill missing"
cmp -s Dockerfile.agent "$P/Dockerfile.agent" || fail "profile: Dockerfile.agent is not the profile's"
[[ "$(grep -c '^<!-- agentloop-profile:demo -->$' AGENTS.md)" == 1 ]] || fail "profile: AGENTS.md section not appended exactly once"
grep -q '^profile=demo$' .agentloop || fail "profile: stamp lacks profile=demo"
grep -q '^profile-file:profiles/demo.env$' .agentloop || fail "profile: stamp lacks the managed file list"
# --update without the flag keeps the profile and refreshes its managed files
printf -- '---\nname: agentloop-demo\ndescription: demo\n---\nv2\n' > "$P/skills/agentloop-demo/SKILL.md"
"$FIX/install.sh" . --update >/dev/null || fail "profile: update failed"
grep -q '^v2$' .agents/skills/agentloop-demo/SKILL.md || fail "profile: --update did not refresh the profile skill"
[[ "$(grep -c '^<!-- agentloop-profile:demo -->$' AGENTS.md)" == 1 ]] || fail "profile: AGENTS.md section duplicated on update"
# unknown / path-like names and a release without profiles
"$FIX/install.sh" . --update --profile nope >"$TMP/prof.out" 2>&1 && fail "profile: an unknown profile was accepted"
grep -qE "has no profile 'nope' \(available: .*demo" "$TMP/prof.out" || fail "profile: unknown-profile message wrong"
"$FIX/install.sh" . --update --profile ../x >/dev/null 2>&1 && fail "profile: a path-like name was accepted"
cd "$TMP"; git init -q proj5 && cd proj5 && git commit --allow-empty -q -m init
"$ROOT/install.sh" . --profile windows >"$TMP/prof.out" 2>&1 && fail "profile: a release without that profile accepted it"
grep -q "has no profile 'windows'" "$TMP/prof.out" || fail "profile: missing-profile message wrong"
[[ ! -e run.sh ]] || fail "profile: nothing may be installed when the profile is unknown"
cd "$TMP/proj4"
"$FIX/install.sh" . --uninstall >/dev/null || fail "profile: uninstall failed"
[[ ! -e profiles/demo.env && ! -e .agents/skills/agentloop-demo/SKILL.md ]] || fail "profile: uninstall left managed profile files"
[[ -e Dockerfile.agent && -e AGENTS.md ]] || fail "profile: uninstall removed user files"
cd "$TMP"

# ── 13b2. The shipped android profile: image has JDK + Android SDK + every default tool
cd "$TMP"; git init -q proj6 && cd proj6 && git commit --allow-empty -q -m init
"$ROOT/install.sh" . --profile android >/dev/null || fail "android profile: install failed"
A=Dockerfile.agent
grep -qE '^FROM ubuntu:24.04(@sha256:[0-9a-f]{64})?$' "$A" && ! grep -q '^FROM --platform' "$A" || fail "android profile: image must be native (no FROM --platform)"
grep -q 'aapt2FromMavenOverride' "$A" && grep -q 'AAPT2_ARM64_SHA256' "$A" || fail "android profile: pinned arm64 aapt2 override missing"
grep -q 'openjdk-17-jdk-headless' "$A" || fail "android profile: no JDK"
grep -q 'ANDROID_HOME=/opt/android-sdk' "$A" && grep -q 'sdkmanager --licenses' "$A" || fail "android profile: SDK not set up"
grep -q '/home/agent/.gradle' "$A" || fail "android profile: .gradle mount point not pre-created"
[[ -f profiles/android.env ]] || fail "android profile: profiles/android.env not installed"
grep -q '^<!-- agentloop-profile:android -->$' AGENTS.md && grep -q 'scripts/gradle-quiet.sh' AGENTS.md && grep -q '2 minutes' AGENTS.md || fail "android profile: AGENTS.md lacks the Gradle section"
grep -q 'ARG GRADLE_VERSION' Dockerfile.agent && grep -q 'ARG WARM_GRADLE' Dockerfile.agent || fail "android profile: Gradle install / warm-up missing from the Dockerfile"
for _sk in agentloop-android agentloop-android-ui-tests; do
  [[ -f ".agents/skills/$_sk/SKILL.md" ]] || fail "android profile: skill $_sk not installed"
  grep -q "^profile-file:.agents/skills/$_sk/SKILL.md$" .agentloop || fail "android profile: skill $_sk not recorded as a profile file"
  _probs="$(eval "$(sed -n '/^skill_field()/,/^}$/p;/^skill_problems()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"; skill_problems ".agents/skills/$_sk/SKILL.md")"
  [[ -z "$_probs" ]] || fail "android profile: skill $_sk: $_probs"
  (( $(wc -l < ".agents/skills/$_sk/SKILL.md") <= 120 )) || fail "android profile: skill $_sk is longer than 120 lines"
done
[[ -f ci-proposals/ci.yml ]] && grep -q 'git mv -f ci-proposals/ci.yml .github/workflows/ci.yml' ci-proposals/ci.yml || fail "android profile: ci-proposals/ci.yml missing or without the apply command"
[[ "$(awk '/^jobs:/{j=1;next} j&&/^[^ #]/{j=0} j&&/^  [A-Za-z0-9_-]+:/{print $1}' ci-proposals/ci.yml)" == "ci:" ]] || fail "android profile: the CI proposal must define exactly one job named ci"
python3 -c "import yaml" 2>/dev/null && { python3 -c "import sys,yaml; yaml.safe_load(open(sys.argv[1]))" ci-proposals/ci.yml || fail "android profile: the CI proposal is not valid YAML"; }
! cmp -s ci-proposals/ci.yml .github/workflows/ci.yml || fail "android profile: the installer must never put the proposal into .github/workflows/"
grep -q '^hash:ci-proposals/ci.yml=' .agentloop || fail "android profile: the CI proposal is not tracked as a user file"
[[ -x scripts/gradle-quiet.sh ]] || fail "android profile: scripts/gradle-quiet.sh missing or not executable"
grep -q '^scripts/gradle-quiet.sh$' <(grep '^profile-file:' .agentloop | cut -d: -f2-) || fail "android profile: gradle-quiet.sh not recorded as a profile file"
grep -qx 'IMAGE=agent-android' profiles/android.env && grep -qx 'CACHE_VOLUMES=gradle' profiles/android.env \
  && grep -q '^VERIFY_CMD=scripts/gradle-quiet.sh ' profiles/android.env || fail "android profile: android.env lacks IMAGE, CACHE_VOLUMES or VERIFY_CMD"
grep -qE '^(PLATFORM|HOST_VERIFY_CMD)=' profiles/android.env && fail "android profile: android.env must not set PLATFORM (native image) or HOST_VERIFY_CMD"
_keys="$(sed -n '/^SETTING_KEYS=/,/"$/p' "$ROOT/tests/oracle/run-legacy.sh")"
for _k in $(grep -oE '^[A-Z_]+=' profiles/android.env | tr -d =); do
  grep -qw -- "$_k" <<< "$_keys" || fail "android profile: android.env sets '$_k', which is not a run.sh setting"
done
for _tool in opencode-ai claude-code @openai/codex headroom-ai graphifyy terraform; do
  grep -q -- "$_tool" "$A" || fail "android profile: lost the default tool '$_tool' (keep it in step with template/Dockerfile.agent)"
  grep -q -- "$_tool" "$ROOT/template/Dockerfile.agent" || fail "default Dockerfile no longer has '$_tool'; update this check"
done
"$ROOT/install.sh" . --uninstall >/dev/null || fail "android profile: uninstall failed"
[[ -e ci-proposals/ci.yml ]] || fail "android profile: uninstall removed the user's CI proposal"
[[ ! -e scripts/gradle-quiet.sh && ! -e profiles/android.env && ! -e .agents/skills/agentloop-android/SKILL.md ]] || fail "android profile: uninstall left managed profile files"
cd "$TMP"

# ── 13b3. The shipped apple profile: Swift toolchain (checksum-pinned) + every default tool
cd "$TMP"; git init -q proj7 && cd proj7 && git commit --allow-empty -q -m init
"$ROOT/install.sh" . --profile apple >/dev/null || fail "apple profile: install failed"
A=Dockerfile.agent
grep -qE '^FROM ubuntu:24.04(@sha256:[0-9a-f]{64})?$' "$A" && ! grep -q '^FROM --platform' "$A" || fail "apple profile: image must be native (no FROM --platform)"
grep -q 'ARG SWIFT_VERSION=' "$A" && grep -qE 'ARG SWIFT_SHA256=[0-9a-f]{64}$' "$A" && grep -q 'sha256sum -c' "$A" || fail "apple profile: Swift toolchain is not version- and checksum-pinned"
grep -q 'ubuntu2404-aarch64' "$A" || fail "apple profile: not the Ubuntu 24.04 aarch64 toolchain"
grep -q '/home/agent/.swiftpm' "$A" || fail "apple profile: .swiftpm mount point not pre-created"
grep -q 'swift test' "$A" || fail "apple profile: no swift build/test smoke test in the Dockerfile"
for _tool in opencode-ai claude-code @openai/codex headroom-ai graphifyy terraform; do
  grep -q -- "$_tool" "$A" || fail "apple profile: lost the default tool '$_tool' (keep it in step with template/Dockerfile.agent)"
done
[[ -f profiles/apple.env ]] || fail "apple profile: profiles/apple.env not installed"
grep -q '^<!-- agentloop-profile:apple -->$' AGENTS.md && grep -q 'scripts/swift-quiet.sh' AGENTS.md && grep -q 'scripts/tart-verify.sh' AGENTS.md && grep -q 'must stay thin' AGENTS.md || fail "apple profile: AGENTS.md lacks the Apple section"
[[ "$(grep -c '^<!-- agentloop-profile:apple -->$' AGENTS.md)" == 1 ]] || fail "apple profile: AGENTS.md section duplicated"
"$ROOT/install.sh" . --update >/dev/null 2>&1 || fail "apple profile: update failed"
[[ "$(grep -c '^<!-- agentloop-profile:apple -->$' AGENTS.md)" == 1 ]] || fail "apple profile: the AGENTS.md section was added again on update"
for _sk in agentloop-ios agentloop-macos; do
  [[ -f ".agents/skills/$_sk/SKILL.md" ]] || fail "apple profile: skill $_sk not installed"
  grep -q "^profile-file:.agents/skills/$_sk/SKILL.md$" .agentloop || fail "apple profile: skill $_sk not recorded as a profile file"
  _probs="$(eval "$(sed -n '/^skill_field()/,/^}$/p;/^skill_problems()/,/^}$/p' "$ROOT/tests/oracle/run-legacy.sh")"; skill_problems ".agents/skills/$_sk/SKILL.md")"
  [[ -z "$_probs" ]] || fail "apple profile: skill $_sk: $_probs"
  (( $(wc -l < ".agents/skills/$_sk/SKILL.md") <= 120 )) || fail "apple profile: skill $_sk is longer than 120 lines"
done
grep -q 'swift-tools-version:6.0' .agents/skills/agentloop-ios/SKILL.md && grep -q '27.2' .agents/skills/agentloop-ios/SKILL.md || fail "apple profile: the ios skill lost its toolchain version notes"
[[ -x scripts/swift-quiet.sh ]] || fail "apple profile: scripts/swift-quiet.sh missing or not executable"
grep -q '^profile-file:scripts/swift-quiet.sh$' .agentloop || fail "apple profile: swift-quiet.sh not recorded as a profile file"
grep -qx 'IMAGE=agent-swift' profiles/apple.env && grep -qx 'CACHE_VOLUMES=swiftpm' profiles/apple.env \
  && grep -q '^VERIFY_CMD=scripts/swift-quiet.sh ' profiles/apple.env || fail "apple profile: apple.env lacks IMAGE, CACHE_VOLUMES or VERIFY_CMD"
grep -qE '^(PLATFORM|HOST_VERIFY_CMD)=' profiles/apple.env && fail "apple profile: apple.env must not set PLATFORM or HOST_VERIFY_CMD"
grep -qx 'NEED_CMDS=tart' profiles/apple.env || fail "apple profile: apple.env must require tart on the host"
[[ -x scripts/tart-verify.sh ]] || fail "apple profile: scripts/tart-verify.sh missing or not executable"
grep -q '^profile-file:scripts/tart-verify.sh$' .agentloop || fail "apple profile: tart-verify.sh not recorded as a profile file"
_tv_code="$(grep -v '^ *#' scripts/tart-verify.sh)"
! grep -q -- 'tart run .*--dir' <<< "$_tv_code" || fail "apple profile: tart-verify.sh must not mount host folders into the VM (--dir)"
grep -q 'trap' scripts/tart-verify.sh && grep -q 'tart delete' scripts/tart-verify.sh || fail "apple profile: tart-verify.sh must delete its VM from a trap"
_keys="$(sed -n '/^SETTING_KEYS=/,/"$/p' "$ROOT/tests/oracle/run-legacy.sh")"
for _k in $(grep -oE '^[A-Z_]+=' profiles/apple.env | tr -d =); do
  grep -qw -- "$_k" <<< "$_keys" || fail "apple profile: apple.env sets '$_k', which is not a run.sh setting"
done
grep -q '^profile-file:profiles/apple.env$' .agentloop || fail "apple profile: apple.env not recorded as a profile file"
"$ROOT/install.sh" . --uninstall >/dev/null || fail "apple profile: uninstall failed"
[[ ! -e scripts/swift-quiet.sh && ! -e scripts/tart-verify.sh && ! -e profiles/apple.env && ! -e .agents/skills/agentloop-ios/SKILL.md ]] || fail "apple profile: uninstall left managed profile files"
cd "$TMP"

# ── 13a0. An obsolete file of an earlier release (the bash loop) is removed on --update ──
git init -q "$TMP/obsolete" && git -C "$TMP/obsolete" commit --allow-empty -q -m init
"$ROOT/install.sh" "$TMP/obsolete" --no-binary >/dev/null
echo "old loop" > "$TMP/obsolete/run-legacy.sh"
"$ROOT/install.sh" "$TMP/obsolete" --update --no-binary >/dev/null
[[ ! -e "$TMP/obsolete/run-legacy.sh" ]] || fail "--update left the obsolete run-legacy.sh"
# a shim without a binary says how to get one
_nb="$(cd "$TMP/obsolete" && AGENTLOOP_BIN="$TMP/none" ./run.sh --next 2>&1 || true)"
grep -q "the agentloop binary is missing" <<< "$_nb" || fail "the shim must explain a missing binary"

# ── 13a. The Go binary: fetched from the release, verified, installed; a bad hash installs nothing ──
case "$(uname -m)" in x86_64|amd64) _arch=amd64 ;; arm64|aarch64) _arch=arm64 ;; *) _arch="$(uname -m)" ;; esac
_os="$(uname -s | tr '[:upper:]' '[:lower:]')"
_name="agentloop-$_os-$_arch"
mkdir -p "$TMP/assets"
printf '#!/bin/sh\necho "agentloop fake binary"\n' > "$TMP/assets/$_name"; chmod +x "$TMP/assets/$_name"
_sum() { if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{ print $1 }'; else shasum -a 256 "$1" | awk '{ print $1 }'; fi; }
printf '%s  %s\n' "$(_sum "$TMP/assets/$_name")" "$_name" > "$TMP/assets/sha256sums.txt"
git init -q "$TMP/bin-ok" && git -C "$TMP/bin-ok" commit --allow-empty -q -m init
AGENTLOOP_BIN_BASE_URL="file://$TMP/assets" "$ROOT/install.sh" "$TMP/bin-ok" >/dev/null || fail "binary: install with a good release failed"
[[ -x "$TMP/bin-ok/.agentloop-bin/agentloop" ]] || fail "binary: not installed"
_binout="$("$TMP/bin-ok/.agentloop-bin/agentloop")"
grep -q "fake binary" <<< "$_binout" || fail "binary: the installed file is not the downloaded one"
grep -q '^binary=sha256:' "$TMP/bin-ok/.agentloop" || fail "binary: the stamp does not record it"
grep -qxF ".agentloop-bin/" "$TMP/bin-ok/.gitignore" || fail "binary: .gitignore does not list .agentloop-bin/"
_chk="$("$ROOT/install.sh" "$TMP/bin-ok" --check 2>/dev/null || true)"
grep -q '^go binary: sha256:' <<< "$_chk" || fail "binary: --check does not show it"
"$ROOT/install.sh" "$TMP/bin-ok" --uninstall >/dev/null || fail "binary: uninstall failed"
[[ ! -e "$TMP/bin-ok/.agentloop-bin" ]] || fail "binary: uninstall left the binary"
# a wrong hash aborts and writes nothing into the project
printf 'deadbeef  %s\n' "$_name" > "$TMP/assets/sha256sums.txt"
git init -q "$TMP/bin-bad" && git -C "$TMP/bin-bad" commit --allow-empty -q -m init
if AGENTLOOP_BIN_BASE_URL="file://$TMP/assets" "$ROOT/install.sh" "$TMP/bin-bad" >"$TMP/bin-bad.out" 2>&1; then fail "binary: a wrong hash must abort"; fi
grep -q "does not match its sha256" "$TMP/bin-bad.out" || fail "binary: the mismatch is not explained"
[[ ! -e "$TMP/bin-bad/.agentloop" && ! -e "$TMP/bin-bad/run.sh" && ! -e "$TMP/bin-bad/.agentloop-bin" ]] || fail "binary: a failed download left files in the project"
# no release asset: the install goes on (run.sh will not start until a binary is installed)
git init -q "$TMP/bin-none" && git -C "$TMP/bin-none" commit --allow-empty -q -m init
"$ROOT/install.sh" "$TMP/bin-none" >"$TMP/bin-none.out" || fail "binary: a missing asset must not fail the install"
grep -q "Go binary: none for" "$TMP/bin-none.out" || fail "binary: a missing asset is not mentioned"
[[ -x "$TMP/bin-none/run.sh" && ! -e "$TMP/bin-none/.agentloop-bin" ]] || fail "binary: missing asset: wrong result"
# an old bash run.sh is never replaced by the shim when no binary can be had
git init -q "$TMP/bin-old" && git -C "$TMP/bin-old" commit --allow-empty -q -m init
"$ROOT/install.sh" "$TMP/bin-old" --no-binary >/dev/null   # an earlier install: stamped
printf '#!/usr/bin/env bash\n# agentloop run.sh (old bash loop)\necho old bash loop\n' > "$TMP/bin-old/run.sh"; chmod +x "$TMP/bin-old/run.sh"
if "$ROOT/install.sh" "$TMP/bin-old" --update >"$TMP/bin-old.out" 2>&1; then fail "binary: an old run.sh was replaced although no binary was available"; fi
grep -q "old bash loop" "$TMP/bin-old/run.sh" || fail "binary: the old run.sh was touched"
grep -q "Nothing was changed" "$TMP/bin-old.out" || fail "binary: the refusal is not explained"
# --no-binary and --binary PATH
git init -q "$TMP/bin-skip" && git -C "$TMP/bin-skip" commit --allow-empty -q -m init
AGENTLOOP_BIN_BASE_URL="file://$TMP/assets" "$ROOT/install.sh" "$TMP/bin-skip" --no-binary >/dev/null
[[ ! -e "$TMP/bin-skip/.agentloop-bin" ]] || fail "binary: --no-binary installed one"
"$ROOT/install.sh" "$TMP/bin-skip" --update --binary "$TMP/assets/$_name" >/dev/null
[[ -x "$TMP/bin-skip/.agentloop-bin/agentloop" ]] || fail "binary: --binary PATH did not install"

# ── 13a'. The release workflow for the Go binaries is complete ──
_y="$ROOT/.github/workflows/release-binaries.yml"
[[ -f "$_y" ]] || fail "release workflow missing: .github/workflows/release-binaries.yml"
for _k in "release:" "published" "CGO_ENABLED" "sha256sums.txt" "attest-build-provenance" "darwin" "linux" "arm64" "amd64" "-trimpath" "main.version" "gh release upload"; do
  grep -qF -- "$_k" "$_y" || fail "release workflow lacks '$_k'"
done
# the assets install.sh downloads, least-privilege permissions, and no floating action tags
grep -qF 'agentloop-${GOOS}-${GOARCH}' "$_y" || fail "release workflow: the asset name is not agentloop-<os>-<arch>"
grep -qE 'uses: [^@]+@v[0-9]' "$_y" && fail "release workflow: an action is pinned by a mutable tag, not a SHA"
python3 - "$_y" <<'PY' || fail "release workflow: the build job must not get write permissions"
import re, sys
t = open(sys.argv[1]).read()
top = t.split("jobs:")[0]
assert "contents: read" in top and "write" not in top, "top-level permissions must be read-only"
PY
if python3 -c "import yaml" 2>/dev/null; then
  python3 -c "import yaml,sys; d=yaml.safe_load(open(sys.argv[1])); assert 'build' in d['jobs'] and 'publish' in d['jobs']" "$_y" || fail "release workflow is not valid YAML with build and publish jobs"
fi

# ── 13a''. This repository's own copies of the managed files must not drift from the template ──
for _f in run.sh setup-github.sh Dockerfile.agent; do
  cmp -s "$ROOT/$_f" "$ROOT/template/$_f" || fail "$_f at the repository root differs from template/$_f (copy it over)"
done

# ── 13b. The inventory of run.sh is current (checklist of the Go move, docs/GO-MIGRATION.md) ──
"$ROOT/scripts/inventory.sh" --check || fail "docs/INVENTORY.md is out of date (run scripts/inventory.sh and commit it)"

"$ROOT/scripts/gen-prompts.sh" --check || fail "internal/prompts/tmpl is out of date (run scripts/gen-prompts.sh and commit it)"
"$ROOT/scripts/parity.sh" --check || fail "docs/PARITY.md is out of step (run scripts/parity.sh --sync and fix the new rows)"

# ── 13c. The Go port builds and its tests pass (through Docker; skipped where Docker is not up) ──
if docker info >/dev/null 2>&1; then
  "$ROOT/scripts/go.sh" test >/dev/null 2>&1 || fail "go: scripts/go.sh test failed (rerun it to see why)"
  python3 -c "
import re,sys
t=open('$ROOT/.github/workflows/go-ci.yml').read()
assert 'go test ./...' in t and 'runs-on' in t" || fail "go-ci workflow is incomplete"
else
  echo "note: Docker is not running, skipping the Go checks" >&2
fi

# ── 13d. The parity comparer: equal recordings pass, a difference fails unless allow.txt explains it ──
PT="$TMP/parity-cmp"; mkdir -p "$PT/a/0001" "$PT/b/0001" "$PT/bin"
cp "$ROOT/tests/parity/compare.sh" "$PT/bin/compare.sh"
printf 'x\n' > "$PT/a/0001/out"; cp "$PT/a/0001/out" "$PT/b/0001/out"; echo "--stats" > "$PT/a/0001/args"; cp "$PT/a/0001/args" "$PT/b/0001/args"
bash "$PT/bin/compare.sh" "$PT/a" "$PT/b" >/dev/null || fail "parity compare: equal recordings must pass"
printf 'y\n' > "$PT/b/0001/out"
_pc="$(bash "$PT/bin/compare.sh" "$PT/a" "$PT/b" 2>&1)" && fail "parity compare: a difference must fail"
grep -q 'DIFFERENT: invocation 0001, out' <<< "$_pc" || fail "parity compare: the difference was not reported"
printf '0001/out  known and accepted\n' > "$PT/bin/allow.txt"
bash "$PT/bin/compare.sh" "$PT/a" "$PT/b" >/dev/null || fail "parity compare: an allowed difference must pass"
rm -rf "$PT/b/0001"; printf '' > "$PT/bin/allow.txt"
bash "$PT/bin/compare.sh" "$PT/a" "$PT/b" >/dev/null 2>&1 && fail "parity compare: a missing invocation must fail"

# ── 14. The loop itself, end to end ──────────────────────────────────────────
# Stubbed docker/gh/keychain/engine, real git against a bare "GitHub" repo.
# Chained from here so CI runs it without a workflow change.
bash "$ROOT/tests/loop-test.sh" >/dev/null || fail "loop-test failed (details above; rerun: bash tests/loop-test.sh)"

echo "install-test OK"

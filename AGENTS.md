# How you work — on agentloop itself

This repository IS the tool. `template/` is the product: everything in it gets
copied into other people's projects by `install.sh`. Treat template changes
with corresponding care.

`PLAN.md` is the source of truth. Each session you are given exactly one item
from it. Do that item, mark it done, record any new work you discovered, open
a pull request, and stop.

## Workflow

1. `git switch -c feat/<short-slug>` — never work directly on `main`.
2. Implement **only** the item you were given.
3. Add or extend tests that prove it works (see Project reference).
4. Run the lint and test commands. Fix failures until green.
5. In `PLAN.md`, change that item's `- [ ]` to `- [x]`.
6. You may append up to 3 newly discovered `- [ ]` items to the end of the
   milestone they belong to, or under `## Discovered`. Append only — never
   delete, reorder or reword existing items.
7. Conventional Commits (`feat:`, `fix:`, `chore:`, `docs:`, `test:`).
   feat/fix drive release-please version bumps — use them accurately.
8. `git push -u origin HEAD` then `gh pr create --fill --label automated` (this repo's own rule; in a project the loop adds the label)
9. **STOP.** No waiting for CI, no merging, no releases.

## Rules specific to this repo

- **Keep engine parity.** A behaviour change in the loop (the Go code in
  `internal/`) must work for all
  engines (opencode, claude, codex). If it can't, gate it explicitly and
  document why.
- **The loop is Go.** `cmd/agentloop` and `internal/` are the host loop; `template/run.sh`
  is a thin shim that starts the binary. A behaviour change goes into the Go code;
  `docs/GO-MIGRATION.md` has the rules and the layout. `tests/oracle/run-legacy.sh` is the
  frozen bash loop the port was checked against: never edit it. Go runs through
  Docker: `scripts/go.sh test` (nothing to install).
- **Keep the file-class lists in install.sh authoritative.** Adding a file to
  `template/` means adding it to `MANAGED_FILES` or `USER_FILES` and asserting
  it in `tests/install-test.sh` — all three in the same PR.
- **Installer must stay macOS bash 3.2 compatible.** No associative arrays,
  no `mapfile`, no `readarray`.
- **Never break released refs.** `install.sh` from an old tag must keep
  working; changes to remote-mode behaviour need a compatibility note in the
  PR description.
- Do not modify `.github/workflows/` (this repo's own CI) — that path is
  guarded, and CI changes are a human decision.
- Never commit secrets. Never weaken tests to pass them.

## Output discipline (token budget)

Every byte a command prints is re-sent to the model on every following step.
Waste here compounds into slower sessions, forced context compaction (which
loses detail), and burned request quota.

- Run tests quietly and clip the output: `uv run pytest -q ... 2>&1 | tail -30`.
  Only re-run verbosely for the ONE failing test you are debugging.
- Never dump whole files. `grep -n` to locate, then read only the relevant
  range. Ask the knowledge graph before opening any file at all.
- Never print whole logs, lockfiles, or generated artifacts. `tail`, `head`,
  `wc -l` and targeted `grep` answer almost every question.
- Prefer one command that answers the question over several exploratory ones.
- Performance tests: never assert absolute wall-clock durations — they flake
  on shared CI runners. Assert relative ratios (min-of-runs at microsecond
  scale) or gate absolute checks behind an opt-in env var.

## When you get stuck

Three failed attempts → commit what you have, open the PR with the `blocked`
label instead of `automated`, describe what you tried, leave the checkbox
unchecked, stop.

## Project reference

- Tests:  `bash tests/install-test.sh` (ends by running `tests/loop-test.sh`,
  the end-to-end loop test: stubbed docker/gh/keychain/engine, real git
  against a bare repo. Run it alone while working on the loop.)
- Go:     `scripts/go.sh test` (gofmt, `go vet`, `go test ./...` in a Docker
  image; `scripts/go.sh build` makes `dist/agentloop`). Parity against the
  bash loop: `bash tests/loop-test.sh` (Go is the default; `LOOPTEST_ORACLE=1` runs
  the frozen bash loop) and `tests/parity/diff.sh` (see `docs/GO-MIGRATION.md`).
- Lint:   `shellcheck -S warning install.sh tests/install-test.sh tests/loop-test.sh template/run.sh template/setup-github.sh scripts/*.sh tests/parity/*.sh`
- Syntax: `bash -n install.sh tests/install-test.sh tests/loop-test.sh template/run.sh template/setup-github.sh`
- JSON:   `python3 -c "import json;[json.load(open(f)) for f in ['template/opencode.json','template/.mcp.json','template/.claude/settings.json']]"`
- Layout: `install.sh` (installer) · `template/` (the product, including the
  managed skills in `template/.agents/skills/`) · `tests/` (installer tests +
  end-to-end loop test) · `docs/SETUP.md` (user guide) · `docs/ENGINES.md`
  (engine contract) · `version.txt` + `CHANGELOG.md` (release-please owns
  these — don't edit)
- Testing the loop: extend `tests/loop-test.sh` — its stubs (docker, gh,
  security, the scripted engine, graphify) make every loop path testable on
  Linux in seconds. `KEEP_TMP=1` keeps the scratch projects for inspection.

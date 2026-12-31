# Moving the host loop from bash to Go

Decision record for Milestone 16. `PLAN.md` holds the work items; this file holds
the reasons and the rules every item follows.

## Why

`template/run.sh` is about 4900 lines of bash. The costs are measured, not
guessed: a quote or parenthesis inside `${x:?msg}` on macOS bash 3.2 is reported
hundreds of lines from the cause; tests pull functions out of the file with
`sed`; state lives in string variables and `awk` one-liners; process control
(watchdog, signals, timeouts) is fragile. Speed is not a reason: a work item
takes minutes inside Docker and the host side takes milliseconds in either language.

## What moves and what stays

| Moves to Go (the host loop) | Stays as shell (runs in containers or on the user's machine) |
|---|---|
| everything in `template/run.sh` | `template/setup-github.sh`, the git guard installed in containers |
| prompts (embedded with `go:embed`, a project file overrides them) | `scripts/*-quiet.sh`, `tart-verify.sh`, profile Dockerfiles |
| `plan_pick`, history, report, coverage, doctor, locks | `install.sh` (it must run before any binary exists; it learns to fetch one) |

## Rules

1. **Behaviour parity first.** The port copies behaviour, including odd edges, then
   cleans up. No new features in the Go code until cutover. A behaviour fix made in
   `run.sh` while the port is in progress must be made in Go in the same pull
   request or recorded as an open row in `docs/PARITY.md`.
2. **The existing tests are the specification.** `tests/loop-test.sh` and
   `tests/install-test.sh` are black-box: stub `docker`, `gh`, `security` and the
   engine on `PATH`, run `./run.sh`, check output, git state and call logs. They
   must pass unchanged against the Go binary. Go unit tests are added on top, they
   never replace a scenario.
3. **Strangler, not big bang.** `./run.sh` stays the entry point. A small shim
   asks the binary which modes it implements (`agentloop --capabilities`) and
   hands those over when `AGENTLOOP_IMPL=go`; everything else still runs the bash
   code. Each pull request moves one slice and the full suite stays green.
4. **Nothing is lost silently.** `docs/INVENTORY.md` is generated from `run.sh`
   (flags, settings, outcomes, messages, functions) and `docs/PARITY.md` maps every
   ticked plan item and every inventory line to a Go test, or to a stated reason it
   does not move. Install-test fails when a line has no row.
5. **Released refs keep working.** The last bash release stays installable
   from its tag. `install.sh` from an old tag keeps working; the new `install.sh`
   falls back to the bash `run.sh` when no binary exists for the platform.
6. **One binary per platform, verified.** darwin arm64 and amd64, linux arm64 and
   amd64 (WSL2 included), static, built from the tag, with a sha256 file and a
   GitHub build attestation. `install.sh` checks the hash before it runs anything.
   Windows native stays unsupported (WSL2 or the cloud-run proposal).
7. **Go only on the host.** Standard library first. At most: a YAML or TOML
   parser if a feature needs it. No framework, no cobra: flags are plain and
   the help text is a golden file.
8. **No Go toolchain on the user's machine.** Builds and tests run through
   `scripts/go.sh`, which uses a pinned `golang` image in Docker; the release
   workflow (a human-owned proposal) builds the binaries.

## Layout

```
go.mod                      module github.com/yildirimarda/agentloop
cmd/agentloop/main.go       flag parsing and mode dispatch only
internal/config             settings, .agentloop.local, profiles, validation
internal/cli                the command line of run.sh and its --help text
internal/plan               PLAN.md parser, details, depends, pick
internal/history            logs/history.tsv, stats, report
internal/execx              os/exec wrapper, env, timeouts, the fake used by tests
internal/dockerx            docker wrappers, image stamp, run containers
internal/gitx               branches, stash, push, git guard install
internal/ghx                gh calls (in the container), PR state, labels, CI verdict
internal/engine             opencode, claude, codex: command lines and stream parsers
internal/session            one agent session: watchdog, rate limits, retries, token cap
internal/flow               one-off flow, verify gates, review, holds, wait for merge
internal/loop               plan loop, resume, watch, replan, issue bot
internal/doctor             host preconditions (optional, after the cutover)
internal/prompts/*.md       embedded prompt fragments
tests/parity/               differential harness (bash against Go)
```

## Test approach

- **Layer 1, black box:** `tests/loop-test.sh` against `AGENTLOOP_IMPL=go`. The
  scenario list is split so a slice can be run alone and the result per scenario
  is printed (a progress table: how many of the scenarios Go passes).
- **Layer 2, differential:** `tests/parity/diff.sh` runs a scenario under both
  implementations in scratch projects and compares exit code, normalised output,
  `logs/history.tsv`, the `gh`, `docker` and engine call logs and the git graph.
  A difference is either fixed or written into PARITY.md with a reason.
- **Layer 3, unit:** table tests per package, fixtures recorded from the real
  engine streams already in `tests/`.
- **Layer 4, real:** the trial project runs the same plan with both
  implementations; `scripts/bench.sh` compares minutes, tokens and outcomes.
  Cutover needs this to match.

## State (2026-12-31)

Cutover is done: `template/run.sh` is the shim, `template/run-legacy.sh` the bash loop, Go the default when the
binary is installed. Moved: settings, the command line, the plan, history, `--stats`, `--report`, `--skills`,
`--coverage`, the Docker/GitHub/git layers, the engines, sessions and watchdogs, rate limits and retries, the prompts,
the PR flow and gates, the one-off flows, the plan loop, `--init`, `--replan`, `--lint-plan`, `--watch-issues`,
`--github-setup`. Not moved yet: `--doctor`, `--build`, `--selftest` (they run in `run-legacy.sh`).

## Cutover and retirement

Cutover makes Go the default and keeps `run-legacy.sh` for one release as
`AGENTLOOP_IMPL=bash`. Retirement deletes it once a release has gone by without a
parity report. Rolling back is `AGENTLOOP_IMPL=bash` or installing the previous tag.

## Trying the port

```bash
scripts/go.sh build                         # dist/agentloop for this machine, through Docker
AGENTLOOP_IMPL=go AGENTLOOP_BIN=dist/agentloop ./run.sh --stats
LOOPTEST_IMPL=go bash tests/loop-test.sh    # the whole suite; the last line says how much Go served
```

`AGENTLOOP_IMPL=go` makes `run.sh` ask the binary (`--capabilities`) and hand over the
first argument when it is listed. Without the variable nothing changes. The binary's default
location is `.agentloop-bin/agentloop` in the project (`.agentloop` itself is the stamp file);
`AGENTLOOP_BIN` overrides it and `AGENTLOOP_IMPL_LOG` appends `go MODE` or `bash MODE` per run.

## Audit record (2026-12-31)

- `tests/loop-test.sh` passes with `LOOPTEST_IMPL=go` (every mode the binary lists is served by it).
- `tests/parity/diff.sh`: 0 unexplained differences over 2802 recorded files; allow-list entries: two timing
  races of the stubs (`tests/parity/allow.txt`). The differences found on the way were all behaviour or formatting of the
  port: trailing newlines of prompts (`$(...)` drops them), `uniq -c` padding (4 on macOS, 7 elsewhere), the order of a
  rate-limit hold and the line it follows, the `Tests`/`tests` directory dedupe of `--coverage` (fixed in bash too), the
  duplicated space in the "unknown setting" message and the trailing space in "available: demo " (both fixed in bash).
- `docs/PARITY.md`: no open row. Rows marked `not-moving` are tooling (installer, profiles, the git guard and
  other container scripts, tests), documentation, bash-only items, and `--doctor`, `--build` and `--selftest`, which stay in
  `run-legacy.sh` until the optional doctor item moves them.
- Real run: three items by each loop on the trial project, 6 of 6 merged, see `docs/SETUP.md` (Recorded results).

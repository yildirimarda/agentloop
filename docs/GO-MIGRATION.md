# The host loop in Go

How the loop moved from bash to Go (Milestone 16), why, the rules that applied, and how the code is organised now.
`PLAN.md` has the work items, `docs/PARITY.md` the checklist that proved nothing was lost.

## Why

`run.sh` was about 4900 lines of bash. The costs were measured, not guessed: a quote or parenthesis inside `${x:?msg}` on
macOS bash 3.2 is reported hundreds of lines from the cause; tests pulled functions out of the file with `sed`; state lived
in string variables and `awk` one-liners; process control (watchdog, signals, timeouts) was fragile. Speed was never the
reason: a work item takes minutes inside Docker and the host side takes milliseconds in either language. Go gives one
static binary per platform, types, unit tests and process control in the standard library; Rust would have added
ownership and build time for no gain here, Python an interpreter on every host.

## What is Go and what stays shell

| Go (the host loop) | Shell (runs in containers or before any binary exists) |
|---|---|
| everything that `run.sh` used to do | `install.sh` (it fetches the binary), `template/setup-github.sh`, the git guard written into containers, the profile scripts (`template/profiles/*/scripts/`: `gradle-quiet.sh`, `swift-quiet.sh`, `tart-verify.sh`), profile Dockerfiles |
| prompts (embedded; `internal/prompts/tmpl`) | `template/run.sh`: a short shim that starts `.agentloop-bin/agentloop` |

## Rules (they still apply)

1. **The Go code is the loop.** A behaviour change is made in Go, with a test.
2. **The tests are black-box where it matters.** `tests/loop-test.sh` stubs `docker`, `gh`, `security` and the engine on `PATH`, runs `./run.sh`
   and checks output, git state and call logs; it must pass for every change. Go unit tests sit on top.
3. **Released refs keep working.** `install.sh` from an old tag keeps installing that tag's `run.sh`; the new `install.sh` fetches a binary
   when the release has one and removes `run-legacy.sh` of the previous release (`OBSOLETE_FILES`).
4. **One binary per platform, verified** (built when the release is published; `release.yml` starts the build itself when release-please's token would not; to redo one: `gh workflow run release-binaries.yml -f tag=vX.Y.Z`; a release before the first one with binaries ships the bash loop). darwin and linux, arm64 and amd64, static, built from the tag by
   `.github/workflows/release-binaries.yml`, with `sha256sums.txt` and a build attestation. `install.sh` checks the hash before it writes anything.
   Windows native stays unsupported (WSL2 or the cloud-run proposal).
5. **Standard library first.** No framework: flags are plain and the help text is a file (`internal/cli/usage.txt`).
6. **No Go on your machine.** `scripts/go.sh test|build|fmt` runs it in a pinned image through Docker (with `jq`, which some tests compare against).

## Layout

```
cmd/agentloop/main.go       entry point; modes.go and hostmodes.go mode dispatch; run.go wires a run
internal/config             settings, .agentloop.local, profiles, validation
internal/cli                the command line and its --help text
internal/plan               PLAN.md parser, details, depends, pick, lint
internal/history            logs/history.tsv, --stats, --report
internal/skills, coverage   --skills, --coverage
internal/execx              os/exec behind an interface, plus the fake the tests use
internal/dockerx            docker run arguments, container helpers, cache volumes
internal/gitx               branches, stash, the push guard writer, the git config guard, the run lock
internal/safefs             writes into agent-writable directories (logs/) that refuse to follow a symlink
internal/ghx                gh calls in the container: PR reads and writes, waiting for a merge, CI logs
internal/secrets            keychain and environment
internal/strs               rune-safe string helpers
internal/oracle             skips or fails the tests that compare with the frozen bash loop (REQUIRE_ORACLE=1)
internal/engine             opencode, claude, codex: command lines, stream readers, transient errors
internal/session            one agent session: watchdogs, rate limits, retries, fallback models
internal/prompts            the prompts (templates generated once from the bash loop)
internal/flow               PR titles and labels, holds, verify gates, review, branch sync, CI autofix
internal/loop               the plan loop, one-off flows, init, replan, lint, watch-issues, accounting
internal/doctor             --doctor, --build, --selftest
tests/oracle/               the frozen bash loop the port was checked against (never edited, never installed)
tests/parity/               the differential harness: bash oracle against Go over the whole loop test
```

## Test approach

- **Black box:** `tests/loop-test.sh` (the end-to-end scenarios) runs the installed `run.sh` with the Go binary.
- **Differential:** `tests/parity/diff.sh` runs the same suite once with the frozen bash loop (`LOOPTEST_ORACLE=1`) and once with Go, records every
  `run.sh` invocation (arguments, exit code, normalised output, history, call logs, git graph) and compares them; `tests/parity/allow.txt` lists the understood differences.
- **Unit:** table tests per package; the readers and formatters are compared with the bash/awk/jq code of the oracle where that code is the specification.
- **Real:** the trial project ran the same kind of plan with both loops (see `docs/SETUP.md`, Recorded results).

## Upgrading projects that run the bash loop

Nothing in a project needs migrating by hand: `install.sh . --update` (or `curl -fsSL .../install.sh | bash -s -- --update`) replaces `run.sh` by the
shim, fetches and verifies the binary, removes the obsolete `run-legacy.sh`, and leaves everything of yours alone. `PLAN.md`, `AGENTS.md`,
`.agentloop.local` (same keys), `logs/history.tsv` (same columns), `opencode.json` and your branches and PRs are read exactly as before.
A run killed by the old loop can be continued by the new one (`./run.sh --resume`). To go back, install the previous tag:
`install.sh . --update --ref vX.Y.Z`.

## Audit record (2026-12-31)

- `tests/loop-test.sh` passes with the Go binary serving every mode, `--doctor`, `--build` and `--selftest` included.
- `tests/parity/diff.sh`: 0 unexplained differences over 2802 recorded files; allow-list entries: two timing
  races of the stubs (`tests/parity/allow.txt`). The differences found on the way were all behaviour or formatting of the
  port: trailing newlines of prompts (`$(...)` drops them), `uniq -c` padding (4 on macOS, 7 elsewhere), the order of a
  rate-limit hold and the line it follows, the `Tests`/`tests` directory dedupe of `--coverage` (fixed in bash too), the
  duplicated space in the "unknown setting" message and the trailing space in "available: demo " (both fixed in bash).
- `docs/PARITY.md`: no open row. Rows marked `not-moving` are tooling (installer, profiles, the git guard and
  other container scripts, tests), documentation, bash-only items and nothing else; `--doctor`, `--build` and `--selftest` moved last, and the bash loop was retired before the first release with the binary.
- Real run: three items by each loop on the trial project, 6 of 6 merged, see `docs/SETUP.md` (Recorded results).

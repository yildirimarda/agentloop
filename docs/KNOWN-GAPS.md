# Known gaps of the Go loop

What is done and what is not, after the host loop moved from bash to Go (docs/GO-MIGRATION.md) and the
review rounds that followed. Nothing in the "not done" tables blocks a release by itself; they are the list to
work through before calling the move finished.

Legend: **Check** = written and tested as far as possible here, but only a real run (GitHub, Linux, a real
engine) proves it. **Owner** = a setting or a secret the repository owner has to change. **By design** = left
as it is on purpose, with the reason.

## Not done

### Needs a real run (Check)

| What | Why it is not proven | How to close it |
|---|---|---|
| Release chain: release-please, `release.yml` starting `release-binaries.yml`, four binaries, `sha256sums.txt`, `install.sh` fetching them | Checked by reading, `actionlint` and a fake release directory, not on GitHub | Look at the first release; a missed build is redone with `gh workflow run release-binaries.yml -f tag=vX.Y.Z` |
| macOS code signing of the darwin/arm64 binary | Whether the ad-hoc signature survives `-ldflags -s -w` is unknown | `codesign -dv` on a downloaded binary |
| Linux end to end | The loop test runs on Ubuntu with stubs; a long session with real Docker on a Linux host never ran (container user is uid 1000, see docs/SETUP.md) | One real run on a Linux host |
| Claude and codex engines | Real runs used opencode only; the other two went through the stubbed loop test | One real item with each |
| Android and Apple profiles (Tart, Xcode, emulator) | Not run by the Go loop for real; `--doctor` and `--selftest` were compared with the bash original through stubs only | One real item per profile |
| Parity harness (`tests/parity/diff.sh`) | Last ran before the bash loop was retired; later differences are deliberate (CRLF plans, trusted git config, config restore, disarmed PRs, trusted-path holds, paginated PR reads) and were not compared | Re-run it and read the differences |
| The first binary release | Until it exists the newest tag is the bash loop, so the "Go binary" text in README and SETUP is not fully true yet (the quick start says so) | Publish the release |
| The new agent image in a real engine session | The image builds and `claude mcp list` shows graphify; a full item on the new image (Graphify MCP, pinned CLIs) was not run | `./run.sh --build`, then one item |
| The installer against old tags | No end-to-end test installs an old bash-loop tag with `--ref` over a newer install | `install.sh . --update --ref <old tag>` on a scratch project |
| Windows | Not supported: the shim is bash and the binaries are darwin and linux only | — |

### Needs the repository owner (Owner)

| What | Detail |
|---|---|
| Switch on Renovate | `.github/workflows/renovate.yml` runs Renovate self-hosted, with no GitHub App, every Monday 03:00 UTC. Still needed: a fine-grained personal access token for this repository only (Contents, Pull requests and Workflows on read and write; Workflows because action SHA updates change `.github/workflows/`) stored as the repository secret `RENOVATE_TOKEN`; then run the workflow once by hand (Actions, renovate, Run workflow) and read the Dependency Dashboard issue and the first pull request (the root and `template/` Dockerfile copies must change together). Pull requests merge themselves once the required check `ci` is green (GitHub auto-merge, every update type, majors included; non-major updates arrive as one weekly pull request; to hold a kind back add a `packageRules` entry with `"automerge": false`). The token expires (at most a year): renew it before then |
| Server-side protection | The agent holds `GH_TOKEN`, so branch protection is the real boundary. `setup-github.sh` sets `enforce_admins=true` by default (rerun `./run.sh --github-setup` on existing repositories). Still to set up: a non-admin bot account for the token, CODEOWNERS for the files the host runs, and a required review. A required review stops an unattended loop, so it is not the default |
| `HUMAN_PATHS` per project | The built-in always-held list covers the files the loop and the host run by name. A project's own `Makefile`, `package.json` or `scripts/*` belong in `HUMAN_PATHS` (`./run.sh --save 'HUMAN_PATHS=Makefile package.json scripts/*'`) |
| `HOST_VERIFY_CMD` | It runs the session's working tree on the host. Set it only where the agent is trusted. It is skipped, and the PR held, when the session changed a file the host itself runs |
| Old Docker volumes | `agent-venv`, `agent-cache` and `agent-claude-home` (the shared ones) are unused since volumes became per project; remove them with `docker volume rm` when convenient |

### Left on purpose (By design)

| What | Why |
|---|---|
| The push guard (`internal/gitx/guard.sh`) is advisory | `/usr/bin/git`, `git -c alias…`, `--attr-source` and `send-pack` go around it, and its secret scan looks for five variables by exact value. Its test is tied byte for byte to the frozen oracle's copy, which is never edited. The real boundary is server-side |
| An agent session can add the `automated` label back to a held PR | The token can label PRs; only server-side rules close it. The host removes the label after every fix and sync session (`Recheck`), not after others |
| If the label read fails, the loop marks the hold but cannot touch labels or auto-merge | Fails closed where it can; with `--continue-on-blocked` the run moves on |
| Git hooks of a project's own hook manager (husky, lefthook) do not run on the host | The host forces `core.hooksPath` to `.git/hooks` so a planted hook cannot run there; documented |
| Git older than 2.31 ignores the trusted-config environment | `--doctor` warns, the loop still starts |
| The config restore can undo a git setting changed by hand during a run | Only `branch.*.merge/rebase`, valid `branch.*.remote` and `user.name/email` are kept; documented |
| GitHub's PR file list can lag a push by seconds, so the risk re-check can read a stale list | There is no signal to wait for |
| Terminal escape sequences in agent output, PR titles and plan items are printed as they are | Not sanitised: a cosmetic and social risk, not a code one |
| `logs/.stop-request` and the lock's pid file are writable by the agent | A session can stop the run or hold the lock |
| A whole transcript of one session is kept in memory until the session ends | Bounded by the token caps in practice |
| Prompts have no overall size cap | A prompt above the kernel's argument limit (about 128 KiB) fails to start |
| `git worktree` and submodule projects | `.git` is a file there: the hook protection does not apply and the container cannot use them |
| The installer checks `sha256sums.txt` of the same release, not `gh attestation verify` | Integrity against corruption, not authenticity; the command is in docs/SETUP.md |
| Node via NodeSource is pinned to the major (22) only; the gh apt package, Ubuntu packages and the Java/Android/Apple layers are not version-pinned | The base image is pinned by digest and Renovate moves it; the CLIs, graphify, headroom, uv and Terraform (by checksum) are pinned |
| No `context.Context` in the Go code (cancellation is a flag plus a panic); errors are not wrapped with `%w` | A refactor across every package for no behaviour change today |
| `writeJSON` is not byte-identical to jq `tojson`; the codex prompt is not separated by `--` | The prompts are built by the loop and never start with `-`; the JSON is only read by the loop itself |
| `--resume` takes the first matching stash and the first ticked-open item | A work branch ticks exactly one item and the stash is named after the branch; checked, no change needed |
| The dirty-tree guard and the lockfile restore drop local lockfile edits | They say so (`restored lockfile drift`); a lockfile changed behind the manifest's back is not kept |

### Test coverage still thin

| What | Detail |
|---|---|
| `internal/loop` | No unit tests of its own: the end-to-end loop test covers it |
| `doctor` and `selftest` | Helpers are unit-tested; the checks themselves are not |
| `Fallback` and `Escalation` in `internal/session`; a concurrent lock take-over | No dedicated tests (the `Retrier` and the watchdog flag have them now) |
| `tests/install-test.sh` sections that extract a function from the frozen bash loop | They test the bash copy (guard, `SETTING_KEYS`, `skill_problems`, `rate_gate`), not the Go code, which has its own unit tests |
| Tests that compare with the frozen bash original skip when it is missing | `scripts/go.sh` sets `REQUIRE_ORACLE=1` so they fail there; the pending CI change does the same in `go-ci.yml` |
| The `history` test is skipped where awk counts bytes (gawk on Linux) | Where it runs it compares whitespace-squeezed text |
| Review scope | The review agents read the code; `-race` runs only once the pending CI change is applied |

## Done

Everything below was found in the review rounds and is fixed, tested where a test is possible, and merged (or in
the current pull request).

| Area | What was fixed |
|---|---|
| **Host safety model** | The host loop never runs what the agent can rewrite: read-only mounts for `.git/hooks`, `.agentloop-bin`, `.agentloop.local` and an untracked `run.sh`; a trusted git environment for host git; `.git/config` restored after every container step (allowlisted keys); uncommitted edits to trusted files reverted; no symlink following in `logs/`; session logs 0600 |
| **PR risk policy** | New PRs are disarmed (no label, no auto-merge) until review, gates and policy pass; always-held paths (files the host runs) plus `HUMAN_PATHS`; the size hold exempts only real lockfiles, by name; the PR file list is paginated and a PR over 3000 files is held; every GitHub read fails closed; a fix session that commits nothing ends the retries |
| **Loop edge cases** | Auto-replan result and an unreadable plan are reported; "no item can run" exits 1 when nothing ran; a detached HEAD is refused; one-off, init and replan pull the base first; `--watch-issues` reports `gh` failures; the lock is taken over atomically; branch names from outside are validated before `git switch`; a watchdog flag exists only if the kill happened; a panic cannot leave the session's overrides set |
| **CI waiting** | Failure states (`startup_failure`, `stale`, `action_required`) count as failures; the wait resets its failure memory; comments and PR reads are paginated; the fallback auto-merge watcher also waits for queued workflow runs and reads 100 check runs |
| **Engines and sessions** | Incremental transcript reading, stop-once watchdog, flag-file fallback, `Retry-After` in any case and as an HTTP date, bounded JSON depth, overrides built with `json.Marshal`, retry logic tested |
| **Config and doctor** | Option-like values rejected, number caps, atomic validated `--save`, JSONC-aware model lookup, scoped probe tokens, `check-ignore`, git version warning, profile-name filter, random suffixes from `crypto/rand`, volume slug independent of the locale |
| **Prompts** | A renamed optional block is left alone instead of panicking; every combination of the optional parts renders (tested) |
| **Installer** | Foreign files survive `--update` and `--uninstall`; the old bash loop is refused; atomic binary and JSON writes; the stamp keeps the binary release; `--only` keeps the old version; releases only (no pre-release); commit refs; ssh URLs; download versus missing-asset notes; https-only download; a note for `AGENTLOOP_BIN_BASE_URL`; a note when a clone is not at a release tag |
| **Image and volumes** | Base image pinned by digest, `pipefail`, tool versions pinned (Terraform checked against its checksum), Graphify MCP registered in the image and an empty `.mcp.json` shipped (the installer migrates the old entry), per-project Docker volumes, `enforce_admins=true` by default |
| **Templates and CI files** | Action references pinned by SHA (also in the template workflows), release-please pinned, automerge label re-read, hosted-runner proposal installs from the project's own release instead of `main`, workflow snippets shellcheck-clean, Renovate config for tool versions and digests, oracle-required and `-race` Go CI, macOS bash 3.2 installer job |
| **Docs** | README, SETUP (stop messages, protection layers, hook managers, config restore, git version, size-hold list, binary download, volumes, image pinning, `enforce_admins`, exit codes, host verify), ENGINES, GO-MIGRATION, PARITY, usage text, PLAN template |
| **Tests** | Unit tests for the config guard, safefs, volumes, `AfterRun`, `Tail`, `Disarm`, trusted-path hold, size hold, `SwitchBranch`, slug, retries, the watchdog flag, prompt combinations and the 3000-file cap; a loop-test scenario for a stuck plan; installer tests for foreign files, old-bash refusal, graphify migration, the release workflow and root copies equal to the template; oracle-dependent tests fail when the oracle is missing inside `scripts/go.sh` |

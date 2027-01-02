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
| Release chain: release-please, `release.yml` starting `release-binaries.yml`, four binaries, `sha256sums.txt`, `install.sh` fetching them | Checked by reading, `actionlint` and a fake release directory, not on GitHub | Look at the first release; the binaries are attached a few minutes after the release, so check `gh release view vX.Y.Z --json assets` (four binaries and `sha256sums.txt`) before announcing; a missed build is redone with `gh workflow run release-binaries.yml -f tag=vX.Y.Z` |
| macOS code signing of the darwin/arm64 binary | Whether the ad-hoc signature survives `-ldflags -s -w` is unknown | `codesign -dv` on a downloaded binary |
| Linux end to end | The loop test runs on Ubuntu with stubs; a long session with real Docker on a Linux host never ran (container user is uid 1000, see docs/SETUP.md) | One real run on a Linux host |
| Claude and codex engines | Real runs used opencode only; the other two went through the stubbed loop test | One real item with each |
| Android and Apple profiles (Tart, Xcode, emulator) | Not run by the Go loop for real; `--doctor` and `--selftest` were compared with the bash original through stubs only | One real item per profile |
| Parity harness (`tests/parity/diff.sh`) | Last ran before the bash loop was retired; later differences are deliberate (CRLF plans, trusted git config, config restore, disarmed PRs, trusted-path holds, paginated PR reads) and were not compared | Re-run it and read the differences |
| The first binary release | Until it exists the newest tag is the bash loop, so the "Go binary" text in README and SETUP is not fully true yet (the quick start says so) | Publish the release |
| The new agent image in a real engine session | The image builds and `claude mcp list` shows graphify; a full item on the new image (Graphify MCP, pinned CLIs) was not run | `./run.sh --build`, then one item |
| Renovate bumps of image pins merge on a green `ci` | Until the pending CI change is applied no CI job builds `Dockerfile.agent`, so a bump that makes the image unbuildable or changes a CLI flag is not caught before it is merged | The image build and tool smoke test in the pending script (default image only; the Android and Apple profile images are not built in CI) |
| Docker hardening flags | `--cap-drop ALL`, `--security-opt no-new-privileges` and `--pids-limit` on the agent container | Try them on the default, Android and Apple profiles in a real session, then add |
| Windows | Not supported: the shim is bash and the binaries are darwin and linux only | — |

### Needs the repository owner (Owner)

| What | Detail |
|---|---|
| Server-side protection | The agent holds `GH_TOKEN`, so branch protection is the real boundary. `setup-github.sh` sets `enforce_admins=true` by default (rerun `./run.sh --github-setup` on existing repositories). Still to set up: a non-admin bot account for the token, CODEOWNERS for the files the host runs, and a required review. A required review stops an unattended loop, so it is not the default |
| Apply the pending CI and skill changes | `bash docs/pending-workflow-changes.sh` on a new branch, review `git diff`, commit with the script deleted (a session may not edit `.github/workflows/` or `.agents/skills/agentloop-*`): the Workflows permission named in the `renovate.yml` header, an image build and tool smoke test in `ci.yml` that runs when a `Dockerfile.agent` changes (it covers Renovate bumps of image pins), and the repository's own `agentloop-plan-items` and `agentloop-pull-request` skill copies refreshed from `template/` |
| `HUMAN_PATHS` per project | The built-in always-held list covers the files the loop and the host run by name. A project's own `Makefile`, `package.json` or `scripts/*` belong in `HUMAN_PATHS` (`./run.sh --save 'HUMAN_PATHS=Makefile package.json scripts/*'`) |
| `HOST_VERIFY_CMD` | It runs the session's working tree on the host. Set it only where the agent is trusted. It is skipped, and the PR held, when the session changed a file the host itself runs |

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
| The Swift and Android ARGs (`SWIFT_SHA256`, `ANDROID_CMDLINE_TOOLS`, `ANDROID_PLATFORM`, `ANDROID_BUILD_TOOLS`, `AAPT2_ARM64_SHA256`) have no `# renovate:` annotation | They are manual pins paired with checksums; a bump needs the new checksum, which Renovate cannot supply |
| Some image downloads have no checksum: NodeSource's setup script, the gh apt keyring, uv's install script and the Python it fetches, and in the Android profile the Google command-line tools and the Gradle zip (Terraform, aapt2 and Swift are checksum-pinned) | The vendors sign or publish hashes that the build would have to track; the base image and CLIs are pinned, the rest is trusted over TLS |
| A PR can rewrite `AGENTS.md`, the role files or project skills and still auto-merge | Sessions are told to record skills, so those paths are not held; a prompt injection could persist through them. Add them to `HUMAN_PATHS` in a project that wants them reviewed |
| An item appended to PLAN.md can carry `engine:` / `model:` lines that route a later item to another engine whose key is in the keychain | Routing is a feature; the key is read for that item only. A PR that rewrites an existing PLAN.md line is held, an appended item is not |
| `docker run` has no `--cap-drop`, `--security-opt no-new-privileges` or `--pids-limit`, and always passes `--add-host host.docker.internal` | Hardening flags can break the Android and Apple profiles and need a real run on each; see the Check table |
| `lockfileNames` matches the file name in any directory | A large change hidden in a file called `Cargo.lock` elsewhere is not counted |
| The base-branch refresh before the host gate and the size check is a container `git fetch` | A session that rewrote `.git/config` could still influence it; the config restore only undoes that after the session. Clearing skip-worktree also affects a legitimate sparse checkout |
| Node via NodeSource is pinned to the major (22) only; the gh apt package, Ubuntu packages and the Java/Android/Apple layers are not version-pinned | The base image is pinned by digest and Renovate moves it; the CLIs, graphify, headroom, uv and Terraform (by checksum) are pinned |
| A run killed mid-session (SIGKILL, power loss) can leave a planted `.git/config` that the next start takes as its baseline, and the first host `git status` runs before any guard | The start-up path kills the leftover container but does not vet the config; the guard runs after every session of the new run. Inspect `.git/config` after a hard kill |
| A reused pid keeps a stale run lock alive after a reboot or crash | The lock records the pid only; the refusal message names it, and removing `.git/agentloop.lock` (a directory) is the way out |
| `depends:` matches by substring of the other open items' text | A short value such as `auth` holds every item that mentions it; write the whole item text |
| A PLAN.md with no checkbox items exits 0 after printing how to format it | Kept as it was in the bash loop |
| No `context.Context` in the Go code (cancellation is a flag plus a panic); errors are not wrapped with `%w` | A refactor across every package for no behaviour change today |
| `writeJSON` is not byte-identical to jq `tojson`; the codex prompt is not separated by `--` | The prompts are built by the loop and never start with `-`; the JSON is only read by the loop itself |
| `--resume` takes the first matching stash and the first ticked-open item | A work branch ticks exactly one item and the stash is named after the branch; checked, no change needed |
| The dirty-tree guard and the lockfile restore drop local lockfile edits | They say so (`restored lockfile drift`); a lockfile changed behind the manifest's back is not kept |

### Test coverage still thin

| What | Detail |
|---|---|
| `internal/loop` | No unit tests of its own: the end-to-end loop test covers it |
| `doctor` and `selftest` | Helpers and the plan checks are unit-tested; the Docker, git and GitHub checks and `selftest` are not (they call `exec.LookPath` directly) |
| `tests/install-test.sh` sections that extract a function from the frozen bash loop | They test the bash copy (guard, `SETTING_KEYS`, `skill_problems`, `rate_gate`), not the Go code, which has its own unit tests |
| Tests that compare with the frozen bash original skip when it is missing | `scripts/go.sh` sets `REQUIRE_ORACLE=1` so they fail there; `go-ci.yml` sets it too |
| The `history` test is skipped where awk counts characters, not bytes (gawk in a UTF-8 locale on Linux) | Where it runs it compares whitespace-squeezed text |
| Review scope | The review agents read the code; `-race` runs in `go-ci.yml` |

## Done

Everything below was found in the review rounds and is fixed, tested where a test is possible, and merged.

| Area | What was fixed |
|---|---|
| **Host safety model** | The host loop never runs what the agent can rewrite: read-only mounts for `.git/hooks`, `.agentloop-bin`, `.agentloop.local` and an untracked `run.sh`; a trusted git environment for host git; `.git/config` restored after every container step (allowlisted keys); uncommitted edits to trusted files reverted; no symlink following in `logs/`; session logs 0600, the host gate does not run again on a tree whose fix session changed a trusted file, the guard runs before the rebase between retries, host writes into `logs/` use `safefs`, the guard clears skip-worktree and assume-unchanged flags and replace refs (`GIT_NO_REPLACE_OBJECTS=1` for host git), the base ref is refetched before the host gate and the size check, the size exemption reads only the base branch's `.gitattributes`, host-written logs refuse hard links as well as symlinks |
| **PR risk policy** | New PRs are disarmed (no label, no auto-merge) until review, gates and policy pass; always-held paths (files the host runs) plus `HUMAN_PATHS`; the size hold exempts only real lockfiles, by name; the PR file list is paginated and a PR over 3000 files is held; every GitHub read fails closed; a fix session that commits nothing ends the retries, armed auto-merge is removed as soon as the session's PR is seen (not after the gates), plan PRs are disarmed and labelled `plan` by the host, `HUMAN_PATHS` match case-insensitively, CI-fix and conflict sessions run on a disarmed PR that is re-armed after the policy check, a PR that rewrites PLAN.md lines other than its own tick is held |
| **Loop edge cases** | Auto-replan result and an unreadable plan are reported; "no item can run" exits 1 when nothing ran; a detached HEAD is refused; one-off, init and replan pull the base first; `--watch-issues` reports `gh` failures; the lock is taken over atomically; branch names from outside are validated before `git switch`; a watchdog flag exists only if the kill happened; a panic cannot leave the session's overrides set, a CI fix session's commit is pushed by the host, keys read for a routed engine are dropped after that item, `--no-wait` runs that opened PRs exit 0, claude tokens are counted once per message, a prose `Model:` line does not route, CRLF plans resume with their details, `MAX_COST=0` is unlimited and `LOOP_REPEAT=1` is refused, a skipped host gate does not claim the command failed, `--watch-issues` stops when it cannot switch to the base branch |
| **CI waiting** | Failure states (`startup_failure`, `stale`, `action_required`) count as failures; the wait resets its failure memory; comments and PR reads are paginated; the fallback auto-merge watcher also waits for queued workflow runs and reads 100 check runs |
| **Engines and sessions** | Incremental transcript reading, stop-once watchdog, flag-file fallback, `Retry-After` in any case and as an HTTP date, bounded JSON depth, overrides built with `json.Marshal`, retry logic tested |
| **Config and doctor** | Option-like values rejected, number caps, atomic validated `--save`, JSONC-aware model lookup, scoped probe tokens, `check-ignore`, git version warning, profile-name filter, random suffixes from `crypto/rand`, volume slug independent of the locale |
| **Prompts** | A renamed optional block is left alone instead of panicking; every combination of the optional parts renders (tested) |
| **Installer** | Foreign files survive `--update` and `--uninstall`; the old bash loop is refused; atomic binary and JSON writes; the stamp keeps the binary release; `--only` keeps the old version; releases only (no pre-release); commit refs; ssh URLs; download versus missing-asset notes; https-only download; a note for `AGENTLOOP_BIN_BASE_URL`; a note when a clone is not at a release tag, refuses `--uninstall` on its own source repository, an older tag installs over a newer one without errors (checked by hand with `--ref v0.21.0`) |
| **Image and volumes** | Base image pinned by digest, `pipefail`, tool versions pinned (Terraform checked against its checksum), Graphify MCP registered in the image and an empty `.mcp.json` shipped (the installer migrates the old entry), per-project Docker volumes (the old shared `agent-venv`, `agent-cache` and `agent-claude-home` are removed), `enforce_admins=true` by default |
| **Templates and CI files** | Action references pinned by SHA (also in the template workflows), release-please pinned, automerge label re-read, hosted-runner proposal installs from the project's own release instead of `main`, workflow snippets shellcheck-clean, self-hosted Renovate (weekly, `RENOVATE_TOKEN`, merges itself when `ci` is green; the token expires at most a year after it was made and has to be renewed) for tool versions, base image digest and action SHAs, oracle-required and `-race` Go CI, macOS bash 3.2 installer job, automerge's native path needs required checks on the base branch (else it watches the checks itself), `setup-github.sh` escapes check names, aborts without a terminal and warns when labels cannot be created |
| **Docs** | README, SETUP (stop messages, protection layers, hook managers, config restore, git version, size-hold list, binary download, volumes, image pinning, `enforce_admins`, exit codes, host verify), ENGINES, GO-MIGRATION, PARITY, usage text, PLAN template |
| **Tests** | Unit tests for the config guard, safefs, volumes, `AfterRun`, `Tail`, `Disarm`, trusted-path hold, size hold, `SwitchBranch`, slug, retries, the watchdog flag, prompt combinations and the 3000-file cap; a loop-test scenario for a stuck plan; installer tests for foreign files, old-bash refusal, graphify migration, the release workflow and root copies equal to the template; oracle-dependent tests fail when the oracle is missing inside `scripts/go.sh` |

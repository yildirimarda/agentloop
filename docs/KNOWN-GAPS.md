# Known gaps of the Go loop

What was not verified, not done, or decided against when the host loop moved from bash to Go
(docs/GO-MIGRATION.md). Nothing here blocks a release; this is the list to revisit.

## Not verified in a real run

- **The release chain.** release-please, `release.yml` starting `release-binaries.yml` by
  `workflow_dispatch`, the four binaries and `sha256sums.txt`, and `install.sh` fetching them were checked
  by reading, `actionlint` and a fake release directory, not on GitHub. Check the first release by eye; redo
  a build with `gh workflow run release-binaries.yml -f tag=vX.Y.Z`.
- **macOS code signing.** Whether the Go linker's ad-hoc signature survives `-ldflags -s -w` on darwin/arm64
  (`codesign -dv` on a downloaded binary).
- **Linux end to end.** The loop test runs on Ubuntu with stubs; a long session with real Docker on a Linux
  host was never run. The container user is uid 1000 (see docs/SETUP.md for other uids).
- **Engines.** Real runs used opencode only. Claude and codex went through the stubbed loop test.
- **Profiles.** Android and Apple (Tart, Xcode, emulator) were not exercised by the Go loop for real;
  `--doctor` and `--selftest` were compared with the bash original through stubs only.
- **Parity harness.** `tests/parity/diff.sh` last ran before the bash loop was retired. Later behaviour
  differences are deliberate (CRLF plans, trusted git config, config restore, disarmed PRs, trusted-path
  holds, paginated PR reads) and were not compared.
- **Windows** is not supported (the shim is bash; binaries are darwin/linux only).

## Decided against, with the reason

- Node itself: the NodeSource setup script is pinned to the Node 22 major only; the gh apt package, Ubuntu
  packages and the Java/Android/Apple toolchain layers are not version-pinned (the base image is pinned by
  digest, the agent CLIs, graphify, headroom, uv and Terraform are pinned, Terraform by checksum).
- The agent holds `GH_TOKEN`, so the real boundary is server-side. `setup-github.sh` now sets
  `enforce_admins=true` (the protection binds admins, so an admin-owned token cannot push to `main`); the
  agent's own non-admin bot account, a required review and CODEOWNERS for the paths the host runs are still
  left to the repository owner (a required review would stop the loop, so it is not the default).
- `HOST_VERIFY_CMD` runs the session's working tree on the host. It is skipped (and the PR held) when the
  session changed a file the host itself runs; the build and test code it drives (Xcode project, Package.swift)
  still runs in the Tart VM. Use it only where the agent is trusted.
- `trustedPaths` (always held for a human) covers the files the loop and the host run by name; a project's own
  scripts, `Makefile`, `package.json` belong in `HUMAN_PATHS`.
- The push guard (`internal/gitx/guard.sh`) is advisory (`/usr/bin/git`, `gh api` go around it); its test is
  tied to the frozen oracle's copy.
- GitHub's PR file list can lag a push by seconds, so the risk re-check after a fix session can read a
  stale list; there is no signal to wait for.
- Terminal escape sequences in agent output, PR titles and plan items are printed as they are.
- `logs/.stop-request` and the lock's pid file are writable by the agent (a session can stop the run).
- A whole transcript of one session is kept in memory until the session ends.
- Prompts have no overall size cap (a prompt above the kernel's argument limit, about 128 KiB, fails to start).
- `git worktree` and submodule projects: the hook protection does not apply and the container cannot use them.
- The installer checks `sha256sums.txt` from the same release (integrity, not authenticity); it does not run
  `gh attestation verify`.

## Tests

- Tests that compare with the frozen bash original skip when it is missing; `scripts/go.sh` sets
  `REQUIRE_ORACLE=1` inside its container so they fail there instead. Several `tests/install-test.sh`
  sections still check the bash copy of a function, not the Go one; the Go side has its own unit tests.
- `internal/loop` has no unit tests of its own (the end-to-end loop test covers it); `doctor` and `selftest`
  are thinly unit-tested.
- The CI has no macOS bash 3.2 job for the installer (the installer itself stays 3.2-compatible).

## Also open (from the review lists; not fixed, recorded so they are not forgotten)

These came out of the review rounds and were neither fixed nor decided against above. Items marked
"re-checked" were looked at again against `main`; the others are as the reviewers reported them.

- **Stop message advice.** "`git switch <branch> && ./run.sh`" runs the agent branch's `run.sh`; look at
  `git diff <base> -- run.sh` first. Not yet in docs/SETUP.md. (re-checked: still missing)
- **Husky/lefthook.** Host git calls force `core.hooksPath` to `.git/hooks` (`TrustedGitEnv`), so a project's
  own hook manager does not run on the host. Not in the docs. (re-checked)
- **Git < 2.31.** `--doctor` warns; the loop still starts without the planted-config protection. (re-checked)
- **`RestoreConfig`** can revert a git config change made by hand while a run is going (only
  `branch.*.merge/rebase`, valid `branch.*.remote` and `user.name/email` are kept).
- **Label-based hold.** A later session can add the `automated` label back; `Recheck` runs only after fix
  and sync sessions. If `LabelsOK` fails, the loop marks the hold but cannot touch labels or auto-merge.
  With `--continue-on-blocked` it moves on. Same root as the server-side protection above.
- **`automerge.yml` fallback watcher** (repos without native auto-merge): a fixed `sleep 30` before it
  reads the checks; a slow required check that is not registered yet can be missed; `check-runs` is not
  paginated past 30. (re-checked: `sleep 30` is still there)
- **Installer transport.** No `--proto =https` on `curl`; `AGENTLOOP_BIN_BASE_URL` and `--repo` redirect the
  download without a warning; `AGENTLOOP_BIN_BASE_URL` is not documented. (re-checked)
- **`ci-proposals/agentloop-run.yml`** (hosted-runner proposal) fetches `install.sh` from `main` with
  `curl | bash`, unpinned, in a job that has secrets.
- **Guard bypasses** beyond "advisory": `git --attr-source HEAD push --force` (option value read as the
  subcommand), `git send-pack`/`http-push`, `git -c alias…`; the secret scan looks for 5 variables and only
  their exact value; a failed dry run passes silently.
- **`--resume`** takes the first stash by suffix match and the first ticked-open item.
- **Panic paths.** A panic from the limiter callback in `Runner.Once` skips `close(done)` and the name reset
  (a paused container is left to `KillRunContainers`); `Watchdog.Step` can turn an exit 0 into 124 in a very
  narrow window.
- **Silent discards.** `RestoreLockfileDrift` and the dirty-tree guard drop local lockfile edits without
  asking. (re-checked: still there)
- **`AwaitMergeAndAutofix`** does not check that a CI-fix session pushed; it relies on the prompt.
- **Size limit exemption.** Any file ending in `.lock`, in any directory, is exempt from `MAX_PR_LINES`.
- **Architecture.** No `context.Context` (cancellation is a global flag plus panic); `die()` writes to
  `os.Stderr` directly; errors are not wrapped with `%w`. (re-checked: no `context.Context` in `internal/`)
- **Engine/prompt.** The codex prompt is not separated by `--`; `writeJSON` is not byte-identical to jq
  `tojson`; renaming a prompt template block is a panic risk and no test renders every combination.
- **`dockerx.Slug`** may differ from the bash original for non-ASCII bytes (macOS `tr` was not checked), so
  a project with such a path could get different volume names.
- **Tests.** No unit tests for `Retrier`, `Watchdog`, `Fallback`, `Escalation`; no concurrent take-over test
  for the lock; `history` test is skipped where awk counts bytes; the workflow test only greps for keywords.
- **Installer.** A local clone ahead of the last release installs the old release binary with the new
  template (shim/binary drift); `--check` cannot tell an old binary apart; no end-to-end test with an old
  bash tag (`--ref`).
- **Review scope.** The review agents read; they did not run `-race`, and Docker was not available in their
  sandboxes. Only `scripts/go.sh test` was run (no `-race`).
- **Assistant memory.** The note `go-migration.md` in the Claude memory directory still says doctor, build
  and selftest are in bash.

## Decisions taken (why, and what it costs)

- **3000+ file PRs are held.** The pulls API stops at 3000 files; a trusted path could hide beyond that.
  Fail closed: the PR waits for a human. Cost: a huge generated PR (lockfile, vendoring) needs a manual merge.
- **`HOST_VERIFY_CMD` is skipped (PR held) when the session changed a file the host runs.** The command runs
  the working tree on the host, so an agent that edits `Makefile`/`scripts/*` could run code there. Cost: those
  PRs wait for a human instead of self-verifying; only PRs touching trusted paths are affected.
- **The trusted-path list was not expanded.** `HUMAN_PATHS` is project-specific; a fixed list would hold every
  project's ordinary `Makefile`/`package.json` edits. Add them per project:
  `./run.sh --save 'HUMAN_PATHS=Makefile package.json pyproject.toml scripts/*'`.
- **"No item can run" exits 1, only when nothing ran in the run.** A run that completed work before running out
  keeps exit 0, so existing wrappers do not break. Cost: a script that treated "plan stuck" as success sees 1.
- **Docker volumes are per project** (`agent-venv-<slug>`, `agent-cache-<slug>`, `agent-claude-home-<slug>`).
  A hijacked session in one project can no longer plant a hook or `.venv` in another's container. Cost: the
  first run of each project rebuilds its cache; old shared volumes are unused and can be removed.
- **Graphify MCP is registered in the image's user-scope Claude config; the shipped `.mcp.json` is empty.**
  The old entry pointed at `/opt/graphify/bin/python`, which exists only in the container (it failed on the
  host). The installer migrates the old entry. Cost: the host's Claude Code no longer sees graphify (it never
  worked there); a project that wants its own MCP servers still puts them in `.mcp.json`.
- **`enforce_admins=true` by default, `ENFORCE_ADMINS=false` opts out; no required review.** With it off an
  admin-owned token can push past branch protection. A required review would stop the unattended loop, so it
  stays off. Cost: the repo owner cannot bypass protection either; re-run `./run.sh --github-setup` on
  existing repos.
- **Dockerfile versions are pinned** (base by digest, CLIs, uv, graphify, headroom, Terraform with checksum).
  Rebuilds are reproducible and a compromised "latest" cannot arrive silently. Cost: versions stop moving by
  themselves; bump the `ARG`s on purpose (Renovate/Dependabot would be a later step).

## Index of the 73-item list (where each one went)

From the "not done" list of the Go migration review (2027-01-02). F = fixed and merged, O = open (above),
D = decided, or left to the repository owner (above), U = needs a real GitHub/Linux/macOS run (above), ? = done in the docs
rounds but not re-checked afterwards.

| Items | Status |
|---|---|
| 1 | owner: merge the release PR |
| 2 | F `enforce_admins` default; bot account, review, CODEOWNERS stay with the repository owner (D) |
| 3, 4, 18 | D (`HOST_VERIFY_CMD`, `HUMAN_PATHS`) |
| 5 | O (assistant memory note) |
| 6 | F (Graphify MCP moved into the image) |
| 7–13 | U |
| 14 | O (`hash-object --no-filters` may warn "image stale" once on CRLF repos; not listed above) |
| 15, 16 | F (per-project volumes; 3000+ file PRs held) |
| 17 | F pinned image; D NodeSource/apt packages |
| 19, 21, 22, 23, 27–32 | O |
| 20 | D (worktree/submodule) |
| 24, 25 | D (terminal escapes, stop file/pid) |
| 26 | O (branch names without `--`/`check-ref-format`; speculative, not listed above) |
| 33–36 | F |
| 37, 39 | O |
| 38 | F 0600 logs and flag fallback; D transcript in memory |
| 40, 41 | F most; O `RestoreLockfileDrift`, `AwaitMergeAndAutofix` |
| 42 | D |
| 43, 45 | O |
| 44 | F (dead code removed) |
| 46 | F `Retry-After`, `Slice`, plan/history; D prompt size; O codex `--`, `writeJSON`, block names |
| 47 | F |
| 48 | F most; O `Slug` for non-ASCII |
| 49, 51, 52, 54 | O |
| 50 | F `REQUIRE_ORACLE=1` in `go.sh`; O CI and history test |
| 53 | F |
| 55–57, 60–62 | F |
| 58, 59 | F stamp keeps binary version; O local-clone drift, old-tag e2e |
| 63–66 | F |
| 67–70 | ? (comments and README layout; re-read before the release) |
| 71 | D (Windows) |
| 72, 73 | O (review scope) |

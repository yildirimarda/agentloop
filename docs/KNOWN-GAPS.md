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
  yours to set up (a required review would stop the loop, so it is not the default).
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

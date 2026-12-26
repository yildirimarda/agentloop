# Plan

<!-- agentloop's own roadmap. This repo dogfoods itself:
       ./install.sh . && ./run.sh
     installs the loop into this repo and works through the items below. -->

## Milestone 1: Hardening

- [x] Extend tests/install-test.sh with a --dry-run assertion suite covering every managed and user file action
- [x] Raise shellcheck severity from error to warning in CI and fix every finding in install.sh, tests/install-test.sh, template/run.sh and template/setup-github.sh
- [x] Add an --uninstall flag to install.sh that removes managed files and the .agentloop stamp while leaving user files untouched, with a test

## Milestone 2: Engines

- [x] Document the engine contract in docs/ENGINES.md: required inputs (prompt, model override), expected log format for the tool-usage summary, exit-code semantics, and how run.sh verifies results independently of the engine
- [x] Add Codex CLI as a third engine (--engine codex) implementing the documented contract (note: Codex has no per-command deny mechanism — documented in docs/ENGINES.md; GitHub-side guards carry enforcement)
- [x] Add per-engine smoke tests that validate the tool-usage jq parsers against recorded fixture logs

## Milestone 3: Loop UX

- [x] Add an --auto-replan option: when -n all exhausts the plan, run one replan session to propose the next wave of items, open the plan-labelled PR, and stop for human review

## Milestone 4: Installer UX

- [x] Add install.sh --check: report installed version vs newest release tag without changing any files
- [x] Print a unified diff summary for every *.agentloop-new file at the end of an --update run
- [x] Support installing a template subset via --only (e.g. --only workflows,claude) for repos that already have parts of the setup

## Milestone 5: Skills and loop intelligence

- [x] Ship portable Agent Skills in template/.agents/skills (agentloop-* managed) visible to all three engines, with prompts naming the skill a session needs and a `skills` install group
- [x] Let sessions record project skills, report new ones after each merge, list/validate them with --skills, and disable recording with --no-learn
- [x] Pass indented item details under a PLAN.md item to its session as acceptance criteria
- [x] Seed item and task prompts with the knowledge graph's answer for the task (graphify query)
- [x] Add an engine-independent git guard in every container: no force pushes, no pushes to main/master, no pushes carrying a secret
- [x] Add --fallback-models: switch models and redo the item when a session yields nothing
- [x] Record logs/history.tsv per item and summarise it per engine/model with --stats
- [x] Add --stop, --max-cost and --notify for unattended runs
- [x] Add --doctor (every run precondition, model availability and free quota) and --build (stale-image detection)
- [x] Add --issue N and --address-review N with a maintainers-only trust gate for GitHub text
- [x] Read secrets from environment variables where the macOS keychain is missing
- [x] Add an end-to-end loop test with stubbed docker, gh, keychain and engine

## Milestone 6: Next

- [x] Detect the default branch instead of hardcoding main in run.sh, setup-github.sh and the git guard
  - BASE_BRANCH from `git symbolic-ref refs/remotes/origin/HEAD`, overridable in .agentloop.local
  - loop-test scenario with a repository whose default branch is master
- [x] Add a local verify gate: VERIFY_CMD runs in the container after a session and a red result gets one local fix session before CI
  - output clipped like CI logs; skipped when VERIFY_CMD is unset
- [x] Add --watch: when the plan is empty, poll main every N minutes and continue as soon as new items land
- [x] Route single items to another engine or model with a detail line (e.g. "engine: claude", "model: vendor/x")
- [x] Add an optional --review session: a second model reviews the PR diff and requests changes before the PR is labelled automated
- [x] When a session committed but opened no PR, push and open it from bash with the blocked label instead of stopping
- [x] Add Edit/Write deny rules for .agents/skills/agentloop-*/** to template/.claude/settings.json and assert them in tests/install-test.sh
- [ ] Add a fourth engine per docs/ENGINES.md with stream fixtures recorded from a real session (blocked, needs a human with a live key: Gemini CLI headless offers `--output-format stream-json` with init/message/tool_use/tool_result/error/result events, but Google announced on 2026-06-18 that unpaid-tier users move to Antigravity CLI — decide which CLI to target first)

## Milestone 7: Operating on free tiers

- [x] Show the task position (TASK i/N) in task results and when a run stops or is interrupted
- [x] Add --resume [BRANCH] to continue an item on the work branch a failed run kept
- [x] Read the last line of .agentloop.local even without a trailing newline; accept quoted values; warn on unknown keys
- [x] Give every setting a CLI form: --set KEY=VALUE, on/off flag pairs, --small-model, --base-branch, --graph-budget
- [x] Add SMALL_MODEL (opencode small_model via inline config, Claude's haiku slot)
- [x] Add RPM/RPD/TPM/TPD/ITPM/OTPM rate limits that pause the session container instead of hitting a 429
- [x] Count cached prompt tokens (opencode cache.read/write, claude cache_read/creation, codex cached_input_tokens) toward the token limits, with RATE_CACHE=0 / --no-rate-cache to ignore them
- [x] Print the exact --resume command (branch, stash, all/N) in the kept-branch hint and the closing box of a failed run
- [x] Accept --resume [BRANCH] [N|all] so a resumed item can be followed by later ones
- [x] Add --github-setup --list-checks / --add-check / --remove-check to change the required checks without redoing the setup

## Milestone 8: Platform profiles

Goal: one repo per platform (Android, Apple), each with its own PLAN.md; `run.sh` learns the platform from a PROFILE setting. Steps are small on purpose so free models can finish them.

- [x] Add PLATFORM, DOCKER_MEMORY and DOCKER_CPUS settings and pass them to `docker run` and `docker build`
  - add the keys to SETTING_KEYS in run.sh and template/run.sh; unset means no flag (current behaviour)
  - PLATFORM maps to `--platform`, DOCKER_MEMORY to `--memory`, DOCKER_CPUS to `--cpus`
  - loop-test: the docker stub records its arguments; assert the flags appear only when set
- [x] Add named cache volumes for Gradle and SwiftPM, mounted only when the profile asks for them
  - same pattern as the existing agent-venv volume; names are per project
  - loop-test: assert the `-v` arguments for a project that enables them and for one that does not
- [x] Add PROFILE (default: none) that selects IMAGE, PLATFORM, VERIFY_CMD defaults and the doctor tool list
  - profiles live in template/profiles/<name>.env as plain KEY=VALUE lines; an explicit setting always wins over a profile default
  - an unknown profile name is a clear error; PROFILE unset keeps today's behaviour exactly
  - loop-test: PROFILE=android sets IMAGE; `--set IMAGE=x` overrides it
- [x] Add `install.sh --profile NAME` that installs the profile's Dockerfile.agent, AGENTS.md reference section and skills
  - profiles/ files go into MANAGED_FILES and tests/install-test.sh in the same PR
  - bash 3.2 compatible: no associative arrays, no mapfile
  - old tags must keep working; note the compatibility in the PR description
- [x] Make `--doctor` check the tools a profile needs (docker platform support, disk space, Tart for apple)
  - checks are skipped when PROFILE is unset
  - loop-test: doctor output for a profile with a missing tool names that tool
- [x] Add the HOST_VERIFY_CMD setting and a host_verify_gate() next to verify_gate(): runs after the Docker gate is green, one fix session on red, skipped when unset
  - output clipped the same way as VERIFY_CMD
  - loop-test: red then green host gate with a stub command; unset means skipped
  - this is what makes development unattended: for this repo, put `HOST_VERIFY_CMD=./run.sh --selftest all` in .agentloop.local; items that add images or Tart scripts are then verified on the host by run.sh itself, so they are NOT labelled blocked
  - it must run on the host, not in the container; document the trust note (it runs repo-controlled code on the Mac, so it only runs for the repo owner's own plan items)
- [x] Add `./run.sh --selftest PROFILE`: builds the profile image (and for apple, runs the Tart check) on the host and prints PASS/FAIL per step
  - runs on the host, so it replaces most manual verification: one command instead of several
  - the result is written to logs/selftest-PROFILE.txt so --doctor can warn when a profile was never verified
  - loop-test: stubbed docker and tart, one passing and one failing step
  - `--selftest all` skips profiles that are not installed yet instead of failing, so the host gate is safe to enable before M9 and M10 land
- [x] Add a `windows` profile stub that only documents the extension point (no Dockerfile, no tests)
  - docs/ENGINES.md or docs/SETUP.md gets a "Writing a profile" section

## Milestone 9: Android profile

Everything runs in Docker. The image is native arm64 on Apple Silicon (no Rosetta, no emulation): Android build tools such as aapt2 are x86-64 only, so the image swaps in a pinned community arm64 aapt2 and points Gradle at it (verified by building a sample app, see the Dockerfile).

- [x] Add template/profiles/android/Dockerfile.agent: JDK 17, Android SDK command-line tools, platform and build-tools, Gradle wrapper support
  - native to the host architecture; pin versions with build args; no emulator
  - not blocked: the host gate (`HOST_VERIFY_CMD`, M8) builds the image on the Mac and fails the item if it breaks; do not label the PR blocked. Manual equivalent for a human:
    - run `./run.sh --selftest android` or by hand: `docker build -f template/profiles/android/Dockerfile.agent -t agent-android .`
    - success: `docker run --rm agent-android sh -c 'java -version && sdkmanager --version'` prints both versions without errors
    - failure: paste the last 30 lines of the build output into the PR and keep the checkbox unchecked
- [x] Add android.env profile defaults: IMAGE, DOCKER_MEMORY (no PLATFORM: the image is native), Gradle cache volume, VERIFY_CMD
  - VERIFY_CMD runs the quiet Gradle wrapper (next item) for build, unit tests and lint
- [x] Add scripts/gradle-quiet.sh: run Gradle with `--console=plain -q`, keep the last 60 lines and the first FAILED task, exit with Gradle's code
  - token budget: the full Gradle log must never reach the model
  - loop-test or a small unit test with a fake gradlew that prints 500 lines
- [x] Make Gradle builds fit the 2 minute shell timeout: pre-warm the daemon and dependency cache at image build, and document running long tasks through the verify gate
  - AGENTS.md reference section explains which command to run and which to avoid
- [x] Add skills agentloop-android (project layout, Kotlin and Compose conventions, test commands) and agentloop-android-ui-tests (Robolectric and Roborazzi screenshot tests, no emulator)
  - skills are MANAGED_FILES; assert them in tests/install-test.sh
- [x] Add a ci-proposals template for Android: Linux-only workflow with Gradle cache, unit tests and lint
  - lands in ci-proposals/, never in .github/workflows/; a human applies it with git mv
- [x] Add an Android scenario to tests/loop-test.sh using stubs only
  - PROFILE=android: image, platform flag and cache volume reach docker; verify gate runs the quiet wrapper
- [x] Try the Android emulator in Docker with nested virtualization on an M3 or newer Mac (optional experiment, not blocking: `./run.sh --selftest android --emulator` runs it on the host and writes go or no-go to logs/selftest-android.txt; the item is done when the result is recorded)
  - steps: `colima stop && colima start --vm-type vz --nested-virtualization --arch aarch64`, then `docker run --rm --privileged alpine ls -l /dev/kvm`
  - success: /dev/kvm exists and an arm64 emulator image boots to the home screen (`adb wait-for-device shell getprop sys.boot_completed` returns 1)
  - write the result (go or no-go, Mac model, macOS version) into docs/SETUP.md under "Manual verification"; if no-go, Robolectric/Roborazzi stays the only UI feedback
- [x] Add a sample-project build step to `--selftest android`: a tiny Gradle app in template/profiles/android/ built with `assembleDebug` inside the image, so a broken aapt2 override is caught
  - the manual experiment that proved the override: AGP 8.7.3, Gradle 8.9, compileSdk 35, one activity and one string resource; it produced a debug APK on arm64
- [x] Verify a Roborazzi screenshot test runs in the arm64 android image (Robolectric `GraphicsMode.NATIVE` on Linux arm64) and record the result in the agentloop-android-ui-tests skill
  - sample: the warm-up app plus one Compose test; if native graphics fails, record the workaround or the limit

## Milestone 10: Apple profile (iOS and macOS)

Swift logic is tested in Docker on Linux; anything that needs Xcode runs in a throwaway Tart macOS VM driven by bash, never by the model. No GitHub macOS runners.

- [x] Add template/profiles/apple/Dockerfile.agent (Swift toolchain on Ubuntu, arm64) and verify `swift build` and `swift test` for a SwiftPM package
  - not blocked: verified by the host gate (`./run.sh --selftest apple`); do not label the PR blocked. Manual equivalent:
    - by hand: `docker build -f template/profiles/apple/Dockerfile.agent -t agent-swift .`
    - success: `docker run --rm agent-swift swift --version` prints the toolchain version
- [x] Add apple.env profile defaults: IMAGE, SwiftPM cache volume, VERIFY_CMD=`swift test` for the logic package
- [x] Add scripts/swift-quiet.sh: clip SwiftPM and xcodebuild output (last 60 lines plus the first error), keep the exit code
- [x] Add scripts/tart-verify.sh: clone a base image, boot headless, copy the repo in, run the build and test command, copy the log out, delete the VM
  - no host folders mounted into the VM; no signing keys inside it
  - cleanup on exit, error and Ctrl-C (trap); VM name unique per run
  - one macOS VM at a time (Apple limits to two)
  - not blocked once prerequisites exist: the host gate runs it. selftest clones the base image on first use (large download, run.sh prints progress). The only one-time human step is `brew install cirruslabs/cli/tart` and 100 GB free disk, which `--doctor` checks
    - manual equivalent: `tart clone ghcr.io/cirruslabs/macos-tahoe-xcode:latest agentloop-base`
    - run `./run.sh --selftest apple` or `scripts/tart-verify.sh` against a tiny sample SwiftPM project
    - success: the script prints the test summary, exits 0, and `tart list` shows no leftover run VM afterwards
- [x] Add TART_IMAGE and TART_CPUS/TART_MEMORY settings and make `--doctor` check Tart, the image and free disk space (60 GB minimum)
- [x] Add a stub `tart` to tests/loop-test.sh and scenarios for success, build failure and cleanup after interruption
- [x] Add skills agentloop-ios (SwiftUI, thin views over a Swift Package logic module, Xcode 26 and iOS 26 notes) and agentloop-macos (macOS target in the same repo, shared SwiftUI code)
- [x] Add AGENTS.md reference section for the Apple profile: which commands run in Docker, which run in Tart, and why UI code must stay thin
- [x] Run the first real xcodebuild build and UI test inside Tart for a sample iOS app and a macOS target (not blocking: run by the host gate)
  - steps: after the Tart item above works, run `./run.sh --selftest apple --xcode` on a sample app
  - success: `xcodebuild test` for the iOS simulator and the macOS target both pass inside the VM
  - record timings and the working image name in docs/SETUP.md under "Manual verification"
- [x] Make `--doctor` warn when the Docker VM disk is nearly full (85% warn, 95% fail) and name the safe cleanup commands
  - found when a full disk made apt report invalid signatures; check `df` inside a throwaway container and `docker system df`
- [x] Make an installed profile active without a manual step: when PROFILE is unset, run.sh falls back to the `profile=` line of the `.agentloop` stamp that `install.sh --profile NAME` writes
  - today `install.sh --profile apple` installs profiles/apple.env but run.sh ignores it until PROFILE=apple is set in .agentloop.local (found while testing --doctor); explicit PROFILE and `--profile` keep winning
  - loop-test: stamp with `profile=demo` selects profiles/demo.env; an explicit setting still overrides; no stamp line means no profile

## Milestone 11: Cross-platform consistency

- [x] Add a "Manual verification" section to docs/SETUP.md listing every manual or fallback step of M9 and M10 with exact commands, success criteria and where to record the result
- [x] Add a product-spec template (features, API contract, design tokens, acceptance criteria) that both platform repos copy from
- [x] Add a PLAN.md derivation helper note in docs/SETUP.md: how to split one spec into an Android and an Apple PLAN.md and keep them in sync
- [x] Document the private-repo, GitHub Free setup: no required checks, the merge gate lives in run.sh (local gates first), Linux-only CI, and the one-time `git mv` of ci-proposals
- [x] Update README.md in detail for everything added in M8 to M11
  - cover: platform profiles (`--profile`, `PROFILE`, `profiles/NAME.env`, `install.sh --profile`), the android and apple profiles, `--selftest` and `HOST_VERIFY_CMD` (with the trust note), `CACHE_VOLUMES`, `PLATFORM`/`DOCKER_MEMORY`/`DOCKER_CPUS`, the Tart settings, the `--doctor` profile and disk checks, `ci-proposals/` and the one-time `git mv`
  - add a short "Mobile and desktop apps" quick start: two repos, which profile each uses, the one-time human steps (accounts, Tart, disk space) and what then runs unattended
  - keep the README an overview that links to docs/SETUP.md and docs/ENGINES.md for detail; check every command shown against `./run.sh --help`

## Discovered

<!-- Work the agent found while building. Promote with ./run.sh --replan. -->

- [ ] Validate --engine codex with a real end-to-end run (bubblewrap bypass inside the container, JSON stream against the live CLI), and evaluate pointing Codex at OpenRouter via model_providers + wire_api="responses" (unverified whether OpenRouter implements the Responses API)
- [ ] Add scripts/ssh-verify.sh to the apple profile: run the same verify command on a remote Mac over SSH, so a Linux or Windows (WSL2) host can verify Xcode work
  - same contract as tart-verify.sh (copy the project excluding .git, logs and secrets, run the command, exit 124 on timeout and 125 on setup errors, always clean the remote directory); the Mac is named by a `VERIFY_SSH_HOST` setting and `HOST_VERIFY_CMD` picks the script
  - test with a fake `ssh` and `rsync` stub in tests/loop-test.sh; document the one-time human steps (Remote Login, key) in docs/SETUP.md
- [ ] Make the apple profile's Swift image multi-architecture: add the x86_64 toolchain tarball with its own pinned sha256
  - today the Dockerfile fails on anything but arm64; pick the tarball by `dpkg --print-architecture`; `--selftest apple` stays the proof on arm64, x86-64 is checked by the build only
- [ ] Verify the loop on a Linux host and under WSL2 and record the result in docs/SETUP.md (Manual verification)
  - steps: install Docker, run `./install.sh . && ./run.sh --doctor`, then one trivial PLAN item; record distro, Docker version and whether env-var secrets worked; update the host table in README.md
- [x] Add an optional per-item `verify:` detail line: a command that proves this one item, run after the session and before the PR
  - opt-in: items without the line behave exactly as today; the line is read like `engine:` and `model:` (`detail_value`) but stays visible to the session, so it knows what will be checked
  - runs inside the container only (never on the host, so a plan item cannot run code on the user's machine), after `VERIFY_CMD` is green, in the same one-fix-session budget; still red = PR labelled `blocked`
  - test in tests/loop-test.sh: passing, failing-then-fixed, failing-twice (blocked), no verify line (unchanged); document it in docs/SETUP.md next to the routing lines and in the agentloop-plan-items skill's source under template/ only if that file is not agentloop-managed
- [x] Add an optional per-item `role:` detail line that selects a role file from `.agents/roles/NAME.md`
  - opt-in: no line = no change and no extra cost. A role file is a short instruction (and an optional first line `model: ID`) appended to the item's prompt; routing and restore reuse `route_apply`/`route_restore`; an unknown role is reported and ignored
  - ship two starter roles as user files (never overwritten): `tester` (writes tests from the item text only, does not change production code) and `analyst` (read-only: investigates and appends findings to PLAN.md as items); add them to USER_FILES in install.sh and assert them in tests/install-test.sh (all three in one PR)
  - test in tests/loop-test.sh for both engines (opencode and claude): the role text reaches the prompt, the role's model wins, the routing is undone before the next item; document in docs/SETUP.md and README.md
- [x] Add `./run.sh --report`: a read-only summary of what the loop did, from logs/history.tsv and the open PRs
  - per item: result, engine and model, duration, cost and fix sessions where the history has them; totals; the most expensive and most retried items; open PRs and `blocked` items with what they wait for. Terminal table by default, `--report html` also writes logs/report.html
  - makes no API call and changes nothing; works with an empty or missing history; test with a fixed history.tsv fixture in tests/loop-test.sh; list it in --help, README.md and docs/SETUP.md
- [x] Ship the full set of starter roles in `.agents/roles/` (log of the work, done in one pull request)
  - added to the existing `tester` and `analyst`: `developer`, `reviewer`, `security`, `debugger`, `refactorer`, `docs`, `architect`, `devops`; all are user files in USER_FILES, asserted in tests/install-test.sh together with a guard that every role file in template/.agents/roles is listed there
  - the earlier features this builds on: per-item `verify:` (#110), `role:` (#112) and `--report` (#113)


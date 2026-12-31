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

## Milestone 12: Fixes from the first real run

<!-- Source: the E2 dogfood run (a small Python CLI, "taskbox", built end to end by OpenCode + NVIDIA NIM nemotron-3.5-super in a private repo): 9 PRs merged, 3-6 minutes per item, no CI fix sessions needed. Each item below is a defect or gap that run exposed. -->

- [x] Record the first real run in docs/SETUP.md under Recorded results: the setup, what worked and the findings below
  - numbers from logs/history.tsv: 9 items, 3 to 6 minutes each, 0.3 to 0.7 million session tokens each, cost reported as 0 by NVIDIA NIM, 0 CI fix sessions, branch protection unavailable on a private Free repo and the automerge fallback merged every PR
  - findings to list (each links to its plan item): PR titles were branch names, a fix session committed but did not push, `--set` starts a run, `install.sh --model` prefixed a non-OpenRouter id, doctor could not check a NIM model, a blocked PR stopped the whole loop
- [x] Push after every fix session: when a verify, item-verify or host-verify fix session committed and a pull request is already open for the branch, the loop pushes the branch itself
  - in the run, the fix session fixed the code and committed but never pushed, so the PR stayed red in CI while the local gate was green; the prompt only asks the model to push
  - after each fix session: if the branch is ahead of its remote and a PR exists, run `git push` from bash (through the git guard); report it with an info line; no PR yet = unchanged (the loop opens it later)
  - test in tests/loop-test.sh: a fake engine that commits without pushing during a fix session, then assert the remote branch has the commit; also the no-PR case
- [x] Give every loop-opened or loop-labelled PR a Conventional Commit title and a real body
  - in the run, `gh pr create --fill` on a two-commit branch (the loop's tick commit plus the agent's commit) titled every PR with the branch name, and squash merge made that the commit on main, so release-please saw no feat or fix
  - when the loop labels a PR `automated`, check the title against `^(feat|fix|chore|docs|test|refactor|perf|ci|build)(\(.+\))?!?: .+`; if it fails, set the title to the subject of the newest non-tick commit that matches, and if none matches use `chore: <item text, shortened>`; if the body is empty, fill it with the commit subjects and the plan item
  - never touch a title that already matches; test in tests/loop-test.sh for matching, branch-name and no-match titles and for an empty body; mention it in docs/SETUP.md and the PR skill source under template
- [x] Add `./run.sh --save KEY=VALUE` that writes a setting to .agentloop.local and exits without running anything; make `--set` say "this run only" in --help
  - the run showed that `--set` is easy to mistake for a saving command: it applies the value and then starts the loop; --save validates the key against the known keys, replaces an existing line, creates the file if needed, and never touches the plan or git
  - test in tests/loop-test.sh: new key, replaced key, unknown key (error), value with spaces and `=`, and that no docker, gh or engine call happens
- [x] Let `install.sh --model` and `--small-model` accept a full provider-qualified id without adding `openrouter/`
  - today `--model nvidia-nim/nvidia/x` produced `openrouter/nvidia-nim/nvidia/x`; leave an id alone when its first segment is a provider declared in opencode.json (`provider` keys) or is `openrouter`; keep adding the prefix only for plain `vendor/model`; stay bash 3.2 compatible
  - test in tests/install-test.sh for plain, `openrouter/...` and a declared custom provider; update the header comment of install.sh
- [x] Make `--doctor` check a NVIDIA NIM model: when MODEL or the item models start with `nvidia-nim/`, call `GET https://integrate.api.nvidia.com/v1/models` with the NVIDIA key and report whether the model id is listed
  - today doctor prints "not an OpenRouter model, not checked"; offline or without a key it prints an info line and does not fail; the request sends only the key, nothing about the project
  - test with a stubbed curl in tests/loop-test.sh: listed, missing and unreachable
- [x] Add `CONTINUE_ON_BLOCKED` (`--continue-on-blocked`, default off): when an item ends with a `blocked` PR, record it and carry on with the next item instead of stopping the run
  - in the run, one blocked PR (a tester finding) stopped the loop with seven items waiting; later items may depend on the blocked one, so it stays opt-in and the final box lists every blocked PR and the items that were skipped over
  - an item whose detail lines contain `depends: <text of an earlier item>` is skipped while that item is unmerged; test in tests/loop-test.sh: continue, stop (default) and a `depends:` skip

## Milestone 13: Safety and unattended operation

- [x] Keep the Mac awake during a run: on macOS wrap the loop in `caffeinate -i -w $$` unless `KEEP_AWAKE=0` (`--no-keep-awake`)
  - a sleeping laptop pauses colima and the loop; no effect on Linux; started only when `caffeinate` exists; the process ends with the loop (also on --stop and Ctrl+C); document launchd and systemd examples for a long-running host in docs/SETUP.md
  - test with a stub `caffeinate` on PATH in tests/loop-test.sh: started once for a run, not started for --doctor or --report
- [x] Add a risk policy: `HUMAN_PATHS` (space-separated globs, default empty) and a per-item `approve: human` detail line; a PR that touches a matching path, or whose item has the line, is not labelled `automated`
  - the loop opens the PR as usual, posts one comment naming the matching files, treats it as waiting for a human (same as `blocked` for stopping and --report purposes, but with its own wording) and does not merge it
  - the globs match changed file paths from `git diff --name-only BASE...HEAD`; examples in docs/SETUP.md: migrations, auth, infrastructure, lockfiles
  - test in tests/loop-test.sh: matching path, non-matching path, `approve: human`, empty setting (unchanged)
- [x] Add a PR size guard: `MAX_PR_LINES` (default 0 = off): a PR with more added plus deleted lines than the limit is not labelled `automated`, gets a comment asking for a split, and counts as waiting for a human
  - lines from `git diff --numstat BASE...HEAD`, excluding lockfiles and files marked generated in .gitattributes; test in tests/loop-test.sh at and over the limit
- [x] Add a per-item token cap: `MAX_ITEM_TOKENS` (default 0 = off) ends a session whose running token total passes the cap and treats the item like a timeout
  - the run used 0.3 to 0.7 million tokens per small item; the stream parsers already sum tokens per session, so the watchdog can compare against the cap on every step event; engine parity: opencode, claude and codex each have their token field in docs/ENGINES.md
  - test in tests/loop-test.sh with the scripted engine emitting token counts for each engine; the kept-branch hint and the --report line say the cap was hit

## Milestone 14: Reliability

- [x] Add `ESCALATE_MODEL` (`--escalate-model`): CI-fix, verify-fix and conflict sessions use it instead of the item's model once the first attempt failed
  - the first attempt stays on the cheap or free model; escalation applies from the second session of an item; a model with its own routing line keeps it; works for all three engines through the existing `route_apply`
  - test in tests/loop-test.sh: first session on the base model, fix session on the escalation model, routing undone for the next item; --report shows the model per attempt
- [x] Detect a session that loops: end it early when the same tool call (same command or same file edit) repeats `LOOP_REPEAT` times in a row (default 8, 0 = off) and treat it like a stalled session
  - works from the stream events the live view already parses for all three engines; the message says which call repeated; the fallback model, when configured, takes over
  - test in tests/loop-test.sh with a scripted engine that repeats one call, and with one that repeats below the limit (unchanged)
- [x] Add `./run.sh --lint-plan`: a read-only session with SMALL_MODEL that scores every open plan item for being self-contained, testable and small enough for one session, and prints findings
  - one prompt for the whole plan, JSON-free plain output, at most one line per weak item with the reason and a suggested rewrite; never edits PLAN.md; skipped with a clear message when no model key is available
  - test in tests/loop-test.sh with the scripted engine; list it in --help, README.md and docs/SETUP.md next to --report

## Milestone 15: Evidence and product direction

- [x] Add a benchmark harness: `tests/bench/` with the taskbox plan from the first real run as a fixture and `scripts/bench.sh`, which installs agentloop into a scratch directory, runs the plan against a chosen engine and model and prints a table
  - table: items merged or blocked, minutes and tokens per item, fix sessions; appends one line per run to docs/SETUP.md Recorded results by hand (the script prints the line, a human pastes it); never runs in CI, needs a key
  - purpose: measure whether a prompt or loop change helps; the fixture project has a verify: line on two items and uses one role
  - test the script's argument handling and table output with a stub engine in tests/loop-test.sh
- [x] Add `./run.sh --coverage SPEC.md`: list the feature and API ids (F-01, API-01, T-...) of a product spec that appear in no plan item and in no test file
  - read-only, deterministic (grep of the ids in PLAN.md and the tests directory); exit code 0 always, the listing is the result; with two repos, `--coverage SPEC.md --against ../other-repo/PLAN.md` also lists ids planned on one side only
  - test in tests/loop-test.sh with a fixture spec; document next to the spec template in docs/SETUP.md
- [x] Ship a cloud-run template as `ci-proposals/agentloop-run.yml` plus a short guide: the loop on a GitHub-hosted runner, started by hand or on a schedule, for hosts that cannot run it (Windows) or laptops that sleep
  - a proposal file only: the agent and the installer never write `.github/workflows/`, a human moves it with `git mv`; secrets come from repository secrets through the documented env-var fallbacks; the run is limited by `--max-cost` and `-n`; the guide covers the cost of runner minutes, the maintainers-only gate and why the keychain is not used
  - install-test asserts the file is installed as a user file and parses as YAML; the guide goes in docs/SETUP.md
- [x] Add `--watch-issues LABEL`: turn issues carrying a label into pull requests, one at a time, using the existing `--issue N` flow and the maintainers-only trust gate
  - polls like `--watch`; skips issues that already have an open PR from the loop; comments on the issue with the PR link; never touches an issue from a non-maintainer
  - test in tests/loop-test.sh with the gh stub: labelled issue, already handled issue, non-maintainer issue
- [x] Write a ten-minute quick start at the top of docs/SETUP.md: one page from an empty repo to the first merged pull request, with the three things the first real run needed (a bash-only install, a build once, one keychain entry)
  - every command checked against `./run.sh --help` and `./install.sh --help`; the long phases stay as the reference below it; README.md links to it first

## Milestone 16: Move the host loop to Go

<!-- Reasons, rules, layout and test approach: docs/GO-MIGRATION.md. Every item keeps
     the bash suite green; behaviour parity first, no new features until cutover. -->

### Foundations

- [x] Write the decision record `docs/GO-MIGRATION.md` and this milestone (log of the work, one pull request)
  - why Go, what moves and what stays, the eight rules, the package layout, the four test layers, cutover and retirement
- [x] Add `scripts/inventory.sh` that writes `docs/INVENTORY.md` from `template/run.sh`: every flag (from `--help`), every `SETTING_KEYS` entry with its default, every `ITEM_OUTCOME` value, every `die` and stop message, every function name with its section, every environment variable it reads
  - deterministic output, sorted; install-test fails when the committed file is out of date (`scripts/inventory.sh --check`)
  - bash 3.2 compatible, no new dependency
- [x] Add `docs/PARITY.md` and its guard: one row per ticked item of Milestones 1 to 15 and one per INVENTORY line, with a class (behaviour, docs, bash-only, tooling), the loop-test scenarios or install-test assertions that cover it, the Go test that will, and a status (open, ported, not moving + reason)
  - generated skeleton by `scripts/parity.sh --init`, classes filled in by hand in this item; install-test fails on a ticked item or an inventory line without a row
  - decisions recorded here: bash 3.2 and shellcheck items are `bash-only`; log-of-the-work items are `docs`
- [x] Add the Go skeleton: `go.mod`, `cmd/agentloop` with `--version` and `--capabilities` (an empty list), `internal/*` packages as empty doc files, `scripts/go.sh` (runs `go build`, `go vet`, `go test` in a pinned `golang` image through Docker, with a module cache volume), a golden-file test for the help text, and `ci-proposals/go-ci.yml` (a proposal for the CI job, the workflow itself is a human decision)
  - the Go sources belong to this repository, not to `template/`, so nothing is added to `MANAGED_FILES` or `USER_FILES` (the proposal sits in `ci-proposals/` at the repo root); `bash tests/install-test.sh` runs `scripts/go.sh test` when Docker is up and skips with a message when it is not
- [x] Add the strangler shim to `template/run.sh`: with `AGENTLOOP_IMPL=go` it runs `agentloop --capabilities` from `.agentloop-bin/agentloop` (`.agentloop` is the stamp file, so the binary gets its own directory) and hands a mode over only if the binary lists it; unknown mode or no binary falls through to the bash code
  - `--impl` is not a flag, only the env var (documented in docs/GO-MIGRATION.md until cutover); loop-test gets `IMPL` so any scenario can be run against the binary, and a fake binary proves delegation and fall-through
  - progress: `LOOPTEST_IMPL=go bash tests/loop-test.sh` runs the suite with the binary and prints how many of the `run.sh` invocations Go served
- [x] Add the differential harness `tests/parity/diff.sh`: runs the whole loop-test under both implementations (`LOOPTEST_RECORD` saves every `run.sh` invocation) and compares exit code, normalised output (paths, timestamps, pids), `logs/history.tsv`, the `gh`, `docker` and engine call logs and `git log --graph`
  - known allowed differences live in `tests/parity/allow.txt` with a reason each; the harness exits non-zero on any other difference

### Pure logic (read-only modes first)

- [x] Port settings: `internal/config` reads `.agentloop.local` (quotes, no trailing newline, unknown-key warning, the `profile=` fallback), environment overrides, per-run `--set KEY=VALUE`, `--save`, profile defaults and the `profile=` stamp fallback, validation of every value and every default of `SETTING_KEYS` (the flag forms of the settings, the on/off pairs and `--set` on the command line, move with the argument parsing item)
  - table tests built from INVENTORY; `--save` and `--set` scenarios of loop-test pass under `AGENTLOOP_IMPL=go`
- [x] Port argument parsing and `--help`: every flag of the INVENTORY with the same exit codes and error text; help text identical to bash (`internal/cli/usage.txt`, kept equal to the heredoc by a test)
  - the progress table shows every parse-only scenario green
- [x] Port the plan parser: `internal/plan` with items, indented details, `depends:`, `verify:`, `role:`, `engine:`, `model:`, `approve:`, milestone headings, `plan_pick`, `plan_next`, `plan_details`, `--dry-run`
  - fixtures from `tests/` and the real PLAN.md files (this repo, taskbox, trial); property test: parse then print returns the file
- [x] Port history, `--stats` and `--report`: `internal/history` reads and appends `logs/history.tsv` (same columns, same escaping), `--stats` per engine and model, `--report` including the open PR section through the `gh` stub
  - the differential harness shows identical output for the report scenarios
- [x] Port `--coverage` and `--skills`
  - the shim hands both to the binary; checked against the bash output on fixture projects, exit codes included
  - the shim now hands these modes to the binary under `AGENTLOOP_IMPL=go`
- [ ] Port the host preconditions: `internal/doctor` (`--doctor`, `--build`, stale-image detection, NIM and escalate/review model checks, Docker disk and Tart checks) and `--selftest PROFILE`
  - checks run through `execx` so tests use the same stubs as loop-test

### Infrastructure

- [x] Port process execution: `internal/execx` (timeouts, process groups, signal forwarding, an in-memory fake for unit tests) and `internal/dockerx` (the wrappers, `in_container`, run-container tracking and kill, the image stamp, volumes, PLATFORM, memory and CPU limits, cache volumes)
  - unit tests record the exact `docker` argument lists; the differential harness compares them with bash
- [x] Port secrets and the git guard install: keychain on macOS, the environment-variable fallbacks, the `gh-agent` and `gh-admin` tokens, the guard files copied into containers; secrets never appear in logs or call logs (a test greps the logs)
- [x] Port the GitHub layer: `internal/ghx` (PR lookup by branch, create, label, merge state, CI verdict from the Actions API, issue and review text with the maintainers-only gate, comments)
  - the `gh` stub of loop-test is the contract; every call the bash code makes is made with the same arguments
- [x] Port git operations: `internal/gitx` (work branch creation with the plan tick, stash, resume branches, push, merge of the default branch, conflict detection, the clean-tree and up-to-date guards) and the run lock `.git/agentloop.lock`

### Sessions and engines

- [x] Port the engine command lines: `internal/engine` for opencode, claude and codex (model, small model, inline config, permission flags, per-engine environment) from the contract in docs/ENGINES.md; table tests of the argument lists
- [x] Port the stream parsers: tool calls, token counts including cache read and write, cost, final message, from the recorded fixtures; the same numbers as the jq parsers in bash on every fixture
- [x] Port rate limits and transient errors: RPM, RPD, TPM, TPD, ITPM, OTPM pauses that freeze the session container, provider-error waits with continue, `--fallback-models`, `ESCALATE_MODEL`
  - a fake clock for tests; no real sleeping in the suite
- [x] Port the session runner and its watchdogs: `internal/session` (start, stream, stall timeout, `MAX_ITEM_TOKENS`, repeated-tool-call detection; the `--stop` request, interruption, cleanup and caffeinate come with the plan loop), with the same stop messages and exit codes

- [ ] Port `--lint-plan`: the prompt, the read-only session with SMALL_MODEL and the report of findings
  - needs the session runner, so it comes right after it; the static plan lint is already in `internal/plan`
- [x] Port the prompts: `internal/prompts` fills templates that `scripts/gen-prompts.sh` generates from the prompt functions of run.sh (each function run with `@@NAME@@` in place of its inputs); install-test fails when they are out of date
  - every prompt and fragment is compared with the bash function over the variants (skills present or not, flags on and off, details, role, graph, comments)

### Flows

- [x] Port the PR flow: Conventional Commit title and body, labels, the `blocked` fallback when a session committed but opened no PR, push after fix sessions, the risk hold (`HUMAN_PATHS`, `approve: human`) and the size hold (`MAX_PR_LINES`), wait for merge with the CI verdict and the stuck-behind-base case
<<<<<<< HEAD
- [x] Port the verify gates and review: `VERIFY_CMD`, per-item `verify:`, `HOST_VERIFY_CMD`, the single local fix session each, the optional `--review` session, project skill recording and the report after each merge
||||||| da61f82
- [ ] Port the PR flow: Conventional Commit title and body, labels, the `blocked` fallback when a session committed but opened no PR, push after fix sessions, the risk hold (`HUMAN_PATHS`, `approve: human`) and the size hold (`MAX_PR_LINES`), wait for merge with the CI verdict and the stuck-behind-base case
- [ ] Port the verify gates and review: `VERIFY_CMD`, per-item `verify:`, `HOST_VERIFY_CMD`, the single local fix session each, the optional `--review` session, project skill recording and the report after each merge
=======
- [ ] Port the verify gates and review: `VERIFY_CMD`, per-item `verify:`, `HOST_VERIFY_CMD`, the single local fix session each, the optional `--review` session, project skill recording and the report after each merge
>>>>>>> origin/main
- [ ] Port the one-off modes: `--task`, `--issue`, `--address-review`, `--init`, `--replan`, `--auto-replan`
  - the shim hands these to the binary; the scenarios 11 to 14 and the issue and review scenarios of loop-test pass under `AGENTLOOP_IMPL=go`
- [ ] Port the plan loop: `-n N|all`, `--next`, `--resume BRANCH [N|all]`, `CONTINUE_ON_BLOCKED`, `depends:`, budget (`--max-cost`), `--notify`, the closing box and the kept-branch hint, history rows per item and outcome
- [ ] Port the long-running modes: `--watch`, `--watch-issues`, `--stop`, `--github-setup` with its check subcommands (the script itself stays shell and runs in the container)

### Release and cutover

- [ ] Teach `install.sh` to fetch the binary: detect OS and architecture, download the release asset and its sha256 file, verify, install to `.agentloop-bin/agentloop`, fall back to bash `run.sh` with a clear message when none exists; `--update`, `--check` and `--uninstall` handle the binary; bash 3.2 compatible; compatibility note for old tags in the PR
  - install-test uses a local file server stub for the asset; a wrong hash must abort without touching the project
- [ ] Add a release proposal `ci-proposals/agentloop-release-go.yml`: cross-build for darwin and linux (arm64 and amd64), static, `-trimpath`, version stamp, `sha256sums.txt`, a GitHub build attestation, attached to the release-please release; plus the guide for the human who moves it into `.github/workflows/`
  - a note in docs/SETUP.md: how to verify a download by hand
- [ ] Parity audit: run `tests/loop-test.sh` and `tests/install-test.sh` fully under `AGENTLOOP_IMPL=go`; run the differential harness for every scenario; close or justify every open PARITY.md row; record the result in docs/GO-MIGRATION.md
  - exit criterion: zero open rows, zero unexplained differences
- [ ] Real-run parity: run the trial project's plan with bash and with Go on the same engine and model, compare the reports and `scripts/bench.sh` tables, record both in docs/SETUP.md (Recorded results)
  - exit criterion: same outcomes per item, minutes and tokens within the run-to-run spread
- [ ] Cut over: Go is the default (`AGENTLOOP_IMPL=bash` keeps the old path), `template/run.sh` becomes the shim plus `run-legacy.sh`; update the lint, syntax and test commands in AGENTS.md and CLAUDE.md for Go (`go vet`, `go test`, shellcheck for the remaining scripts) and document the change in README and SETUP
- [ ] Rewrite the documentation for the Go layout: ENGINES (where each engine lives), SETUP (install fetches a binary, how to verify it, how to roll back), README, AGENTS.md of this repo (the per-package workflow), the knowledge-graph notes; a guard that every flag and setting is still documented
- [ ] Retire the bash loop: delete `run-legacy.sh` and the shim fallback after one release without a parity report; remove the bash-only items from PARITY.md and the shellcheck entries for `run.sh`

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
- [x] Fix what the second real run showed (log of the work, done in one pull request)
  - a PR held for a human (`approve: human`, `HUMAN_PATHS`) or labelled `blocked` kept its branch-name title, so its squash merge would not have counted for release-please: it now gets the same Conventional Commit title as a labelled PR
  - `--doctor` checked only `MODEL` and `FALLBACK_MODELS` against NVIDIA NIM: it now also checks `ESCALATE_MODEL` and `REVIEW_MODEL`
  - the `--lint-plan` prompt asks for the findings only (a real model added a summary sentence and repeated its line)
  - seen working with a real model (NVIDIA NIM nemotron): `--save`, the doctor NIM check, `--lint-plan` (found the one vague item), `--coverage`, Conventional titles on merged PRs, `approve: human` and `HUMAN_PATHS` holds with a comment, `--continue-on-blocked` and `depends:` ending with the list of held PRs and exit 1
  - the second real run is recorded in docs/SETUP.md (Recorded results)
- [x] Review all documentation against the code after Milestones 12 to 15 (log of the work, one pull request)
  - README: engines paragraph (NVIDIA NIM), the "stays in bounds" and unattended bullets, the install and update tables (roles, cloud proposal), per-item lines as a list with ten roles, the roadmap (it still stopped at Milestone 11)
  - SETUP: file tree, quick reference and health check, Phase 7 and 8 practices, three new stop messages, the profile settings keys, `--stall-timeout`; ENGINES: the token and tool-call readers added to the engine checklist; the spec template mentions `--coverage`
  - guards in tests/install-test.sh: every setting key of run.sh and every flag the quick start shows must be documented or exist
- [x] Document recurring maintenance as scheduled one-off tasks (log of the work, one pull request)
  - decision: no "recurring item" feature in the plan; `./run.sh --task` from a scheduler already gives one reviewable PR per run, and the `agentloop-dependencies` skill covers dependency updates
  - docs/SETUP.md: task texts, the `HUMAN_PATHS` and `MAX_PR_LINES` guards for chore PRs, a lock-and-pull wrapper script, and cron, launchd and systemd pointers, with the caveats (Docker running at that hour, keychain access from cron, untested on a scheduler)
  - noted for later: `run.sh` has no lock against two runs in one working tree
- [x] Add a run lock so two runs cannot share one working tree (log of the work, one pull request)
  - `run.sh` holds `.git/agentloop.lock` (mkdir, pid inside); a second run refuses, a stale lock is taken over, `--watch-issues` children inherit it; loop-test scenario 77; docs/SETUP.md wrapper no longer needs its own lock

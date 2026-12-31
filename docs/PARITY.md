# Parity of the Go port

Generated and kept by `scripts/parity.sh` (see GO-MIGRATION.md). One row per ticked item of
Milestones 1 to 15 and per line of INVENTORY.md. **Status:** `open` (not ported yet), `ported`
(a Go test and the loop-test scenarios named under *Covered by* pass), `not-moving` (needs a
reason). **Go item** is the Milestone 16 item that owns it: `config` = Port settings; `args` = Port argument parsing and --help; `plan` = Port the plan parser; `history` = Port history, --stats and --report; `modes` = Port --coverage, --skills, --lint-plan; `doctor` = Port the host preconditions; `exec` = Port process execution; `secrets` = Port secrets and the git guard install; `github` = Port the GitHub layer; `gitops` = Port git operations; `engines` = Port the engine command lines; `streams` = Port the stream parsers; `limits` = Port rate limits and transient errors; `session` = Port the session runner; `prflow` = Port the PR flow; `gates` = Port the verify gates and review; `oneoff` = Port the one-off modes; `loop` = Port the plan loop; `watch` = Port the long-running modes.

| Key | Class | Go item | Covered by | Status | Notes |
|---|---|---|---|---|---|
| plan: Extend tests/install-test.sh with a --dry-run assertion suite covering every managed and u | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Raise shellcheck severity from error to warning in CI and fix every finding in install.sh, | bash-only | - |  | not-moving | specific to bash, nothing to port |
| plan: Add an --uninstall flag to install.sh that removes managed files and the .agentloop stamp | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Document the engine contract in docs/ENGINES.md: required inputs (prompt, model override), | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Add Codex CLI as a third engine (--engine codex) implementing the documented contract (not | behaviour | engines | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add per-engine smoke tests that validate the tool-usage jq parsers against recorded fixtur | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add an --auto-replan option: when -n all exhausts the plan, run one replan session to prop | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add install.sh --check: report installed version vs newest release tag without changing an | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Print a unified diff summary for every *.agentloop-new file at the end of an --update run | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Support installing a template subset via --only (e.g. --only workflows,claude) for repos t | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Ship portable Agent Skills in template/.agents/skills (agentloop-* managed) visible to all | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Let sessions record project skills, report new ones after each merge, list/validate them w | behaviour | modes | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Pass indented item details under a PLAN.md item to its session as acceptance criteria | behaviour | plan | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Seed item and task prompts with the knowledge graph's answer for the task (graphify query) | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add an engine-independent git guard in every container: no force pushes, no pushes to main | behaviour | secrets | gitx.WriteGuard (the guard script itself stays shell) | ported |  |
| plan: Add --fallback-models: switch models and redo the item when a session yields nothing | behaviour | limits | session.Fallback (the switch itself happens in the plan loop) | ported |  |
| plan: Record logs/history.tsv per item and summarise it per engine/model with --stats | behaviour | history | history.Append, Stats; the accounting calls come with the session runner | ported |  |
| plan: Add --stop, --max-cost and --notify for unattended runs | behaviour | session | loop-test | ported |  |
| plan: Add --doctor (every run precondition, model availability and free quota) and --build (stal | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Add --issue N and --address-review N with a maintainers-only trust gate for GitHub text | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Read secrets from environment variables where the macOS keychain is missing | behaviour | secrets | secrets_test | ported |  |
| plan: Add an end-to-end loop test with stubbed docker, gh, keychain and engine | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Detect the default branch instead of hardcoding main in run.sh, setup-github.sh and the gi | behaviour | secrets | gitx.DetectBaseBranch (setup-github.sh stays shell) | ported |  |
| plan: Add a local verify gate: VERIFY_CMD runs in the container after a session and a red result | behaviour | gates | flow/gates_test.go | ported |  |
| plan: Add --watch: when the plan is empty, poll main every N minutes and continue as soon as new | behaviour | watch | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Route single items to another engine or model with a detail line (e.g. "engine: claude", " | behaviour | plan | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add an optional --review session: a second model reviews the PR diff and requests changes | behaviour | gates | flow/gates_test.go | ported |  |
| plan: When a session committed but opened no PR, push and open it from bash with the blocked lab | behaviour | loop | flow/pr_test.go | ported |  |
| plan: Add Edit/Write deny rules for .agents/skills/agentloop-*/** to template/.claude/settings.j | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Show the task position (TASK i/N) in task results and when a run stops or is interrupted | behaviour | loop | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add --resume [BRANCH] to continue an item on the work branch a failed run kept | behaviour | loop | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Read the last line of .agentloop.local even without a trailing newline; accept quoted valu | behaviour | config | TestParseLocal | ported |  |
| plan: Give every setting a CLI form: --set KEY=VALUE, on/off flag pairs, --small-model, --base-b | behaviour | config | cli.Parse, TestSettingFlags | ported |  |
| plan: Add SMALL_MODEL (opencode small_model via inline config, Claude's haiku slot) | behaviour | engines | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add RPM/RPD/TPM/TPD/ITPM/OTPM rate limits that pause the session container instead of hitt | behaviour | limits | session.Limiter tests | ported |  |
| plan: Count cached prompt tokens (opencode cache.read/write, claude cache_read/creation, codex c | behaviour | limits | engine.SessionTokens/SessionMetrics (rate accounting comes with the limits item) | ported |  |
| plan: Print the exact --resume command (branch, stash, all/N) in the kept-branch hint and the cl | behaviour | loop | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Accept --resume [BRANCH] [N/all] so a resumed item can be followed by later ones | behaviour | loop | TestResumeForms (parsing only; the resume flow is the plan loop item) | ported |  |
| plan: Add --github-setup --list-checks / --add-check / --remove-check to change the required che | behaviour | watch | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add PLATFORM, DOCKER_MEMORY and DOCKER_CPUS settings and pass them to `docker run` and `do | behaviour | config | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add named cache volumes for Gradle and SwiftPM, mounted only when the profile asks for the | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add PROFILE (default: none) that selects IMAGE, PLATFORM, VERIFY_CMD defaults and the doct | behaviour | config | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add `install.sh --profile NAME` that installs the profile's Dockerfile.agent, AGENTS.md re | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Make `--doctor` check the tools a profile needs (docker platform support, disk space, Tart | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Add the HOST_VERIFY_CMD setting and a host_verify_gate() next to verify_gate(): runs after | behaviour | gates | flow/gates_test.go | ported |  |
| plan: Add `./run.sh --selftest PROFILE`: builds the profile image (and for apple, runs the Tart | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Add a `windows` profile stub that only documents the extension point (no Dockerfile, no te | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add template/profiles/android/Dockerfile.agent: JDK 17, Android SDK command-line tools, pl | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add android.env profile defaults: IMAGE, DOCKER_MEMORY (no PLATFORM: the image is native), | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add scripts/gradle-quiet.sh: run Gradle with `--console=plain -q`, keep the last 60 lines | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Make Gradle builds fit the 2 minute shell timeout: pre-warm the daemon and dependency cach | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add skills agentloop-android (project layout, Kotlin and Compose conventions, test command | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add a ci-proposals template for Android: Linux-only workflow with Gradle cache, unit tests | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add an Android scenario to tests/loop-test.sh using stubs only | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Try the Android emulator in Docker with nested virtualization on an M3 or newer Mac (optio | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add a sample-project build step to `--selftest android`: a tiny Gradle app in template/pro | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Verify a Roborazzi screenshot test runs in the arm64 android image (Robolectric `GraphicsM | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add template/profiles/apple/Dockerfile.agent (Swift toolchain on Ubuntu, arm64) and verify | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add apple.env profile defaults: IMAGE, SwiftPM cache volume, VERIFY_CMD=`swift test` for t | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add scripts/swift-quiet.sh: clip SwiftPM and xcodebuild output (last 60 lines plus the fir | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add scripts/tart-verify.sh: clone a base image, boot headless, copy the repo in, run the b | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add TART_IMAGE and TART_CPUS/TART_MEMORY settings and make `--doctor` check Tart, the imag | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Add a stub `tart` to tests/loop-test.sh and scenarios for success, build failure and clean | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add skills agentloop-ios (SwiftUI, thin views over a Swift Package logic module, Xcode 26 | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add AGENTS.md reference section for the Apple profile: which commands run in Docker, which | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Run the first real xcodebuild build and UI test inside Tart for a sample iOS app and a mac | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Make `--doctor` warn when the Docker VM disk is nearly full (85% warn, 95% fail) and name | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Make an installed profile active without a manual step: when PROFILE is unset, run.sh fall | behaviour | config | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add a "Manual verification" section to docs/SETUP.md listing every manual or fallback step | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Add a product-spec template (features, API contract, design tokens, acceptance criteria) t | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Add a PLAN.md derivation helper note in docs/SETUP.md: how to split one spec into an Andro | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Document the private-repo, GitHub Free setup: no required checks, the merge gate lives in | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Update README.md in detail for everything added in M8 to M11 | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Record the first real run in docs/SETUP.md under Recorded results: the setup, what worked | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| plan: Push after every fix session: when a verify, item-verify or host-verify fix session commit | behaviour | gates | flow/gates_test.go | ported |  |
| plan: Give every loop-opened or loop-labelled PR a Conventional Commit title and a real body | behaviour | prflow | flow/pr_test.go | ported |  |
| plan: Add `./run.sh --save KEY=VALUE` that writes a setting to .agentloop.local and exits withou | behaviour | config | Go code and tests of the matching package; loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Let `install.sh --model` and `--small-model` accept a full provider-qualified id without a | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Make `--doctor` check a NVIDIA NIM model: when MODEL or the item models start with `nvidia | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| plan: Add `CONTINUE_ON_BLOCKED` (`--continue-on-blocked`, default off): when an item ends with a | behaviour | loop | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Keep the Mac awake during a run: on macOS wrap the loop in `caffeinate -i -w $$` unless `K | behaviour | session | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add a risk policy: `HUMAN_PATHS` (space-separated globs, default empty) and a per-item `ap | behaviour | prflow | flow/pr_test.go | ported |  |
| plan: Add a PR size guard: `MAX_PR_LINES` (default 0 = off): a PR with more added plus deleted l | behaviour | prflow | flow/pr_test.go | ported |  |
| plan: Add a per-item token cap: `MAX_ITEM_TOKENS` (default 0 = off) ends a session whose running | behaviour | session | session.Watchdog TestWatchdogChecks | ported |  |
| plan: Add `ESCALATE_MODEL` (`--escalate-model`): CI-fix, verify-fix and conflict sessions use it | behaviour | gates | session.Escalation | ported |  |
| plan: Detect a session that loops: end it early when the same tool call (same command or same fi | behaviour | session | session.Watchdog TestWatchdogChecks | ported |  |
| plan: Add `./run.sh --lint-plan`: a read-only session with SMALL_MODEL that scores every open pl | behaviour | modes | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Add a benchmark harness: `tests/bench/` with the taskbox plan from the first real run as a | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add `./run.sh --coverage SPEC.md`: list the feature and API ids (F-01, API-01, T-...) of a | behaviour | modes | coverage_test TestRunAgainstBash | ported |  |
| plan: Ship a cloud-run template as `ci-proposals/agentloop-run.yml` plus a short guide: the loop | tooling | - |  | not-moving | shell script or file that ships unchanged (installer, profiles, container scripts, tests) |
| plan: Add `--watch-issues LABEL`: turn issues carrying a label into pull requests, one at a time | behaviour | watch | loop-test under LOOPTEST_IMPL=go | ported |  |
| plan: Write a ten-minute quick start at the top of docs/SETUP.md: one page from an empty repo to | docs | - |  | not-moving | documentation; rewritten by the documentation item |
| inv:Flags: --add-check | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --address-review | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --against | behaviour | args | served by the binary | ported |  |
| inv:Flags: --ambitious | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --auto-replan | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --base-branch | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --build | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --ci-retries | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --continue-on-blocked | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --coverage | behaviour | args | served by the binary | ported |  |
| inv:Flags: --discover | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --doctor | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --emulator | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --escalate-model | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --fallback-models | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --git-guard | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --github-setup | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --graph | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --graph-budget | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --graph-context | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --headroom | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --image | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --init | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --issue | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --itpm | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --keep-awake | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --learn | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --lint-plan | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --list-checks | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --max-cost | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --max-growth | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --next | behaviour | args | served by the binary | ported |  |
| inv:Flags: --no-ambitious | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-auto-replan | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-continue-on-blocked | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-discover | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-git-guard | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-graph | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-graph-context | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-headroom | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-keep-awake | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-learn | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-notify | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-rate-cache | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --no-wait | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --notify | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --otpm | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --profile | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --rate-cache | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --reindex | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --remove-check | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --replan | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --report | behaviour | args | served by the binary; TestStatsAndReportAgainstBash | ported |  |
| inv:Flags: --resume | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --retry-errors | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --retry-wait | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --review | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --rpd | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --rpm | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --save | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --selftest | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --set | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --skills | behaviour | args | served by the binary | ported |  |
| inv:Flags: --small-model | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --stall-timeout | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --stats | behaviour | args | served by the binary; TestStatsAndReportAgainstBash | ported |  |
| inv:Flags: --stop | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --task | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --tests | behaviour | args | served by the binary | ported |  |
| inv:Flags: --timeout | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --tpd | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --tpm | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --trust-input | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --verify | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --wait | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --watch | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --watch-issues | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: --xcode | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: -e/--engine | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: -f/--file | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: -h/--help | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: -m/--model | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Flags: -n/--tasks | behaviour | args | cli.Parse; TestEveryFlagOfRunShIsKnown (the behaviour of a mode flag is tracked under its mode) | ported |  |
| inv:Settings: AMBITIOUS = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: AUTO_REPLAN = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: BASE_BRANCH = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: CACHE_VOLUMES = "${CACHE_VOLUMES:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: CI_RETRIES = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: CONTINUE_ON_BLOCKED = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: DISCOVER = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: DOCKER_CPUS = "${DOCKER_CPUS:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: DOCKER_MEMORY = "${DOCKER_MEMORY:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: ENGINE = "${ENGINE:-opencode}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: ESCALATE_MODEL = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: FALLBACK_MODELS = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: GIT_GUARD = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: GRAPH_BUDGET = 1200 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: GRAPH_CONTEXT = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: HEADROOM = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: HOST_VERIFY_CMD = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: HUMAN_PATHS = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: IMAGE = "${IMAGE:-agent}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: ITPM = (none) | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: KEEP_AWAKE = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: LEARN = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: LOOP_REPEAT = "${AGENTLOOP_LOOP_REPEAT:-8}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: MAX_COST = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: MAX_GROWTH = 10 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: MAX_ITEM_TOKENS = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: MAX_PR_LINES = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: MODEL = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: NEED_CMDS = "${NEED_CMDS:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: NEED_DISK_GB = "${NEED_DISK_GB:-0}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: NOTIFY = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: OTPM = (none) | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: PLATFORM = "${PLATFORM:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: PROFILE = "${PROFILE:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: RATE_CACHE = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: RETRY_ERR = 3 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: RETRY_WAIT = 60 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: REVIEW_MODEL = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: RPD = (none) | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: RPM = 0 RPD=0 TPM=0 TPD=0 ITPM=0 OTPM=0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: SMALL_MODEL = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: STALL_MIN = 45 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TART_CPUS = "${TART_CPUS:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TART_IMAGE = "${TART_IMAGE:-ghcr.io/cirruslabs/macos-tahoe-xcode:latest}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TART_MEMORY = "${TART_MEMORY:-}" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TIMEOUT_MIN = 45 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TPD = (none) | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: TPM = (none) | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: USE_GRAPH = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: VERIFY_CMD = "" | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: WAIT = 1 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Settings: WATCH_MIN = 0 | behaviour | config | TestDefaultsMatchInventory, TestKeysMatchRunSh | ported |  |
| inv:Item outcomes: blocked | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: ci-failed | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: interrupted | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: linted | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: merged | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: no-pr | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: no-pr-commits | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: not-merged | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: opened | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: plan-pr | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: replied | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Item outcomes: token-cap | behaviour | prflow | history.Append and the loop use this outcome; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Environment va: AGENTLOOP_BIN | tooling | - |  | not-moving | read by the bash shim only (the shim stays after cutover) |
| inv:Environment va: AGENTLOOP_GH_ADMIN_TOKEN | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_GH_AGENT_TOKEN | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_IMPL | tooling | - |  | not-moving | read by the bash shim only (the shim stays after cutover) |
| inv:Environment va: AGENTLOOP_IMPL_LOG | tooling | - |  | not-moving | read by the bash shim only (the shim stays after cutover) |
| inv:Environment va: AGENTLOOP_LOCK_OWNER | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_LOOP_REPEAT | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_NOTIFY_URL | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_SLEEP_UNIT | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: AGENTLOOP_YES | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: ANTHROPIC_API_KEY | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: ANTHROPIC_KEY | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Environment va: CODEX_API_KEY | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: CODEX_KEY | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Environment va: GH_AGENT_TOKEN | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Environment va: GH_RUN_TOKEN | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Environment va: GH_TOKEN | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: NVIDIA_API_KEY | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: NVIDIA_KEY | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Environment va: OPENROUTER_API_KEY | behaviour | secrets | secrets.EnvName / config / gitx.Lock / loop.watchUnit read it | ported |  |
| inv:Environment va: OPENROUTER_KEY | behaviour | secrets | - | not-moving | a variable of the bash code, not an environment variable of the product |
| inv:Messages: #$ISSUE_NUM is a pull request — use --address-review $ISSUE_NUM | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: $PLAN already exists — refusing to overwrite it. | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: $PLAN not found. Bootstrap it first:  ./run.sh --init \ | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: $PLAN not found. Bootstrap it:  ./run.sh --init \ | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: $_v must be 1 or 0 (got '${!_v}') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: $_v must be a whole number (got '${!_v}') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --address-review needs a pull request number | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --init committed a plan but opened no PR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --init needs a description (text or -f file) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --init produced no plan | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --issue needs an issue number | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume needs a work branch, not $BASE_BRANCH | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume: $br has no plan item ticked that $BASE_BRANCH still shows open, so there is nothing to con | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume: could not re-apply the stashed leftovers ($stash) — resolve with:  git stash pop | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume: could not switch to $br — commit or stash your changes first | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume: no work branch to continue. Kept branches are listed by:  git branch --list 'agent/*' | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --resume: there is no local branch '$br' | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: --task needs text | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: BASE_BRANCH has odd characters (got '$BASE_BRANCH') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: CACHE_VOLUMES: unknown cache '$_c' (use gradle, swiftpm) | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: CI is still failing on PR #$pr | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: DOCKER_CPUS must be a number like 2 or 1.5 (got '$DOCKER_CPUS') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: DOCKER_MEMORY must look like 8g or 4096m (got '$DOCKER_MEMORY') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: Docker is not running. Start it with 'colima start' or open Docker Desktop. | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: Dockerfile.agent not found in $REPO_DIR | behaviour | session | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Messages: MAX_COST / --max-cost needs an amount in USD, like 5 or 2.50 (got '$MAX_COST') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PLATFORM must look like linux/amd64 (got '$PLATFORM') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PR #$REVIEW_PR is $_state — only an open PR can take more commits | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PR #$pr conflicts with $BASE_BRANCH | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PR #$pr did not merge (${WAIT_WHY:-unknown}) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PR #$pr is $(pr_flag_phrase) — it needs you | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PR #$pr reverted ticks of earlier items in PLAN.md | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: PROFILE must be a plain name like android (got '$PROFILE') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: SMALL_MODEL has odd characters (got '$SMALL_MODEL') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: TART_CPUS must be a whole number (got '$TART_CPUS') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: TART_IMAGE must be an image reference like ghcr.io/cirruslabs/macos-tahoe-xcode:latest (got '$TART_I | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: TART_MEMORY must be a whole number of megabytes like 8192 (got '$TART_MEMORY') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: a PR needs a human (--continue-on-blocked kept the run going) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: a session produced no commits and no PR ('$item') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: another run is already working in this directory (pid $pid). Wait for it, stop it with ./run.sh --st | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: another run.sh (pid $_cpid) is already working in this checkout. | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: commits but no pull request ('$item') | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not check out the PR's branch '$_branch' | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not create work branch $branch | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not pull $BASE_BRANCH after PR #$pr merged | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not read PR #$REVIEW_PR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not read issue #$ISSUE_NUM — does it exist? On private repos the | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: could not take the run lock in $gd | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: image '$IMAGE' not found. Build it:  ./run.sh --build | behaviour | session | message present in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: issue #$ISSUE_NUM is $_state | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: issue #$ISSUE_NUM was opened by @$_author ($_assoc), not by a maintainer. Text from | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: no review feedback on PR #$REVIEW_PR$( (( TRUST_INPUT )) // echo ' from maintainers') — nothing to a | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: profile '$SELFTEST_NAME' is not installed (no profiles/$SELFTEST_NAME.env) | behaviour | session | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Messages: rate limits (RPM/RPD/TPM/TPD/ITPM/OTPM) need jq to read the engine's usage events — install jq or le | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: secret '$2' not found. Add it to the macOS keychain: | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: selftest name must be a plain profile name like android (got '$SELFTEST_NAME') | behaviour | session | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Messages: setup-github.sh not found in $REPO_DIR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the $kind session changed nothing on PR #$pr | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the $kind session committed but opened no PR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the $kind session did not push to PR #$pr | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the $kind session produced no commits and no PR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the item of PR #$pr was not ticked off in PLAN.md | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the plan grew by $total_added items (over --max-growth $MAX_GROWTH) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the replan session opened no plan PR | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: the replan session produced nothing | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: unknown PROFILE '$PROFILE' (no profiles/$PROFILE.env; available: ${_avail:-none}) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: unknown engine: '$ENGINE' (use opencode, claude or codex) | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: working tree is not clean — commit or stash before --resume switches to $br. | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: working tree is not clean — commit or stash before starting a run. | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Messages: working tree is not clean — commit or stash first (the lint session must not mix with your changes). | behaviour | session | message is in the Go code; loop-test and diff.sh under LOOPTEST_IMPL=go | ported |  |
| inv:Settings: .agentloop.loc: apply_setting | behaviour | config | Settings.Apply, TestApply | ported |  |
| inv:Settings: .agentloop.loc: usage | behaviour | args | cli.Usage, TestUsageMatchesRunSh, TestHelpIsTheRunShUsage | ported |  |
| inv:Argument parsing: _gh_set_action | behaviour | args | cli.Parse, TestWatchIssuesKeepsTheOtherArguments | ported |  |
| inv:Helpers: die | behaviour | exec | the Go code prints the same lines (loop-test under LOOPTEST_IMPL=go) | ported |  |
| inv:Helpers: info | behaviour | exec | the Go code prints the same lines (loop-test under LOOPTEST_IMPL=go) | ported |  |
| inv:Helpers: rule | behaviour | exec | the Go code prints the same lines (loop-test under LOOPTEST_IMPL=go) | ported |  |
| inv:Helpers: plan_count | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_remaining | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_done_count | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_pick | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_next | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_details | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_details_for | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Helpers: plan_lint | behaviour | exec | plan_test.go TestAgainstBash (awk and grep output compared) | ported |  |
| inv:Skills (.agents/skills/<: skill_field | behaviour | modes | skills_test TestListingAgainstBash | ported |  |
| inv:Skills (.agents/skills/<: skill_problems | behaviour | modes | skills_test TestListingAgainstBash | ported |  |
| inv:Skills (.agents/skills/<: skills_list | behaviour | modes | skills_test TestListingAgainstBash | ported |  |
| inv:Skills (.agents/skills/<: skills_present | behaviour | modes | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Run accounting: logs/his: add_cost | behaviour | history | session.Runner (round4) and session.Limits.Any | ported |  |
| inv:Run accounting: logs/his: item_begin | behaviour | history | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Run accounting: logs/his: item_end | behaviour | history | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Run accounting: logs/his: json_escape | behaviour | history | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Run accounting: logs/his: notify | behaviour | history | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Run accounting: logs/his: notify_exit | behaviour | history | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Run accounting: logs/his: secret_env_name | behaviour | history | secrets_test TestAgainstBash | ported |  |
| inv:Run accounting: logs/his: secret_optional | behaviour | history | secrets_test TestAgainstBash | ported |  |
| inv:Run accounting: logs/his: require_secret | behaviour | history | secrets_test TestAgainstBash | ported |  |
| inv:Run accounting: logs/his: rate_enabled | behaviour | history | session.Runner (round4) and session.Limits.Any | ported |  |
| inv:Run accounting: logs/his: detect_base_branch | behaviour | history | gitx tests | ported |  |
| inv:Docker wrappers: in_container | behaviour | exec | dockerx_test (TestRunArgsAgainstBash, TestWrappersAndVerifiedPull) | ported |  |
| inv:Docker wrappers: gh_c | behaviour | exec | dockerx_test (TestRunArgsAgainstBash, TestWrappersAndVerifiedPull) | ported |  |
| inv:Docker wrappers: git_pull_c | behaviour | exec | dockerx_test (TestRunArgsAgainstBash, TestWrappersAndVerifiedPull) | ported |  |
| inv:Docker wrappers: git_pull_verified | behaviour | exec | dockerx_test (TestRunArgsAgainstBash, TestWrappersAndVerifiedPull) | ported |  |
| inv:Git guard: write_git_guard | behaviour | secrets | gitx guard_test TestWriteGuardAgainstBash, TestGuardMatchesRunSh | ported |  |
| inv:Git guard: block | behaviour | secrets | - | not-moving | part of the guard script, which stays shell (it runs in containers) |
| inv:Image build: stamped, so: dockerfile_hash | behaviour | exec | dockerx_test TestImageHashes | ported |  |
| inv:Image build: stamped, so: image_dockerfile_hash | behaviour | exec | dockerx_test TestImageHashes | ported |  |
| inv:Selftest: verify a profi: selftest_env_file | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Selftest: verify a profi: selftest_env_get | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Selftest: verify a profi: selftest_one | behaviour | doctor | - | not-moving | stays in run-legacy.sh: doctor, selftest and build are ported by the optional doctor item, they are not part of the cutover |
| inv:Preflight: graph_sync | behaviour | doctor | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Preflight: graph_context | behaviour | doctor | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Preflight: graph_section | behaviour | doctor | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Preflight: stream_view | behaviour | doctor | engine/stream_test.go (compared with the jq programs of run.sh) | ported |  |
| inv:Preflight: session_tokens | behaviour | doctor | engine/stream_test.go (compared with the jq programs of run.sh) | ported |  |
| inv:Preflight: repeat_tail | behaviour | doctor | engine/stream_test.go (compared with the jq programs of run.sh) | ported |  |
| inv:Preflight: agent_watchdog | behaviour | doctor | session runner_test.go (watchdog checks, Once) | ported |  |
| inv:Preflight: stop_watchdog | behaviour | doctor | session runner_test.go (watchdog checks, Once) | ported |  |
| inv:Rate limits: rate_record | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: rate_prune | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: rate_wait_for | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: rate_wait_secs | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: clock_in | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: rate_hold | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: rate_gate | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: maybe_gate | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Rate limits: run_agent_once | behaviour | limits | session runner_test.go (watchdog checks, Once) | ported |  |
| inv:Transient provider error: session_transient_error | behaviour | limits | engine/stream_test.go (compared with the jq programs of run.sh) | ported |  |
| inv:Transient provider error: prompt_error_retry | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Transient provider error: run_agent | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Transient provider error: made_commits | behaviour | limits | gitx tests | ported |  |
| inv:Transient provider error: use_fallback_model | behaviour | limits | session tests (ratelimit_test.go) | ported |  |
| inv:Transient provider error: current_pr | behaviour | limits | ghx tests (wait, CI log, text) | ported |  |
| inv:Transient provider error: pr_labels | behaviour | limits | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: detail_value | behaviour | plan | plan details_test TestDetailHelpersAgainstBash | ported |  |
| inv:Per-item routing: strip_route_lines | behaviour | plan | plan details_test TestDetailHelpersAgainstBash | ported |  |
| inv:Per-item routing: engine_secrets | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: role_load | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: route_apply | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: route_restore | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: escalate_on | behaviour | plan | session tests (ratelimit_test.go) | ported |  |
| inv:Per-item routing: escalate_off | behaviour | plan | session tests (ratelimit_test.go) | ported |  |
| inv:Per-item routing: size_hold | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: risk_hold | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: pr_flag_phrase | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: ensure_automerge_label | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: pr_title_and_body | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: stop_for_flagged_pr | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: new_work_branch | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: tick_item_on_branch | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: prompt_nudge | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: nudge_uncommitted | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: restore_lockfile_drift | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: rebase_if_pr_merged | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: abandon_work_branch | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: keep_branch_and_return | behaviour | plan | gitx tests | ported |  |
| inv:Per-item routing: kill_run_containers | behaviour | plan | dockerx_test TestKillRunContainers | ported |  |
| inv:Per-item routing: on_interrupt | behaviour | plan | run.go signal handler; loop-test (interrupt scenarios) under LOOPTEST_IMPL=go | ported |  |
| inv:Per-item routing: task_banner | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: cleanup_exit | behaviour | plan | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Per-item routing: mergestate_hint | behaviour | plan | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: wait_for_merge | behaviour | plan | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: _clean_job_log | behaviour | plan | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: _ci_fail_log_once | behaviour | plan | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: ci_fail_log | behaviour | plan | ghx tests (wait, CI log, text) | ported |  |
| inv:Per-item routing: prompt_ci_fix | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: await_merge_and_autofix | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: prompt_conflict | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: sync_pr_branch | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: prompt_verify_fix | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: push_after_fix | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: verify_gate | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: prompt_item_verify_fix | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: item_verify_gate | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: prompt_host_verify_fix | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: host_verify_gate | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: prompt_pr_review | behaviour | plan | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Per-item routing: review_session | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: open_pr_from_bash | behaviour | plan | flow/pr_test.go | ported |  |
| inv:Per-item routing: show_plan_additions | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Per-item routing: show_new_skills | behaviour | plan | flow/gates_test.go, report | ported |  |
| inv:Prompt fragments: skill_load_line | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: learn_clause | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: discovery_clause | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: prompt_init | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: prompt_replan | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: branch_clause | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: prompt_item | behaviour | oneoff | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Prompt fragments: watch_issues | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Prompt fragments: prompt_lint | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Prompt fragments: do_lint_plan | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:Prompt fragments: do_replan | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Text from GitHub (issues: trusted_association | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: trusted_jq | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: review_feedback | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: remote_head | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: pr_comment_count | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: ensure_closes_issue | behaviour | github | ghx tests (wait, CI log, text) | ported |  |
| inv:Text from GitHub (issues: prompt_issue | behaviour | github | prompts_test.go (compared with the bash functions) | ported |  |
| inv:Text from GitHub (issues: prompt_review | behaviour | github | prompts_test.go (compared with the bash functions) | ported |  |
| inv:One-off flow shared by -: run_oneoff | behaviour | oneoff | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:One-off flow shared by -: prune_merged_branches | behaviour | oneoff | gitx tests | ported |  |
| inv:One-shot modes: keep_awake_start | behaviour | oneoff | run.go starts caffeinate; loop-test under LOOPTEST_IMPL=go | ported |  |
| inv:One-shot modes: lock_acquire | behaviour | oneoff | gitx tests | ported |  |
| inv:One-shot modes: lock_release | behaviour | oneoff | gitx tests | ported |  |
| inv:Plan loop: budget_reached | behaviour | loop | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Plan loop: watch_for_items | behaviour | loop | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |
| inv:Plan loop: resume_prepare | behaviour | loop | loop-test under LOOPTEST_IMPL=go; internal/loop | ported |  |

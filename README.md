# agentloop

A plan-driven autonomous development loop you install into any repository.
The agent reads `PLAN.md`, takes the next unfinished item, implements it inside
a Docker sandbox, runs the project's own tests, opens a pull request, and
stops. CI gates the merge; GitHub merges and releases. Then the loop takes the
next item — including items the agent discovered and added itself.

Three engines behind one flag: **OpenCode** (default) with free OpenRouter
models or NVIDIA NIM models, **Claude Code + Anthropic models** (`--engine claude`), or
**Codex CLI + OpenAI models** (`--engine codex`). Same plan, same contract,
same loop — see [the engine contract](docs/ENGINES.md).

```
              ./run.sh -n 5
                   │
        ┌──────────▼───────────┐
        │ the loop picks next  │   deterministic — the model never chooses
        │ "- [ ]" from PLAN.md │   what to work on; branch, tick and graph
        └──────────┬───────────┘   context are prepared before it starts
        ┌──────────▼───────────┐
        │ agent in Docker      │   loads skills · writes code · runs tests
        │ opencode|claude|codex│   appends discovered work · opens PR · stops
        └──────────┬───────────┘
        ┌──────────▼───────────┐
        │ GitHub               │   CI → auto-merge → release-please
        └──────────┬───────────┘
                   │  loop labels the PR, waits for the merge (red CI goes
                   ▼  back to the agent), audits the plan delta, repeats
```

## What the loop does for you

- **Deterministic work stays in the loop, never in the model.** Item selection, the work branch, the
  plan tick, the PR label, `Closes #N`, merge waiting, CI-log retrieval and
  plan accounting never depend on the model remembering a step.
- **It heals itself.** A red PR gets its failing CI log handed back to the
  agent (`--ci-retries`); a session that produced nothing switches to the next
  model (`--fallback-models`) — free endpoints churn. `--verify` runs your
  tests locally first (one fix session before CI, pushed by the loop if the
  model forgets); `--escalate-model` runs fix sessions on a stronger model;
  `--review` lets a second model check each PR; work that was committed but
  never turned into a PR is pushed and opened by the loop, flagged `blocked`.
  Every PR the loop labels gets a Conventional Commit title, so release-please
  counts the squash merge.
- **It respects free-tier quotas.** `--rpm/--rpd/--tpm/--tpd/--itpm/--otpm` (off
  by default) pause the session container just before a request would break a
  limit instead of failing with a 429. Every run ends with the task it was on
  (`stopped during TASK 3/5`) plus the exact `--resume` command for its kept
  work branch (`--resume all` carries on through the rest of the plan). Cached
  prompt tokens count toward the token limits. `--github-setup --add-check` /
  `--remove-check` / `--list-checks` change which checks gate auto-merge.
- **Sessions start oriented.** The knowledge graph's answer for the item is in
  the prompt before the model reads a file; indented item details reach the
  session as acceptance criteria; skills carry the playbooks.
- **It learns.** Sessions record what they worked out about your project as
  skills, so the next cold start does not rediscover it.
- **Safety is layered and engine-independent.** Docker, deny rules, a scoped
  token, branch protection — plus a git guard in every container that refuses
  force pushes, pushes to `main` and pushes carrying a secret, and a
  maintainers-only gate on text from GitHub issues and reviews.
- **It stays in bounds.** A PR that changes a file the host runs or trusts (`run.sh`,
  `Dockerfile.agent`, `.claude/*`, `.agentloop*`, …) is always held for a human;
  `HUMAN_PATHS` (migrations, auth, lockfiles, …) adds your own and an
  `approve: human` item line keeps a risky PR from auto-merging; `MAX_PR_LINES`
  holds an oversized one; `MAX_ITEM_TOKENS` ends a session that burns too many
  tokens and `LOOP_REPEAT` one that repeats the same call; `--continue-on-blocked`
  lets the run go on past a PR that waits for you.
- **It fits GitHub work.** `--issue 42` turns an issue into a PR that closes it;
  `--watch-issues LABEL` does that for every labelled issue from a maintainer;
  `--address-review 17` has the agent work through your review comments,
  including on plan PRs.
- **It is operable.** `--doctor` checks every precondition (models and free
  quota included), `--stats` shows per-model results, `--report` tells what
  the loop did (cost, retries, what waits for you), `--lint-plan` has a cheap
  model point out weak plan items before they cost a run, `--coverage SPEC.md`
  lists the spec ids no plan item or test mentions, `--save` keeps a setting,
  `--notify` pings you, `--stop` ends a run cleanly, `--max-cost` caps paid
  engines. On macOS an overnight run keeps the Mac awake (`caffeinate`), and
  `scripts/bench.sh` measures whether a change helped on a fixed plan.
- **It builds apps, not just services.** Platform profiles add Android
  (Kotlin, Compose) and Apple (Swift, SwiftUI for iOS and macOS): a matching
  image, quiet build wrappers, skills, a verify gate, and a throwaway macOS VM
  on your Mac for anything that needs Xcode. See
  [Mobile and desktop apps](#mobile-and-desktop-apps-android-ios-macos).

## Install into a project

```bash
cd your-project

# one-liner (public repo)
curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash

# pin a release
curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh \
  | bash -s -- --ref vX.Y.Z   # a release that ships binaries

# private repo / no curl: clone and run (works with your git credentials)
git clone https://github.com/yildirimarda/agentloop.git
agentloop/install.sh /path/to/your-project

# set models while installing
... | bash -s -- --model vendor/model --small-model vendor/cheap-model

# an Android or Apple app: also install a platform profile (see below)
agentloop/install.sh /path/to/your-app --profile android    # or: --profile apple
```

The installer copies the template, marks what's yours vs what's managed,
appends `.gitignore` entries, records the installed version in `.agentloop`,
and prints the remaining per-project steps (models, `AGENTS.md` project
reference, `ci.yml`, one `docker build` per machine, keychain, `setup-github.sh`).

Ten minutes from an empty repository to the first merged pull request:
**[docs/SETUP.md#quick-start-about-ten-minutes](docs/SETUP.md#quick-start-about-ten-minutes)**.
The full walkthrough with expected output at every step: **[docs/SETUP.md](docs/SETUP.md)**.

## Update a project later

```bash
curl -fsSL .../install.sh | bash -s -- --update --ref vX.Y.Z
```

Managed files (`run.sh`, `setup-github.sh`, `automerge.yml`) are refreshed in
place. Files you own (`PLAN.md`, `AGENTS.md`, `opencode.json`,
`Dockerfile.agent`, `release.yml`, the roles in `.agents/roles/` and the
`ci-proposals/agentloop-run.yml` proposal) are never overwritten — if the template
version changed, it lands next to yours as `<file>.agentloop-new` so you can
diff and adopt what you want. An existing `ci.yml` is never touched at all.
The installer also has `--check` (installed vs newest release, changes
nothing), `--uninstall` (removes only agentloop's managed files and stamp;
everything of yours stays), and `--only scripts,workflows,config,plan,claude,skills`
to install a subset into repos that already have parts of the setup.

## What gets installed

Three file classes — **nothing of yours is ever silently overwritten**:

| File | Class | Behaviour when the file already exists |
|---|---|---|
| `run.sh` | managed | A thin shim that starts the Go binary. Refreshed on `--update` if it's ours (`.agentloop` stamp). A foreign file with the same name is kept; ours lands as `.agentloop-new` with a warning |
| `.agentloop-bin/agentloop` | managed | The Go binary of the release, fetched and checked against its sha256 by `install.sh` (never committed: gitignored) |
| `setup-github.sh` | managed | Same |
| `.github/workflows/automerge.yml` | managed | Same |
| `.agents/skills/agentloop-*/SKILL.md` | managed | Same. Your own skills in `.agents/skills/` (and ones sessions record) are never touched |
| `.github/workflows/release.yml` | yours | Kept once installed — projects legitimately customize `release-type` (e.g. `simple` for tag-derived dynamic versions) |
| `CLAUDE.md` | **merged** | Your content stays; an `@AGENTS.md` import line is appended (once) |
| `.mcp.json` | **merged** | Your own MCP servers stay; an earlier release's `graphify` entry is removed (the agent image carries that server now, see below) |
| `.claude/settings.json` | **merged** | Our deny rules are unioned into yours; your allow/deny/other keys survive |
| `.agents/roles/*.md` (ten starter roles) | yours | Kept; edit them freely. A plan item picks one with `role: NAME` |
| `ci-proposals/agentloop-run.yml` | yours | A proposal to run the loop on a GitHub-hosted runner; never written into `.github/workflows/` (you apply it with `git mv`), and not brought back by `--update` once applied |
| `PLAN.md` | yours | Never touched, never even offered a `.agentloop-new` — your plan is authoritative |
| `AGENTS.md` | yours | Kept. If the *template* version changed since your install, the new one lands as `.agentloop-new` to diff |
| `opencode.json` | yours | Same |
| `Dockerfile.agent` | yours | Same |
| `.github/workflows/ci.yml` | ci | Installed only when the project has no CI. An existing pipeline is authoritative: kept untouched, no `.agentloop-new`, nothing to reconcile — `./run.sh --github-setup` auto-detects its check name from the runs on `main` |
| `profiles/NAME.env`, `scripts/*` and `.agents/skills/...` of a profile | managed (with `--profile`) | Refreshed on `--update`, removed by `--uninstall`; recorded in the `.agentloop` stamp, which also makes the profile active |
| a profile's `Dockerfile.agent` | yours | Replaces the default image on first install, then kept like any `Dockerfile.agent` |
| a profile's section in `AGENTS.md` | yours | Appended once between `agentloop-profile:NAME` markers, never again |
| `ci-proposals/ci.yml` (Android) | yours | A proposal, never written into `.github/workflows/`: you apply it with one `git mv` |

All merges are idempotent — running the installer twice adds nothing twice.

## Mobile and desktop apps (Android, iOS, macOS)

One product, two repositories: an Android repo and an Apple repo (iOS and macOS
share one), each with its own `PLAN.md`, both derived from one product spec
([template](docs/product-spec-template.md), [how to derive the plans](docs/SETUP.md#deriving-a-planmd-from-a-product-spec-android-and-apple)).
`run.sh` stays the same; a **profile** adapts it to the platform.

```bash
# once per Mac
colima start --vm-type vz --cpu 4 --memory 8 --disk 100      # no Rosetta needed
brew install cirruslabs/cli/tart                              # Apple profile only; keep 100 GB free

# once per app repository
gh repo create my-app-android --private --clone && cd my-app-android
/path/to/agentloop/install.sh . --profile android             # or --profile apple
./run.sh --selftest android      # image + sample build; apple: --selftest apple [--xcode]
./run.sh --doctor                # everything a run needs, checked
./run.sh --init -f brief.md      # brief.md: "read SPEC.md and write PLAN.md" (see the guide)
./run.sh -n 5
```

| | `android` | `apple` |
|---|---|---|
| Image | JDK 17, Android SDK, warm Gradle cache, native arm64 (a pinned arm64 `aapt2`; no Rosetta) | Swift 6.2.1 on Ubuntu, native arm64 |
| Verify gate (Docker) | `scripts/gradle-quiet.sh build` | `scripts/swift-quiet.sh test` |
| UI feedback | Robolectric + Roborazzi screenshot tests, no emulator | `scripts/tart-verify.sh`: a throwaway macOS VM (Tart) runs `xcodebuild` for the iOS simulator and macOS |
| Skills | `agentloop-android`, `agentloop-android-ui-tests` | `agentloop-ios`, `agentloop-macos` |
| CI | Linux-only proposal in `ci-proposals/ci.yml` | none: Xcode work is verified on your Mac |

The wrappers keep logs out of the model's context (first error plus the last 60
lines; the full log stays in `logs/`). The agent never runs Xcode or Tart: UI
code stays thin over a testable logic module, and is built on the host after
the session.

**Settings** (`.agentloop.local` — written for you by `--save KEY=VALUE` —, `--set KEY=VALUE` for one run, or a profile's defaults;
yours always win):

| Setting | Meaning |
|---|---|
| `PROFILE` | the profile (`--profile NAME`); an installed profile is picked up from the `.agentloop` stamp, `PROFILE=` switches it off |
| `IMAGE`, `PLATFORM`, `DOCKER_MEMORY`, `DOCKER_CPUS` | which image, and its platform and limits |
| `CACHE_VOLUMES` | per-project caches: `gradle`, `swiftpm` |
| `NEED_CMDS`, `NEED_DISK_GB` | host tools and free space `--doctor` demands |
| `TART_IMAGE`, `TART_CPUS`, `TART_MEMORY` | the macOS VM image (default `macos-tahoe-xcode`) and its size (MB) |
| `HOST_VERIFY_CMD` | a gate that runs **on your Mac** after the Docker gate is green |

`HOST_VERIFY_CMD` runs repository-controlled code on your machine, so it is yours
alone to set: only `.agentloop.local` or `--set` can, a committed profile cannot,
it is off by default, and only plan items reach it. Example for an Apple repo:
`HOST_VERIFY_CMD=scripts/tart-verify.sh -- xcodebuild -scheme App -destination 'platform=iOS Simulator,name=iPhone 17' test`.

`./run.sh --selftest NAME` verifies a profile on this machine (host tools, image
build, a sample project, the Tart VM; `--xcode` adds the Xcode build and UI
tests) and `--doctor` warns when it was never verified, when the Docker disk is
nearly full, or when Tart or its base image is missing. The base image is large
(83 GB on disk) and downloads on the first selftest.

**What a human does, once:** install Tart and give it disk, apply the CI proposal
(`git mv -f ci-proposals/ci.yml .github/workflows/ci.yml`: the agent may not edit
workflows), optionally create the `AUTOMERGE_TOKEN` secret (without it merges still work, but release-please does not run on bot merges), and decide on `HOST_VERIFY_CMD`.
Everything after that runs unattended. Private repos on GitHub Free have no
branch protection: [how the gate works there](docs/SETUP.md#private-repositories-on-github-free).
The checklist of every manual step: [Manual verification](docs/SETUP.md#manual-verification-one-time-per-machine).
Writing a profile for another platform: [Writing a profile](docs/SETUP.md#writing-a-profile).

## Host-independent by design

Every GitHub interaction — the agent's pushes and PRs, the loop's merge
polling, even one-time repo setup (`./run.sh --github-setup`) — runs **inside
the container**, authenticated by repo-scoped tokens. The host machine needs
Docker and git, but no `gh` login and no GitHub credentials. Handy when you
juggle work and personal GitHub accounts on one machine: the loop can't pick
the wrong one, because it never touches either.

### Which hosts and which platforms

The loop is one static Go binary (fetched and verified by `install.sh`; there is no bash fallback: the frozen original lives only in `tests/oracle/` as a test reference) plus Docker, so the host only has to provide Docker and git (the installer itself needs bash, curl and python3).

| Host | Status |
|---|---|
| macOS | Primary. Everything is verified here (the loop, both profiles, Tart). |
| Linux | The whole loop is tested on Ubuntu in CI (`tests/loop-test.sh` stubs only Docker, gh and the engine; git and `run.sh` are real). Real runs use the same Docker image; the author has not run a long session on a Linux desktop. |
| Windows | Use **WSL2** with Docker (Docker Desktop's WSL integration, or Docker Engine inside WSL) and keep the project inside the WSL filesystem, not under `/mnt/c`. WSL2 is Linux, so it should behave like the Linux row, but it is **untested**. Native Windows (PowerShell, cmd, Git Bash) is not supported: `run.sh` is bash and the container mounts POSIX paths. |

No machine of your own, or one that sleeps? `ci-proposals/agentloop-run.yml` is a
proposal for running the loop on a GitHub-hosted runner (you apply it with `git mv`;
[guide](docs/SETUP.md#running-the-loop-on-a-github-hosted-runner)).

Secrets: the macOS keychain is tried first; everywhere else every secret comes
from an environment variable ([how](docs/SETUP.md#error-secret-x-not-found)).
The only other host-specific parts are the optional `--notify` banner (macOS)
and the Apple profile's Tart VMs (Apple silicon).

What you can build depends on where the platform's toolchain can run:

| Target | Needs | From Linux / WSL / Windows |
|---|---|---|
| Android (Kotlin, Compose) | Linux container only (Gradle, Robolectric, Roborazzi) | Yes, fully. The image is arm64 or x86-64, whichever the host is. x86-64 hosts are untested. |
| Anything else in a container (web, Python, Spark, Terraform) | Linux container | Yes |
| iOS and macOS apps | Xcode, which only runs on macOS (Apple's licence: Apple hardware) | The agent still writes code and SwiftPM logic tests in the Linux image (the Swift image is arm64 only today). `xcodebuild` and simulator tests need a Mac: your own, or a remote one. A remote-Mac verify backend is not built yet, see [PLAN.md](PLAN.md) (Discovered). |
| Windows apps | A Windows host step | Not implemented ([sketch](docs/SETUP.md#the-windows-profile-not-implemented)) |

## Optional per-item lines

Under any `PLAN.md` item, indented `- key: value` lines can steer that item
alone; items without them run exactly as before:

- `engine:` and `model:` route the item to another engine or model.
- `role: NAME` loads `.agents/roles/NAME.md` (ten starter roles: developer,
  tester, analyst, reviewer, security, debugger, refactorer, docs, architect,
  devops; a role file may start with `model: ID`).
- `verify: COMMAND` is a check that proves this one item, run in the container
  after the project gate; one fix session, and red means the PR is `blocked`.
- `approve: human` keeps this item's PR from auto-merging (not labelled
  `automated`, a comment says why); the setting `HUMAN_PATHS` does the same by
  file path for every item.
- `depends: TEXT` holds the item back while another open item contains TEXT;
  meant for `--continue-on-blocked`, which keeps the run going past a PR that
  waits for you.

Details in [docs/SETUP.md](docs/SETUP.md#optional-lines-under-a-plan-item).

## Design in one paragraph

Everything deterministic lives in the loop (Go) or GitHub; the model only writes code
and notices what else the project needs. Selection is deterministic (the loop
reads the first unchecked item), discovery is delegated (the agent may append
up to 3 items per session, append-only, with a growth cap), verification is
repo state (`git log`, PR existence, checkbox delta — never the model's word),
and safety is layered (Docker boundary, permission deny rules, scoped
fine-grained PAT, branch protection — none of which relies on the model
behaving). Graphify gives the agent a knowledge graph of the codebase over
MCP, so it queries relationships instead of reading whole files, which is what
makes free-tier token budgets workable.

## Skills: playbooks on demand, memory across sessions

Situational know-how — fixing a red CI run, resolving a `PLAN.md` conflict,
proposing CI changes, writing items, testing without flakes — ships as
[Agent Skills](https://agentskills.io) in `.agents/skills/`, so `AGENTS.md`
(re-sent on every step, and the prompt-cache prefix) stays lean. All three
engines see the same skills: OpenCode and Codex natively, Claude Code through
a read-only mount. Prompts name the skill a session needs, so loading never
depends on the model choosing to. And sessions may record what they learned
about your project as new skills — every session starts cold, but recorded
procedures carry forward. `./run.sh --skills` lists and validates them.

## Repository layout

```
install.sh          the installer (local and remote mode; fetches the Go binary)
cmd/, internal/     the loop itself, in Go (layout and rules: docs/GO-MIGRATION.md)
scripts/go.sh       Go through Docker: test, build, fmt (no Go on your machine)
scripts/            also inventory.sh, parity.sh, gen-prompts.sh (the generated docs/INVENTORY.md, docs/PARITY.md and the prompt templates)
ci-proposals/       CI changes proposed as files for a human to apply (git mv)
template/           everything that lands in a target project (run.sh is a shim)
template/profiles/  platform profiles (android, apple): image, defaults, scripts,
                    skills, AGENTS.md section, selftest samples
docs/SETUP.md       full walkthrough: phases 0-8, troubleshooting, reference,
                    private repos, manual verification, writing a profile
docs/KNOWN-GAPS.md (what was not verified or not done), docs/GO-MIGRATION.md, docs/PARITY.md, docs/INVENTORY.md   the Go port: rules and layout, the parity checklist, the generated inventory
docs/ENGINES.md     the engine contract — what a third engine must satisfy
docs/product-spec-template.md   the spec both platform repos copy
tests/              installer tests + the end-to-end loop test (stubbed
                    docker/gh/engine, real git) — both run in CI;
                    tests/oracle/ the frozen bash loop the Go port was checked against
tests/parity/       the differential harness that compared the Go loop with the bash loop
tests/bench/        the benchmark fixture (the plan of the first real run) and
scripts/bench.sh    the script that runs it and prints a result table (needs a
                    key and an empty GitHub repo; never runs in CI)
PLAN.md             this repo's own roadmap — agentloop develops itself
version.txt         current version (managed by release-please)
```

Releases are cut by release-please from conventional commits; install with
`--ref vX.Y.Z` to pin one.

## Roadmap

See [PLAN.md](PLAN.md) — this repo develops itself with its own loop:
`./install.sh . --update && ./run.sh`. What the milestones added so far: the
three engines, skills, rate limits and free-tier operation (1 to 7); the platform
profiles for Android and Apple, `--selftest`, the host verify gate and Tart-based
Xcode builds, with the finding that the Android emulator cannot run in the arm64
Linux image (8 to 11); and, after the first two real end-to-end runs, the
per-item `verify:`, `role:`, `approve:` and `depends:` lines, `--report`,
`--lint-plan`, `--coverage`, `--save`, `--watch-issues`, the risk policy, size
and token guards, escalation, the loop detector, the benchmark and a cloud-run
proposal (12 to 15; the findings are in
[Recorded results](docs/SETUP.md#recorded-results)); and the move of the whole host
loop from bash to Go, one static binary per platform (16, see
[docs/GO-MIGRATION.md](docs/GO-MIGRATION.md)). Still open, all optional: a
fourth engine, validating Codex end to end, a remote-Mac verify script, a
multi-architecture Swift image, and verifying the loop on Linux and WSL2.

## License

MIT — see [LICENSE](LICENSE).

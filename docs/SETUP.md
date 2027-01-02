# Autonomous development loop

The agent reads `PLAN.md`, takes the next unfinished item, implements it, records
any new work it discovered, opens a pull request, and stops. GitHub merges it.
Then the loop takes the next item.

You write the plan once — or have the agent draft it — then run `./run.sh`.

```
                        ./run.sh -n 5
                             │
        ┌────────────────────▼─────────────────────┐
        │  take first "- [ ]" item + its details,  │  ← the loop, deterministic
        │  ask the knowledge graph where to start, │
        │  create the work branch, tick the item   │
        └────────────────────┬─────────────────────┘
                             │
        ┌────────────────────▼─────────────────────┐
        │  AGENT (in container)                    │
        │  load skills → write code → test → fix   │
        │  → append work it discovered             │
        │  → record what it learned (skills)       │
        │  → push → open PR → stop                 │
        └────────────────────┬─────────────────────┘
                             │
        ┌────────────────────▼─────────────────────┐
        │  GITHUB — no AI involved                 │
        │  CI → auto-merge → release-please        │
        └────────────────────┬─────────────────────┘
                             │
        ┌────────────────────▼─────────────────────┐
        │  loop labels the PR, waits for the merge │  ← the loop
        │  (red CI → failing log back to agent),   │
        │  reports plan growth + new skills        │
        └────────────────────┬─────────────────────┘
                             │
                          repeat
```

## Quick start (about ten minutes)

> Until the first release that ships binaries is published (see "The Go binary"), `install.sh` installs the latest release, which still has the bash loop. Build the binary from a clone instead: `scripts/go.sh build`, then `install.sh . --binary dist/agentloop`.

From an empty repository to the first merged pull request. This page is the
short path; Phases 0 to 8 below are the reference, with the expected output of
every step. You need Docker (on a Mac: Docker Desktop, or `colima start --vm-type vz --cpu 4 --memory 8 --disk 60`),
git, and an account with a model provider.

1. **A repository with a `main` branch** (private is fine):
   `gh repo create my-app --private --clone && cd my-app && git commit --allow-empty -m "chore: init" && git push -u origin main`
2. **Install the loop** (needs bash, curl and python3; running the loop needs Docker and git):
   `curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash`
   (or `agentloop/install.sh /path/to/my-app` from a clone).
3. **Tell it your project.** Fill the *Project reference* at the bottom of `AGENTS.md`
   (the test and lint commands), keep the `ci` job of `.github/workflows/ci.yml` green for
   your stack, and set the model: `./run.sh --save MODEL=openrouter/vendor/model`
   (`--save` writes `.agentloop.local`; `--set` would only apply to one run).
4. **Build the agent image once per machine:** `./run.sh --build`.
5. **One keychain entry per secret** (on Linux or in CI use the environment variables
   in the table under "Error: secret X not found"):
   `security add-generic-password -s openrouter -a "$USER" -w 'sk-or-...'`, the same with
   `-s gh-agent` (a fine-grained token: Contents and Pull requests read and write, Actions read-only,
   limited to this repository) and `-s gh-admin` (used once, by the next step).
6. **Publish the setup and lock down GitHub:** `git add -A && git commit -m "chore: install agentloop" && git push`,
   wait for `ci` to go green on `main`, then `./run.sh --github-setup` (labels and auto-merge;
   on a private repository of a free account GitHub refuses branch protection and the loop
   watches CI itself, which is fine). Also tick *Allow GitHub Actions to create and approve pull requests*
   under Settings, Actions, General, or release-please cannot open its release PR.
7. **A plan:** write `PLAN.md` items (one self-contained, testable step each, details indented under it)
   or let the agent draft it with `./run.sh --init "what the app should do"` and merge the plan PR.
   `./run.sh --lint-plan` points out items that are too vague or too big.
8. **Check, then run:** `./run.sh --doctor` should end with "ready to run". Then `./run.sh`
   does the first item, and `./run.sh -n 5` the next five. `./run.sh --report` says what happened
   and what waits for you.

If something stops, the message says what to do; "Every stop message and what to do" below lists them all.

**Contents**

- [Quick start (about ten minutes)](#quick-start-about-ten-minutes)
- [Who decides what](#who-decides-what)
- [Files](#files)
- **Installation**
  - [Phase 0 — Machine prerequisites](#phase-0--machine-prerequisites)
  - [Phase 1 — CI baseline on main](#phase-1--ci-baseline-on-main)
  - [Phase 2 — The rest of the config, still on main](#phase-2--the-rest-of-the-config-still-on-main)
  - [Phase 3 — Build and verify the container](#phase-3--build-and-verify-the-container)
  - [Phase 4 — Lock down GitHub](#phase-4--lock-down-github)
  - [Phase 5 — Get a plan](#phase-5--get-a-plan)
  - [Phase 6 — One run, watched closely](#phase-6--one-run-watched-closely)
  - [Phase 7 — Let it loop](#phase-7--let-it-loop)
  - [Phase 8 — Ongoing rhythm](#phase-8--ongoing-rhythm)
- **Reference**
  - [Commands and flags](#commands-and-flags)
  - [The Go binary](#the-go-binary)
  - [Keeping the loop alive on a long-running host](#keeping-the-loop-alive-on-a-long-running-host)
  - [Recurring maintenance: scheduled one-off tasks](#recurring-maintenance-scheduled-one-off-tasks)
  - [Running the loop on a GitHub-hosted runner](#running-the-loop-on-a-github-hosted-runner)
  - [Optional second engine: paid Claude Code](#optional-second-engine-paid-claude-code)
  - [How the loop stays honest](#how-the-loop-stays-honest)
  - [Graphify: why token usage stays low](#graphify-why-token-usage-stays-low)
  - [Skills](#skills)
  - [Why Docker means less configuration](#why-docker-means-less-configuration)
  - [Division of responsibility](#division-of-responsibility)
  - [Token and context budget](#token-and-context-budget)
  - [How releases work](#how-releases-work)
  - [Private repositories on GitHub Free](#private-repositories-on-github-free)
  - [Manual verification (one-time, per machine)](#manual-verification-one-time-per-machine)
  - [Recorded results](#recorded-results)
  - [Measuring a change: the benchmark](#measuring-a-change-the-benchmark)
  - [One command: `--selftest`](#one-command---selftest)
  - [Deriving a PLAN.md from a product spec (Android and Apple)](#deriving-a-planmd-from-a-product-spec-android-and-apple)
  - [Writing a profile](#writing-a-profile)
  - [Notes](#notes)
  - [Every stop message and what to do](#every-stop-message-and-what-to-do)
  - [Quick reference](#quick-reference)
  - [Later: reuse the same image in CI](#later-reuse-the-same-image-in-ci)
  - [References](#references)

---

## Who decides what

The design decision everything else follows from.

| Decision | Made by | Why |
|---|---|---|
| **Which item to work on now** | the loop (Go) | Greps the first `- [ ]` and puts that exact text in the prompt. The agent can't drift onto something else, redo finished work, or skip ahead. |
| **What the project needs** | the agent | It appends discovered work to `PLAN.md` as it goes — up to 3 items per session, append-only. This is where it earns its keep. |
| **Whether work is done** | the loop + CI | Verified against `git log`, `gh pr view`, and the checkbox delta. Never the model's word for it. |
| **Whether the plan is sane** | you | `--init` and `--replan` PRs are labelled `plan` and deliberately excluded from auto-merge. |

The agent absolutely decides *what to build* — it just doesn't decide *what to
build right now*. Selection stays deterministic; discovery is delegated.

The reason to split them: picking the wrong item is a silent failure you notice
three PRs later, and unwinding is expensive. A bad discovered item is one line
you delete. The risks are asymmetric, so the two decisions live in different
places.

Two guardrails keep discovery from running away:

- **Append-only.** The agent may tick its own box and add items at the end of a
  milestone or under `## Discovered`. It may not delete, reorder, reword, or
  touch anything above its current item. Only `--replan` may restructure.
- **Growth cap.** the loop computes how many items were added each iteration
  from the done/remaining deltas, prints them, and aborts if the plan grows by
  more than `--max-growth` (default 10) in one run. A plan growing faster than
  it shrinks means the items are too broad or the model is padding — you want to
  know immediately, not after 40 PRs.

---

## The Go binary

The host loop is a Go program ([GO-MIGRATION.md](GO-MIGRATION.md)). `install.sh`
fetches the binary that belongs to the release you install, verifies it, and keeps it in
`.agentloop-bin/agentloop` (gitignored). `AGENTLOOP_BIN=PATH ./run.sh ...` runs another binary instead (for example a local `dist/agentloop`):

- the files are `agentloop-<os>-<arch>` for darwin and linux, arm64 and amd64, with `sha256sums.txt`, attached to each
  release by `.github/workflows/release-binaries.yml` when the release is published. A release that release-please
  creates with the default `GITHUB_TOKEN` does not fire that event (GitHub's recursion guard), so `release.yml`
  starts `release-binaries.yml` itself by `workflow_dispatch` (it declares the `actions: write` permission for that).
  If a run was missed, re-publish the release by hand or run `gh workflow run release-binaries.yml -f tag=vX.Y.Z`. Until the
  assets exist, `install.sh` prints "Go binary: none for OS/ARCH in release TAG" and `run.sh` refuses to start;
- `install.sh` checks the hash **before it writes anything** into your project: a mismatch aborts the install;
- no binary for your platform or release is not an error for the installer, but `run.sh` then stops and says how to get one;
- the download is https only (also on a redirect). `AGENTLOOP_BIN_BASE_URL` points it at a mirror instead of the
  release page (the installer says so); it is for mirrors and tests, not needed normally;
- a clone that is not at a release tag gets that release's binary, which can be older than the clone's template;
  the installer says so, and `scripts/go.sh build` plus `--binary dist/agentloop` uses the clone's own code;
- `--no-binary` skips it, `--binary PATH` installs a binary you built (`scripts/go.sh build` makes
  `dist/agentloop` through Docker, no Go on your machine needed).

The binary is the loop: `run.sh` is a small shim that starts it. Without a binary `run.sh` stops and says how to get one
(`curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash -s -- --update`, or `/path/to/agentloop/install.sh . --update` from a clone). To go back to an older release install its tag: `install.sh . --update --ref vX.Y.Z`.

To check a download by hand:

```bash
cd .agentloop-bin && shasum -a 256 agentloop     # compare with sha256sums.txt of the release
gh attestation verify agentloop --repo yildirimarda/agentloop   # the build provenance
```

## Files

```
repo/
├── PLAN.md                        the agent's queue and notebook
├── AGENTS.md                      the workflow contract (every engine)
├── .agents/skills/                on-demand playbooks: agentloop-* (managed)
│                                  plus your own / ones sessions recorded
├── .agents/roles/                 ten starter roles for the per-item role: line (yours)
├── ci-proposals/agentloop-run.yml a proposal to run the loop on a GitHub runner (yours)
├── .agentloop.local               per-machine settings, gitignored (written by --save; created empty by a run)
├── CLAUDE.md                      one-line import of AGENTS.md for Claude Code
├── opencode.json                  OpenCode: permissions, guardrails, Graphify MCP
├── .claude/settings.json          Claude Code: the same deny guardrails
├── .mcp.json                      your own Claude Code MCP servers (Graphify lives in the agent image)
├── .agentloop-bin/agentloop       the Go loop (gitignored, fetched and verified by install.sh)
├── Dockerfile.agent               the agent's container (all three engines inside)
├── run.sh                         the single entry point (--engine picks one)
├── setup-github.sh                one-time GitHub configuration
├── profiles/NAME.env              platform profile defaults (installed with --profile NAME)
├── ci-proposals/                  CI changes proposed as files, applied by a human (git mv)
├── .agentloop                     version stamp written by the installer
└── .github/workflows/
    ├── ci.yml                     lint + tests, the required status check
    ├── automerge.yml              merges green "automated" PRs
    └── release.yml                release-please
```

---

# Installation

Step by step into a real repository. Every step has an expected output and what
to do when it doesn't appear.

Total time: about 90 minutes, roughly half of it waiting on a Docker build and a
CI run. You can stop after any phase and pick up later. In a hurry, the
[quick start](#quick-start-about-ten-minutes) at the top is the short path.

Conventions: `$` lines are what you type, everything else is what you should see.
Version numbers in expected output are illustrative — yours will differ.

---

## Phase 0 — Machine prerequisites

Once per machine, not per project. Skip anything you already have.

### 0.1 Install the tools

```
$ brew install colima docker gh jq
```

What each is for:

| Tool | Why |
|---|---|
| `colima` | Runs the Linux VM that Docker needs on macOS. Lighter than Docker Desktop and no licence questions. |
| `docker` | The CLI only. `colima` provides the engine. |
| `gh` | **Optional.** The loop never uses host gh — every GitHub call (agent pushes, PR polling, even repo setup via `--github-setup`) runs inside the container with a keychain token. Host gh is only a convenience for one-off commands like `gh pr list`. |
| `jq` | Only for you: reading the transcripts in `logs/` by hand. The loop does not need it (the image has its own). |

If you already run **Docker Desktop**, skip `colima` entirely — everything else
works unchanged. Just make sure Desktop is running before Phase 3.

### 0.2 Start the VM

```
$ colima start --vm-type vz --cpu 4 --memory 8 --disk 60
```

Sizing: 4 CPU / 8 GB is comfortable for a test suite plus a local Spark job. Drop
to `--cpu 2 --memory 4` on a small machine — builds get slower but nothing fails.
`--disk 60` is generous; the image plus caches lands around 4-6 GB.

First start takes a minute or two while it downloads the VM image.

**Verify**

```
$ docker info | head -3
Client: Docker Engine - Community
 Version:    27.x.x
 Context:    colima
```

The `Context: colima` line confirms the CLI is talking to the right engine.

### 0.3 Authenticate gh (optional)

Skip this if you don't want gh on the host — nothing in the loop needs it. If
you do want it for convenience commands:

```
$ gh auth login
```

Answer: **GitHub.com** → **HTTPS** → **Login with a web browser** (or paste a
token if your browser is logged into a different GitHub account).

Note that pushing workflow files with your own `git push` (Phase 1) needs your
personal PAT to include the `workflow` scope.

### 0.4 OpenRouter account and credit

1. Sign up at `openrouter.ai`.
2. **Add $10 of credit.** This is not optional for this setup. Accounts under $10
   are capped at **50 free-model requests per day**; at $10 or more the cap
   becomes **1,000/day**, permanently. One agent task costs roughly 20-60
   requests, so 50/day means about one task per day. You don't spend the $10 —
   free models stay free. You're buying the higher ceiling.
3. Create an API key at `openrouter.ai/settings/keys`. It starts with
   `sk-or-v1-`.

The 20 requests/minute ceiling applies regardless of credit. That's fine here
because the loop is serial by design.

### 0.5 Store the key in the macOS keychain

Don't put it in `.zshrc` — that file ends up in dotfile repos and pasted gists.

```
$ security add-generic-password -s openrouter -a "$USER" -w 'sk-or-v1-...'
```

**Verify**

```
$ security find-generic-password -s openrouter -w | head -c 12
sk-or-v1-abc
```

**Optional — NVIDIA NIM** (instead of, or besides, OpenRouter)

```
$ security add-generic-password -s nvidia -a "$USER" -w 'nvapi-...'
```

Then declare the `nvidia-nim` provider in `opencode.json` and select a model
with `-m nvidia-nim/<model>` — see `docs/ENGINES.md`.

### Phase 0 troubleshooting

| Symptom | Cause and fix |
|---|---|
| `colima start` fails on disk | Not enough free space. Retry with `--disk 30`. |
| `docker info` says `Cannot connect to the Docker daemon` | VM isn't up. `colima status`, then `colima start`. |
| `docker info` shows `Context: default` with Desktop not running | `docker context use colima` |
| `gh auth status` shows no `workflow` scope | `gh auth refresh -s workflow` |
| `security: SecKeychainSearch... not found` | The entry name must match exactly: `-s openrouter`. |

---

## Phase 1 — CI baseline on main

**Project already has CI?** Then this phase is just: confirm the *latest
existing* run on `main` is green (Actions tab — this predates agentloop, since
you haven't pushed anything yet). The installer never touches an existing
`ci.yml` (it's authoritative), and `--github-setup` auto-detects your
pipeline's check name from the runs on main — no renaming, no merging. If main
is red, fix that first; then skip straight to Phase 2 and run the installer
there (the install command below is repeated at 2.1).

For projects without CI: install **only** `ci.yml` first and get it green
before anything else touches this repo.

### 1.1 Install the files, commit only ci.yml

**Starting a brand-new project?** Create the repo first — everything below
assumes a repo with a `main` branch on GitHub:

```
$ gh repo create my-project --private --clone && cd my-project
$ git commit --allow-empty -m "chore: init" && git push -u origin main
```

Then install agentloop (this copies ALL the files at once — the phasing below
is about what you *commit* first, not what you copy):

```
$ cd /path/to/your/repo
$ curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash
    # or, from a local clone (works for private repos):
$ /path/to/agentloop/install.sh .
    # pin a release:  ... | bash -s -- --ref vX.Y.Z
```

Stage and push **only** `ci.yml` for now — you want a green CI baseline before
anything else lands:

### 1.2 Make it match your project

Open `.github/workflows/ci.yml`. The template assumes Python with `uv`, `ruff`
and `pytest`. **The job must stay named `ci`** — Phase 4 registers that exact
string as the required status check. Everything else is yours to change.

**If you use uv + ruff + pytest**, no changes needed.

**If you use Poetry:**

```yaml
      - uses: actions/setup-python@v5
        with:
          python-version: '3.12'
      - run: pipx install poetry
      - run: poetry install --with dev
      - run: poetry run ruff check .
      - run: poetry run pytest -q
```

**If you use npm:**

```yaml
      - uses: actions/setup-node@v4
        with:
          node-version: '22'
          cache: npm
      - run: npm ci
      - run: npm run lint
      - run: npm test
```

Delete the steps you don't need. The Terraform block is already conditional — it
only runs if the repo contains `.tf` files, so you can leave it. If you need Java
or Spark in CI, uncomment the `setup-java` step at the bottom.

### 1.3 Push it

```
$ git add .github/workflows/ci.yml
$ git commit -m "ci: add lint and test workflow"
$ git push
$ gh run watch
```

`gh run watch` follows the run live:

```
✓ main ci · 12345678901
Triggered via push about 10 seconds ago

JOBS
✓ ci in 47s (ID 98765432101)
  ✓ Set up job
  ✓ Run actions/checkout@v4
  ✓ Install dependencies
  ✓ Lint
  ✓ Tests
  ✓ Complete job

✓ Run ci (12345678901) completed with 'success'
```

**Verify:** the last line says `completed with 'success'`.

**Brand-new empty repo?** The python steps detect that there's no
`pyproject.toml` yet and skip themselves, so the job is green by design. Real
checks kick in automatically once the `--init` PR lands the scaffolding.

### 1.4 Why this phase exists

If your existing code doesn't pass its own lint and tests, you need to know
**now**, before an agent is involved. Otherwise every agent PR comes back red and
you cannot tell whether the agent broke something or the repo was already broken.
That's the single most annoying state to debug in this whole setup, and it's
entirely avoidable by spending twenty minutes here.

### Phase 1 troubleshooting

| Symptom | Fix |
|---|---|
| Lint fails on hundreds of legacy files | Either fix them now (`ruff check --fix .` then commit) or delete the lint step for now and add it back later. Do not leave CI red. |
| `ruff format --check` fails everywhere | Run `ruff format .`, commit the churn as `style: apply formatter`, then CI passes. |
| Tests fail | Fix them, mark genuinely broken ones `@pytest.mark.skip` **with a reason**, or narrow the test path. Note: `AGENTS.md` forbids the *agent* from skipping tests. You're allowed to, once, to establish a baseline. |
| `uv sync` fails: no lockfile | `uv lock` locally, commit `uv.lock`. |
| `refusing to allow an OAuth App to create or update workflow` | Missing `workflow` scope: `gh auth refresh -s workflow` |
| Nothing triggers | Check the `on:` block matches your branch name (`main` vs `master`). |

---

## Phase 2 — The rest of the config, still on main

### 2.1 Commit the rest

**Skipped Phase 1's install because you already have CI?** Run the installer
now — same command:

```
$ curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash
```

**Already had some of these files?** The installer never clobbers: an existing
`CLAUDE.md` gets an appended `@AGENTS.md` import (your content stays),
`.mcp.json` keeps your servers (an earlier release's graphify entry is removed),
`.claude/settings.json` gets our deny rules unioned into yours, and an existing
`PLAN.md`/`AGENTS.md` is kept as-is. Any real name collision (say you already
had a `run.sh`) keeps your file and saves ours as `<file>.agentloop-new` with a
warning — diff and merge those before continuing.

The installer already copied everything, made the scripts executable, appended
`.gitignore` entries (`.agentloop.local` for your per-machine settings, `.agentloop-bin/` for the Go binary, `logs/` for run transcripts, `graphify-out/` for the
regenerated knowledge graph, `.opencode/` for session state, `*.agentloop-new`
for update artifacts) and wrote a `.agentloop` version stamp. Nothing left to
copy — just commit it after the two edits below (2.2 and 2.3).

**Why straight to `main` rather than a PR:** `automerge.yml` isn't live yet and
the `automated` label doesn't exist yet, so a PR would just be you reviewing
yourself and merging by hand. These are infrastructure files, not features.

### 2.2 Choose a model

1. Go to `openrouter.ai/collections/tool-calling-models`. This filter matters —
   **a model without tool calling is completely useless here.** It can't run your
   tests, can't use git, can't query the graph.
2. Narrow to free models.
3. Note the model ID. It looks like `vendor/model-name`. In `opencode.json` you
   prefix it with the provider: `openrouter/vendor/model-name`.

Open `opencode.json` and replace both placeholders:

```json
  "model": "openrouter/vendor/some-capable-model",
  "small_model": "openrouter/vendor/some-cheap-model",
```

`small_model` only handles titles and summaries — put the cheapest thing there.

**Optional but recommended:** confirm the model responds at all before you build
a container around it.

```
$ curl -s https://openrouter.ai/api/v1/chat/completions \
  -H "Authorization: Bearer $(security find-generic-password -s openrouter -w)" \
  -H "Content-Type: application/json" \
  -d '{"model":"vendor/some-capable-model","messages":[{"role":"user","content":"say ok"}]}' \
  | jq -r '.choices[0].message.content // .error.message'
ok
```

If you get an error message instead of `ok`, the model ID is wrong or that model
isn't available to you. Fix it now — much easier to debug here than through two
layers of container.

### 2.3 Fill in the project reference

Open `AGENTS.md`, scroll to **Project reference** at the bottom, and put in your
real commands. This is the single most impactful edit in the file: if these are
wrong, the agent runs the wrong command every session and burns turns finding
out.

A filled-in example:

```markdown
## Project reference

- Tests:        `uv run pytest -q`
- Lint:         `uv run ruff check .`
- Format:       `uv run ruff format .`
- Dependencies: `uv sync` / `uv add <package>`
- Source:       `src/billing_loader/`
- Tests dir:    `tests/`
- Entry point:  `uv run billing-loader --help`
- Migrations:   `uv run alembic upgrade head`
- Local DB:     `docker compose up -d postgres` (port 5433)
```

Add anything project-specific the agent would otherwise have to guess. Keep it
short — this text goes into every single prompt.

### 2.4 One web setting, THEN commit

The files you're about to push include `release.yml`, which runs on every push
to `main` and opens pull requests. GitHub blocks that by default, so its very
first run fails with *"GitHub Actions is not permitted to create or approve
pull requests"* unless you flip this setting first:

Repo → **Settings → Actions → General → Workflow permissions**:

- Select **Read and write permissions**
- Check **Allow GitHub Actions to create and approve pull requests**
- Save

(`automerge.yml` needs the same setting — one visit covers both.)

Now commit and push:

```
$ git add -A
$ git commit -m "chore: add autonomous agent setup"
$ git push
```

**Verify**

```
$ python3 -c "import json;json.load(open('opencode.json'))" && echo json-ok
json-ok
$ grep -c CHANGE_ME opencode.json
0
$ ls run.sh setup-github.sh PLAN.md AGENTS.md Dockerfile.agent
AGENTS.md         Dockerfile.agent  PLAN.md           run.sh            setup-github.sh
$ test -x run.sh && echo executable
executable
```

`grep -c CHANGE_ME` must print `0`. If it prints `2`, you skipped 2.2.

### Phase 2 troubleshooting

| Symptom | Fix |
|---|---|
| `json.load` raises | Trailing comma or smart quotes in `opencode.json`. The error names the line. |
| `curl` returns `No endpoints found` | Model ID wrong, or that model has no free endpoint any more. Free listings churn; pick another. |
| `curl` returns `No auth credentials found` | Keychain entry missing or misnamed. Re-check 0.5. |
| `./run.sh: Permission denied` | You skipped `chmod +x`. |

---

## Phase 3 — Build and verify the container

### 3.1 Build

```
$ ./run.sh --build
```

That is `docker build -t agent -f Dockerfile.agent .` plus a label holding
the hash of `Dockerfile.agent` — every run compares it and warns when the image
is older than the Dockerfile (a forgotten rebuild otherwise fails in confusing
ways mid-run). Plain `docker build` still works; you just lose that warning.

First build: 3-8 minutes depending on your connection. Later builds are mostly
cached unless you edit an early layer.

The image is reproducible on purpose: the Ubuntu base is pinned by digest, and the agent CLIs (opencode,
Claude Code, codex), graphify, headroom, uv and Terraform are pinned by version at the top of
`Dockerfile.agent` (`ARG OPENCODE_VERSION=...`, Terraform also by checksum). To move one forward, change the
`ARG` (or pass `docker build --build-arg CLAUDE_CODE_VERSION=...`), rebuild, and run `./run.sh --selftest` and
`--doctor`. Engines change quickly; a stale pin can lose support for a new model, which is the price of a build
that does not drift.

You should end with:

```
 => exporting to image
 => => naming to docker.io/library/agent
```

### 3.2 Smoke-test the tools

```
$ docker run --rm agent bash -lc '
  git --version && gh --version && uv --version &&
  terraform version && java -version && opencode --version &&
  claude --version && graphify --help >/dev/null && echo GRAPHIFY-OK'
```

Expected shape:

```
git version 2.43.0
gh version 2.x.x (2026-xx-xx)
uv 0.x.x
Terraform v1.9.8
on linux_arm64
openjdk version "17.0.x"
OpenJDK Runtime Environment ...
1.x.x
GRAPHIFY-OK
```

**Verify:** it reaches `GRAPHIFY-OK`. If it stops earlier, the last line printed
tells you which tool is missing.

### 3.3 Test indexing on your actual repo

Worth doing separately, because this is the one component with a known rough
edge.

```
$ docker run --rm -v "$PWD:/work" agent \
    graphify extract . --code-only --no-cluster --force
$ ls -lh graphify-out/graph.json
-rw-r--r--  1 you  staff   842K  ... graphify-out/graph.json
```

**Verify:** `graph.json` exists and isn't a few bytes.

**If it fails:** there was a bug where `extract` demanded an LLM API key before
noticing the corpus was code-only. `--code-only` is the documented fix and
`run.sh` passes it, but if you still hit it, just run everything with
`--no-graph`. The loop works fine without the graph — you only lose the token
savings. Don't let this block you.

### 3.4 Add your own tools

Anything you install in the container, the agent can use for local testing. That
is the entire point of the container. Open `Dockerfile.agent`, find:

```dockerfile
# ── ADD YOUR OWN TOOLS HERE ──
```

and add what your project needs:

```dockerfile
RUN apt-get update && apt-get install -y --no-install-recommends \
      postgresql-client redis-tools && rm -rf /var/lib/apt/lists/*
RUN uv tool install pre-commit
RUN npm install -g @redocly/cli
```

Then rebuild (`./run.sh --build`) and re-run 3.2.

Note on pyspark: don't install it here. Keep it in `pyproject.toml` so the agent
installs it with `uv sync` and versions can't drift. Java is already present, so
`spark-submit --master local[2]` works.

### Phase 3 troubleshooting

| Symptom | Fix |
|---|---|
| `--doctor` says the image is stale right after `--build` | The stamp hashes the raw bytes of `Dockerfile.agent`; a checkout that converts line endings (`core.autocrlf`, `.gitattributes eol`) can make that differ once. Run `./run.sh --build` again; if it persists, keep `Dockerfile.agent` with LF endings. |
| `terraform: cannot execute binary file` | Architecture mismatch. The Dockerfile detects arch with `dpkg --print-architecture`, so this usually means a stale cached layer: `docker build --no-cache ...` |
| `npm install -g opencode-ai` fails on engine version | Node is too old. The Dockerfile pins NodeSource 22; if you edited that, put it back. |
| apt `404 Not Found` mid-build | Stale package index in a cached layer. `docker build --no-cache ...` |
| Build gets killed | VM out of memory. `colima stop && colima start --memory 8` |
| `graphify: command not found` | The `uv venv /opt/graphify` step failed earlier in the build. Scroll up in the build log. |
| Indexing takes many minutes | Normal on a large monorepo, first time only. Later runs are incremental via per-file SHA256. |

---

## Phase 4 — Lock down GitHub

This is your last line of defence if the agent misbehaves. Do it after Phase 2,
not before, so you're not fighting your own branch protection while pushing
config.

Two ways to run it. **Container route (no host gh login needed):** create a
fine-grained admin token — Repository access: your agentloop repos (reusable
across projects, or create-and-delete per setup since it's needed for thirty
seconds), Permissions: **Administration: Read and write** + **Issues: Read and
write** + **Actions: Read-only** (check-name auto-detection) — store it and
run:

```
$ security add-generic-password -s gh-admin -a "$USER" -w 'github_pat_...'
$ ./run.sh --github-setup
```

**Host route:** if you keep a gh login (Phase 0.3), just run the script
directly, as below. Either way the effect is identical.

### 4.1 Run the script

```
$ ./setup-github.sh
repo:            youruser/yourrepo
required check:  ci

This will lock down main and enable auto-merge. Continue? [y/N] y

> branch protection (main)
  OK  main protected: force push off, CI required

> repository settings
  OK  auto-merge + squash + delete branch on merge

> labels
  OK  automated, blocked, plan
```

What it did:

- **Branch protection on `main`:** `ci` required, must be up to date with main,
  force pushes off, deletions off, zero required reviews.
- **Repository settings:** auto-merge on, squash merge on, delete branch after
  merge.
- **Three labels:** `automated` (auto-merge when green), `blocked` (agent got
  stuck), `plan` (plan change, review it yourself).

Only `ci` is required by default, so a second workflow (golden renders, a
matrix of OS jobs, a linter) does **not** hold up auto-merge. Add what should
gate merges afterwards, without redoing the setup:

```
./run.sh --github-setup --list-checks               # what is required, what only reports
./run.sh --github-setup --add-check "rust (ubuntu-latest),msrv"
./run.sh --github-setup --remove-check msrv
```

Names are the job names exactly as GitHub shows them (matrix jobs include the
matrix value). Only require jobs that run on **every** pull request: one that
never reports on a PR blocks it forever, which is why `--add-check` refuses a
name that has not reported on `main`.

Zero required reviews sounds alarming but it's the point: CI is the gate, not a
human. If you'd rather approve each PR, set
`required_pull_request_reviews[required_approving_review_count]=1` — but then the
loop stalls on every item waiting for you, which defeats the purpose.

### 4.2 Create the agent's token

**One token serves every agentloop project.** Fine-grained PATs can be scoped
to a *list* of repositories, so on each new project you don't create a new
token — you open the existing one (github.com/settings/personal-access-tokens
→ Repository access) and add the repo to its list. The keychain entry stays
untouched. Only do the steps below the very first time.

Go to **github.com/settings/personal-access-tokens/new** and set:

| Field | Value |
|---|---|
| Token name | `agent-yourrepo` |
| Expiration | 90 days (set a calendar reminder) |
| Repository access | **Only select repositories** → pick this one repo |
| Permissions → Contents | **Read and write** |
| Permissions → Pull requests | **Read and write** |
| Permissions → Actions | **Read-only** — lets the loop's PR polling read the CI verdict via workflow runs. (You won't find a "Checks" permission: GitHub doesn't offer it on fine-grained PATs, which is why the loop reads the Actions API instead.) |
| Permissions → Issues | **Read-only** — optional, only for `./run.sh --issue N` on private repos |
| Everything else | leave alone |

Do **not** grant: Administration, Workflows, Secrets, or any
organisation permission.

**Why not just reuse your own token:** if this one leaks, the blast radius is one
repository. And even with the token, the agent cannot rewrite history (force push
is blocked at the repo level) or weaken CI (no Workflows permission, plus
`opencode.json` denies edits to `.github/workflows/**`). Three independent
layers, none of which relies on the model behaving.

Store it:

```
$ security add-generic-password -s gh-agent -a "$USER" -w 'github_pat_...'
```

### 4.3 Let Actions open and merge PRs

You already did this in Phase 2.4 — this step is just the double-check.
The setting is what lets release-please open its release PR (it opens PRs with
the default token). `automerge.yml` declares its own permissions: it needs the
`automated` label on the PR and repository auto-merge enabled, which
`./run.sh --github-setup` sets (Phase 4.1).

Repo → **Settings** → **Actions** → **General** → scroll to **Workflow
permissions**:

- Select **Read and write permissions**
- Check **Allow GitHub Actions to create and approve pull requests**
- Click **Save**

Skip this and release-please cannot open its release PR (the error appears in the
`release` workflow run).

### uv.lock and release-please (Python projects using uv)

release-please bumps the version in `pyproject.toml` but, by default, not the
copy of it inside `uv.lock`. After every release the next `uv run` in the
shared checkout therefore rewrites `uv.lock` — a one-line diff
(`name = "yourpkg"` / `version = "0.2.0"` → `"0.3.1"`) that nobody committed and
that makes the working tree dirty. The loop restores lockfile-only drift with a
notice instead of stopping, but the lock stays stale in the repo. Fix it at the
source by telling release-please about the file. Three small changes:

`release-please-config.json`:

```json
{
  "packages": {
    ".": {
      "release-type": "python",
      "extra-files": [
        {
          "type": "toml",
          "path": "uv.lock",
          "jsonpath": "$.package[?(@.name=='YOUR-PACKAGE-NAME')].version"
        }
      ]
    }
  }
}
```

`.release-please-manifest.json` (the version the project is at right now):

```json
{ ".": "0.3.1" }
```

and in `.github/workflows/release.yml` replace `release-type: python` under the
action's `with:` by

```yaml
          config-file: release-please-config.json
          manifest-file: .release-please-manifest.json
```

Check it on the next release PR: its diff must touch `pyproject.toml`,
`CHANGELOG.md` and `uv.lock`. `./run.sh --doctor` warns while `uv.lock` exists
and `release.yml` does not mention it.

### 4.4 Verify

The quick way — everything the loop needs, checked from inside the container
with the agent's own token, changing nothing:

```
$ ./run.sh --doctor
```

It checks Docker, the image (and whether it is older than `Dockerfile.agent`),
the engine CLIs and the git guard inside it, the keychain entries, the
token's access to this repo, the labels, Actions read access, auto-merge,
`PLAN.md` and skill format, the `AGENTS.md` project reference, and — on the
opencode engine — whether your OpenRouter models (fallbacks included) still
exist, can call tools, and how many free requests are left today. Every ✖
comes with the command that fixes it.

The manual way: these commands use host gh for convenience — if you don't keep
a host gh login, check the same things in the repo's Settings → Branches and
Settings → General pages instead.

```
$ gh api repos/:owner/:repo/branches/main/protection \
    -q '{checks:.required_status_checks.contexts, force:.allow_force_pushes.enabled, strict:.required_status_checks.strict}'
{
  "checks": [
    "ci"
  ],
  "force": false,
  "strict": true
}

$ gh repo view --json autoMergeAllowed,deleteBranchOnMerge
{"autoMergeAllowed":true,"deleteBranchOnMerge":true}

$ gh label list | grep -E '^(automated|blocked|plan)'
automated  Opened by the agent, auto-merge when green
blocked    Agent is stuck, needs a human
plan       Change to PLAN.md, review before merging

$ security find-generic-password -s gh-agent -w >/dev/null && echo token-ok
token-ok
```

Note: `enforce_admins=true` (the default since this release) means the protection also binds **you**: no direct
push to `main`, merges need the required checks. That is what keeps the agent's token (your own account) from
pushing to `main` or merging a red PR. PRs, auto-merge and release-please work as before. If you want the old
escape hatch, run the setup with `ENFORCE_ADMINS=false ./run.sh --github-setup`, or relax it for one urgent merge in
Settings, Branches. Even better: give the agent its own bot account with write access only (a collaborator,
not an admin), so its token has no admin rights at all.

### Phase 4 troubleshooting

| Symptom | Fix |
|---|---|
| `HTTP 403: Resource not accessible` | You lack admin on the repo, or you're on a free plan with a private repo (branch protection needs Pro or a public repo). |
| `HTTP 422: Invalid request` on protection | Usually a `null` field. The script sends `"restrictions": null` deliberately — don't remove it. |
| Protection applied but PRs merge instantly | The required check name doesn't match what actually runs. The script auto-detects from main's check runs and refuses ambiguous cases, so this should be rare — re-run `./run.sh --github-setup` after CI has run at least once on main, or pin it: `CHECK=<name> ./run.sh --github-setup` |
| PRs never merge, no error | Auto-merge is not enabled on the repo, or the PR lacks the `automated` label: re-run `./run.sh --github-setup`, then check 4.1. |
| `gh label create` says already exists | Harmless, the script passes `--force`. |
| Org blocks fine-grained tokens | Ask an owner to enable them in org settings, or fall back to a classic token with only `repo` — less safe, still workable. |

---

## Phase 5 — Get a plan

### 5.1 New project

```
$ ./run.sh --init "A CLI that ingests CSV exports from our billing system,
validates them against a declared schema, and loads them into Postgres.
Python 3.12, uv, pytest, SQLAlchemy. Must handle files up to 2 GB by
streaming — never read a whole file into memory. Needs a --dry-run mode that
validates without writing. Errors must report the offending row number.
Runs as a nightly cron job in Kubernetes, so it must exit non-zero on any
validation failure and log in JSON."
```

**Be specific about constraints, not just features.** "Streaming, never read a
whole file into memory" shapes a dozen downstream items. "Exit non-zero, JSON
logs" produces two items you'd otherwise have to add yourself later.

Compare:

| Weak | Strong |
|---|---|
| "A CSV loader for Postgres" | The paragraph above |
| "Add auth" | "JWT auth with refresh tokens, 15-minute access token expiry, tokens revocable via a denylist in Redis" |

Longer descriptions are fine. If it runs past a paragraph, put it in a file:

```
$ ./run.sh --init -f brief.md
```

### 5.2 Existing project

Either write `PLAN.md` by hand — the template in the file shows the exact format
— or have the agent read the code and draft one:

```
$ ./run.sh --replan
```

**Already have a roadmap in another format** — status tables, prose, bare `[x]`
lines? The loop can only parse `- [ ]` checkbox lines; anything else is
invisible to it (`./run.sh --next` will tell you when that's the case).
`--replan` is also the converter: it rewrites the existing plan into the
canonical format, preserving every item and its done/not-done status, via a
`plan`-labelled PR you review before merging.

### 5.3 What you'll see

```
────────────────────────────────────────────────────────
MODE: init — drafting PLAN.md
────────────────────────────────────────────────────────
> syncing knowledge graph
  graph built
  log: logs/20260822-141530-opencode.jsonl

[... streaming JSON events ...]

  tools used:
     14     bash
      9     write
      4     read
      2     graphify_query_graph

PLAN.md drafted in PR #1.

Review it and merge it yourself:  gh pr view 1 --web
The plan is the one thing worth your review — a bad plan becomes
twenty bad pull requests, and by then it is expensive to undo.
```

### 5.4 Review it

```
$ gh pr view --web
```

**This is the highest-leverage half hour in the whole setup.** Go through the
plan against this checklist:

- **One PR per item?** Anything with "and" in it probably isn't. "Add config
  loading and validation and error messages" is three items.
- **Testable?** "Improve performance" isn't an item. "Add a benchmark that
  asserts 10k rows load in under 2 seconds" is.
- **Ordered correctly?** Item 7 must not depend on item 12. Read it as a sequence
  and check each one is possible when it comes up.
- **Right size overall?** 8-20 items for a first working version. 40 items means
  it planned the whole product; cut the later milestones — the agent will
  rediscover that work as it goes, which is what discovery is for.
- **Anything the agent couldn't know?** Auth model, data retention rules,
  deployment target, an internal API it has to call. Add those yourself.

Edit the file directly in the PR if you want, then merge:

```
$ gh pr merge 1 --squash
```

**Why this matters more than it looks:** a bad plan doesn't fail loudly. It
produces twenty plausible PRs that all pass CI and merge cleanly and add up to
the wrong system. There's no red X to warn you. Reviewing here is much cheaper
than unwinding there.

`automerge.yml` excludes the `plan` label specifically so this PR waits for you.

### Phase 5 troubleshooting

| Symptom | Fix |
|---|---|
| Plan is vague ("Set up backend") | Your description was too thin. Close the PR, delete the branch and the local `PLAN.md`, re-run `--init` with constraints and specifics. (`--init` refuses to overwrite an existing `PLAN.md`, so the delete is deliberate.) |
| Plan has 60 items | Add "plan only the first working version, 8-15 items" to the description and re-run. |
| It implemented features instead of just planning | Weak instruction-following. Note it — the same model will likely ignore other rules too. Consider switching. |
| No PR opened | Check gh auth inside the container: `docker run --rm -e GH_TOKEN=$(security find-generic-password -s gh-agent -w) agent gh auth status` |
| `PLAN.md` format is off | `./run.sh --next` tells you immediately. Fix by hand — checkbox lines must be exactly `- [ ] text`. |

---

### Optional lines under a plan item

Indented `- key: value` lines under an item steer that item alone. They are all
opt-in: an item without them runs exactly as before.

| Line | Effect |
|---|---|
| `engine: claude` | Run this item on another engine (`opencode`, `claude`, `codex`); undone before the next item. |
| `model: vendor/model` | Run this item on another model: hard items to a stronger one, easy ones to a free one. |
| `verify: COMMAND` | A check that proves **this** item. After the session, once the project gate (`VERIFY_CMD`) is green, the loop runs it **inside the container** (never on your machine). Red gets one fix session; still red labels the PR `blocked` with the output. If the project gate is red, the check is skipped and CI decides. |
| `role: NAME` | Load `.agents/roles/NAME.md` and append it to this item's prompt. A first line `model: ID` in the role file also routes the item to that model (an item's own `model:` line wins). An unknown role is reported and ignored. |
| `depends: TEXT` | Wait for another item: while any other open item contains TEXT, this one is skipped. Meant for `--continue-on-blocked`, where a blocked item stays open and everything that needs it must not run. The line is for the loop only and is not shown to the session. |
| `approve: human` | A human must approve this item's PR: the loop does not label it `automated` (so it does not auto-merge), comments why, and treats it like a `blocked` PR. The line is for the loop only and is not shown to the session. Use it for risky items; `HUMAN_PATHS` does the same by file path for every item. |

Ten starter roles are installed as user files, so edit them freely (they are
never overwritten):

| Role | What the session does |
|---|---|
| `developer` | The default way of working, written down: only the item, project conventions, tests next to the code |
| `tester` | Tests from the item text only; never changes production code; stops `blocked` when a test exposes a bug |
| `reviewer` | Read-only review: correctness first, every finding with file, line and a triggering input; defects become plan items |
| `security` | Read-only audit: injection, authorisation, secrets, crypto, unsafe input; unconfirmed findings are marked |
| `debugger` | Reproduce with a failing test first, fix the root cause, keep the regression test; `blocked` when it cannot reproduce |
| `refactorer` | No behaviour change; characterisation tests first; existing tests must pass unchanged |
| `docs` | Documentation only; every command and example verified |
| `architect` | Design, not code: options with trade-offs, one recommendation, concrete plan items |
| `analyst` | Read-only investigation; findings in the PR description, follow-up work as plan items |
| `devops` | Build, image and CI work; workflow changes only as `ci-proposals/`; Terraform `plan` only |

Add your own by creating `.agents/roles/NAME.md`. Roles cost nothing unless an item names one.

```markdown
- [ ] Add rate limiting to the login endpoint
  - verify: uv run pytest tests/test_rate_limit.py -q
  - at most 5 attempts per minute per IP
```

`engine:`, `model:` and `role:` lines are hidden from the session (the role's
text is added instead); the `verify:` line stays visible so the session knows what will be checked. Write a `verify:`
command that fails before the work and passes after it.

## Phase 6 — One run, watched closely

### 6.1 Dry run first

```
$ ./run.sh --next
done:      0
remaining: 12
next:      Set up the project layout, dependency manifest and a placeholder test so the test command passes
```

Free, no API calls. Confirms `PLAN.md` parses and shows what's next.

If `remaining: 0` but the file clearly has items, your checkbox lines are
malformed. They must be exactly `- [ ] ` — hyphen, space, bracket, space,
bracket.

### 6.2 One real item

```
$ ./run.sh
```

Annotated output:

```
────────────────────────────────────────────────────────
TASK 1/1   ·   12 remaining
Set up the project layout, dependency manifest and a placeholder test so the test command passes
────────────────────────────────────────────────────────
> syncing knowledge graph                  ← incremental, seconds
  graph updated
  log: logs/20260822-142011-opencode.jsonl

[... streaming events: reads, writes, bash calls ...]

  tools used:                              ← THE IMPORTANT PART
     22     bash
     11     edit
      6     read
      5     graphify_query_graph
      1     graphify_god_nodes

  PR #2 opened
> waiting for PR #2 to merge (timeout 45m)  ← polling, no tokens
  merged

────────────────────────────────────────────────────────
completed:     1 item(s)
added to plan: 0 item(s)
plan:          1 done, 11 remaining
next:          Add configuration loading from environment variables, with validation
```

### 6.3 Read the tool list

Two things must be present:

**`bash` calls.** This means the agent actually ran your tests and lint. If there
are none, it wrote code and declared victory without verifying anything — the
most dangerous failure mode, because the PR looks fine and CI is the only thing
catching it. Change the model.

**`graphify_*` calls.** This means the agent queried the knowledge graph instead
of reading files wholesale. If there are none, the MCP server is connected but
your model is ignoring it, so you get none of the token savings. Also a reason to
change the model.

A healthy ratio has `bash` highest (tests, lint, git) and a handful of
`graphify_*` calls. Lots of `read` and no `graphify_*` means it's reading files
the expensive way.

### 6.4 Read the PR before moving on

```
$ gh pr view 2 --web
```

Check: does the diff do only what the item said? Is there a test? Is the
`PLAN.md` checkbox flipped? Does the description explain anything it added to the
plan?

### 6.5 Verify the state

```
$ git switch main && git pull
$ grep -m3 -E '^- \[' PLAN.md
- [x] Set up the project layout, dependency manifest and a placeholder test so the test command passes
- [ ] Add configuration loading from environment variables, with validation
- [ ] Add structured logging with a configurable level
```

The first item is `[x]`. The loop is working end to end.

Anything that stops the run is covered in
[Every stop message and what to do](#every-stop-message-and-what-to-do).

---

## Phase 7 — Let it loop

### 7.1 Three at a time first

```
$ ./run.sh -n 3
```

Read all three PRs. In particular, watch what the agent **added** to the plan —
`run.sh` prints it after each iteration:

```
  the agent added to the plan:
    + Add retry with backoff to the Postgres connection
    + Handle CSV files with a UTF-8 BOM in the header row
```

**How to judge additions:**

| Good | Bad |
|---|---|
| Specific, falls out of the work just done | Vague: "improve error handling" |
| Something you'd have written yourself later | Speculative: "consider adding caching" |
| One clear PR | Restates an existing item in different words |

If you're getting bad ones, run with `--no-discover` for a while and rely on
`--replan` instead. If you're getting good ones, this is the feature earning its
keep — that's work you didn't have to think of.

### 7.2 Then let it run

```
$ ./run.sh -n all
```

It stops when the plan is complete, when CI fails, when a PR won't merge, or when
the plan grows past `--max-growth`.

Useful variants:

```
$ ./run.sh -n all --max-growth 20     # young project, expect more discovery
$ ./run.sh -n 5 --no-discover         # strict: consume the plan, add nothing
$ ./run.sh -n 5 -m openrouter/x/y     # try another model for one run
$ ./run.sh -n 5 --timeout 40          # slow CI
$ ./run.sh -n all --continue-on-blocked  # a PR that waits for you does not stop the run
$ ./run.sh -n all --escalate-model openrouter/x/strong  # fix sessions on a stronger model
```

Long runs, unattended:

```
$ ./run.sh -n all --notify                     # banner (+ webhook) when it ends or stops
$ ./run.sh --stop                              # from another terminal: finish this item, then stop
$ ./run.sh -n all --engine claude --max-cost 5 # paid engine: end the run once $5 is reported
```

For a phone notification, put a webhook URL in the keychain — Slack and
Discord incoming webhooks get their JSON format, anything else (an
[ntfy.sh](https://ntfy.sh) topic URL, say) receives the message as plain text:

```
$ security add-generic-password -s agentloop-notify -a "$USER" -w 'https://ntfy.sh/<your-topic>'
```

### 7.3 Expect to stop sometimes

Stopping is the design working, not a bug. A loop that never stops is a loop that
merges bad code. The three common stops:

- **CI failed** → fix on the same branch with `--task`, the PR updates itself
- **Plan grew past the cap** → `--replan` to prune
- **Item wasn't ticked** → the model ignored `AGENTS.md`; tick it yourself and
  watch whether it recurs

### Phase 7 troubleshooting

| Symptom | Fix |
|---|---|
| Every item stops on CI failure | Your CI is stricter than the commands in `AGENTS.md`. Make them match exactly — if CI runs `ruff format --check`, `AGENTS.md` must tell the agent to run `ruff format`. |
| Timeouts waiting for merge | CI slower than 45 min, or auto-merge isn't enabled. Check 4.1 (auto-merge), then raise `--timeout`. |
| Items done in the wrong order | The plan's order is wrong; `run.sh` follows the file literally. `--replan` or edit by hand. |
| Same item attempted twice | The checkbox didn't merge to `main`. Are you running `--no-wait`? Don't, unless you understand this. |
| Rate limit errors | Two copies of `run.sh` running at once. Don't — 20 req/min is shared. |

---

### Keeping the loop alive on a long-running host

`caffeinate` only holds off *idle* sleep: closing the lid, a low battery or a
manual sleep still stops the machine. For overnight runs use a Mac that stays
plugged in with the lid open (or a small always-on Linux box). To restart the
loop after a reboot, supervise `./run.sh --watch 10` instead of starting it by
hand. These are examples to adapt, not tested files shipped with agentloop.

macOS, `~/Library/LaunchAgents/agentloop.plist` (replace the path; load with
`launchctl load ~/Library/LaunchAgents/agentloop.plist`):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>Label</key><string>agentloop</string>
  <key>WorkingDirectory</key><string>/path/to/your/project</string>
  <key>ProgramArguments</key><array>
    <string>/bin/bash</string><string>./run.sh</string>
    <string>--watch</string><string>10</string><string>-n</string><string>all</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>/tmp/agentloop.out</string>
  <key>StandardErrorPath</key><string>/tmp/agentloop.err</string>
</dict></plist>
```

Linux, `~/.config/systemd/user/agentloop.service` (`systemctl --user enable --now agentloop`):

```ini
[Unit]
Description=agentloop

[Service]
WorkingDirectory=/path/to/your/project
ExecStart=/bin/bash ./run.sh --watch 10 -n all
Restart=on-failure
RestartSec=300

[Install]
WantedBy=default.target
```

A run that stops for a reason that needs you (a `blocked` PR, a missing key)
exits non-zero, so a supervisor with `Restart` would start it again straight
away; keep `RestartSec` long, or leave the stop-on-blocked default and watch the
notifications (`--notify`).

### Recurring maintenance: scheduled one-off tasks

`PLAN.md` is for work that happens once. Chores that come back (update the
dependencies, sweep lint and formatting, refresh docs that drifted) do not need a
new kind of plan item: run a one-off task from a scheduler. `./run.sh --task "text"`
ignores `PLAN.md`, works on its own branch, opens a pull request, labels it
`automated`, waits for the merge and ends, so each scheduled run is one reviewable
PR and nothing in the plan is ticked or duplicated.

Task texts that work (the `agentloop-dependencies` skill is loaded for the first):

```
./run.sh --task "Update the dependencies to their newest compatible versions, refresh the lockfile, run the tests, and list what changed and why in the PR description"
./run.sh --task "Run the formatter and the linter over the whole repository and fix what they report; change no behaviour"
./run.sh --task "Find documentation that no longer matches the code (README, docs/, docstrings), fix it, and list each fix in the PR description"
```

Put a guard on what such a run may merge on its own, in `.agentloop.local`:

```
./run.sh --save 'HUMAN_PATHS=*.lock package.json pyproject.toml'   # dependency bumps wait for your review
./run.sh --save MAX_PR_LINES=400                                    # an oversized chore PR waits too
```

A held PR is not labelled `automated`; you read it and add the label (see
"PRs held for a human" under the stop messages). On a paid engine add
`--max-cost N`, and `--notify` to hear about a run that stopped.

**One checkout, one run at a time.** `run.sh` holds a lock while it works
(`.git/agentloop.lock`, with the pid of the run). A scheduled task that starts while a plan
loop or another task is working in the same working tree stops at once with "another run is
already working in this directory" and exits non-zero; a lock left by a killed run is
recognised (its pid is gone) and taken over. The lock is per working tree: a second clone
runs independently. What the lock does not do is check the tree: a scheduler wrapper that
only runs from a clean, up-to-date `main` is still worth having (save it as
`scripts/maintenance.sh` in your own project, `chmod +x`):

```bash
#!/usr/bin/env bash
# usage: scripts/maintenance.sh "task text"
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -z "$(git status --porcelain)" ]] || { echo "working tree not clean - not running"; exit 1; }
git switch main --quiet && git pull --ff-only --quiet
./run.sh --task "$1" --notify
```

Then schedule it for a time when you are not running the plan loop, for example
Mondays at 03:00 (cron: `0 3 * * 1 /path/to/project/scripts/maintenance.sh "Update the dependencies ..."`;
on macOS a launchd agent with a `StartCalendarInterval` of `Weekday` 1 and `Hour` 3, using the
plist of the section above with those keys in place of `KeepAlive`; on Linux a systemd user
timer with `OnCalendar=Mon 03:00`). Two things the schedule needs to work: Docker must be running
at that hour (on a Mac, `colima start` at login), and the secrets must be readable by the scheduler.
A launchd agent runs in your login session and should see the keychain; cron on macOS often
cannot, so there pass the keys as the environment variables listed under "Error: secret X
not found". These recipes follow from how `--task` behaves; the maintainers have not run them
on a scheduler yet, so try one run by hand first.

### Running the loop on a GitHub-hosted runner

For a Windows host without WSL2, or a laptop that sleeps, the loop can run on a
GitHub-hosted Linux runner. agentloop ships this as a **proposal**,
`ci-proposals/agentloop-run.yml` (installed once, never overwritten; once you move
it, `--update` does not bring it back). Neither the installer nor the agent ever
writes to `.github/workflows/`, so you apply it yourself:

```
git mv ci-proposals/agentloop-run.yml .github/workflows/agentloop-run.yml
```

Then create the repository secrets (Settings, Secrets and variables, Actions):
`AGENTLOOP_GH_AGENT_TOKEN` (the same fine-grained token as the keychain entry
`gh-agent`) and the key of your engine (`OPENROUTER_API_KEY`, `NVIDIA_API_KEY` or
`ANTHROPIC_API_KEY`). Start it from the Actions tab (Run workflow) with `items`
set to `1`; a `schedule:` block is in the file, commented out. What it does: build
the agent image, `--doctor`, `./run.sh -n ITEMS` (with `--max-cost` when you give
one) and `--report` at the end.

Things to know before you rely on it:
- **It has not been run on a real runner by the agentloop maintainers.** The loop
  itself is covered by tests and the first real run was on a Mac; the open plan
  item "Verify the loop on a Linux host and under WSL2" is exactly this. Try one
  item first and record the result there.
- **Cost.** Runner minutes are free for public repositories and count against your
  plan on private ones, and the job has a hard limit of 6 hours (the file sets 350
  minutes). The image build alone takes a few minutes on every run.
- **Keys.** They live in repository secrets and reach only that job. There is no
  keychain on a runner: every secret comes from its environment variable
  (the table under "Error: secret X not found"). Whoever can start the workflow
  (write access) can spend them, so keep the repository's collaborators short.
- **Pull requests use the gh-agent token, never `GITHUB_TOKEN`.** A pull request
  made by `GITHUB_TOKEN` does not start CI, and nothing would merge. The checkout
  step therefore sets `persist-credentials: false`.
- **Concurrency.** One run at a time (a `concurrency` group), and the loop's own
  maintainers-only gate for text from issues and reviews applies as usual.
- **Limits that remain:** no macOS or Windows targets (a Linux runner has no
  Xcode), and a runner is gone when the job ends, so `.agentloop.local` settings
  must be passed as workflow inputs or `--set` flags in the file.

## Phase 8 — Ongoing rhythm

### After each batch

```
$ ./run.sh --report                           # what the loop did, and what waits for you
$ gh pr list --label blocked                  # needs you
$ gh pr list --state merged --limit 20        # what shipped
$ ./run.sh --next                             # where the plan stands
$ ./run.sh --lint-plan                        # before the next batch: weak items?
```

PRs held for a human (`approve: human`, `HUMAN_PATHS`, `MAX_PR_LINES`, or a change to a file the host runs, such as `run.sh`, `setup-github.sh`, `Dockerfile.agent`, `.claude/*` or `.agentloop*`) carry no
`automated` label and a comment saying why. Read them, then add the `automated`
label yourself to let them merge.

`blocked` PRs are the agent telling you it hit something it couldn't resolve in
three attempts. The description says what it tried. Usually the item was
underspecified — rewrite it in `PLAN.md` and let it try again.

Or answer on the PR itself: write review comments as you would for a person
("use the existing retry helper", "the edge case is an empty file, not a
missing one"), then

```
$ ./run.sh --address-review 17
```

The loop checks out the PR's branch, hands the agent every review summary,
inline comment (with `file:line`) and conversation comment, and the agent
pushes the changes to the same PR — or, where it disagrees, answers with a PR
comment. An existing PR is never relabelled: an `automated` one continues to
CI and auto-merge; a `blocked`, `plan` or unlabelled one (say, a PR you opened
yourself) comes back to you. It works on plan PRs too: comment "split item 3",
"drop the caching milestone" on the `--init`/`--replan` PR and let the agent
revise `PLAN.md` before you merge.

Issues work the same way — `./run.sh --issue 42` hands the agent issue #42
(title, body, maintainers' comments) as a one-off task, and the PR always
carries `Closes #42`, so merging closes the issue. On private repos the
agent token additionally needs **Issues: Read-only**.

Both modes read only text written by maintainers (author association
OWNER, MEMBER or COLLABORATOR) and never by bots: an issue from a stranger
can carry a prompt injection aimed at an agent that holds a push token.
`--issue` refuses an outsider's issue until you have read it and re-run with
`--trust-input`.

### Weekly

```
$ git log -p --follow -- PLAN.md | head -100   # how the plan drifted
$ ./run.sh --replan                             # promote, split, prune
```

`--replan` is the only mode allowed to restructure `PLAN.md`. Run it when
`## Discovered` has piled up, when items have gone stale, or when the growth cap
tripped. It opens a `plan`-labelled PR — review that one too.

### After large refactors

```
$ ./run.sh --reindex
```

Incremental updates handle normal work, but a big move or rename leaves stale
nodes in the graph.

### Every 90 days

The agent's fine-grained token expires. Regenerate it (4.2) and update the
keychain entry. Symptom if you forget: the agent's `git push` fails with `403`.

### What to watch over time

| Signal | Healthy | Worrying |
|---|---|---|
| Items per successful run | most of what you asked for | frequent stops |
| CI pass rate on first try | above ~70% | below half — `AGENTS.md` commands probably don't match CI |
| Plan growth per item | 0-1 | consistently 3 — items are too broad |
| `graphify_*` calls per run | several | zero — you're paying full token price |
| `blocked` PRs | occasional | frequent — items are underspecified |

Most of these come out of one command — `./run.sh --stats` reads
`logs/history.tsv`, where the loop writes one row per item (engine, model,
outcome, PR, CI-fix attempts, sessions, tokens, cost, duration, graph
queries):

```
$ ./run.sh --stats
per engine · model (plan items, tasks, issues and reviews):
  engine · model                     items merged 1st-CI empty human   avg tok   cost $  avg m
  opencode · openrouter/vendor/a        14     12     10     1     1     41200    0.000   11.3
  opencode · openrouter/vendor/b         3      0      0     3     0      2100    0.000    0.8
  claude · default                       4      4      4     0     0     88400    3.112    9.6
```

`empty` counts sessions that produced nothing — with `--fallback-models`,
every failed attempt is a row under the model that failed, so a model that
keeps going empty is easy to spot and drop.

---

# Reference

## Commands and flags

| Command | What it does |
|---|---|
| `./run.sh` | Next unchecked item in `PLAN.md` |
| `./run.sh -n 5` | Next 5 items, then stop (`--tasks 5` is the long form) |
| `./run.sh -n all` | Until the plan is complete |
| `./run.sh --init "desc"` | Draft `PLAN.md` + scaffolding for a new project |
| `./run.sh --init -f brief.md` | Same, description read from a file |
| `./run.sh --replan` | Audit code against `PLAN.md` and restructure it |
| `./run.sh --task "text"` | One-off task, ignores `PLAN.md` |
| `./run.sh --issue 42` | One-off task from GitHub issue #42 (text + maintainers' comments); the PR gets `Closes #42` |
| `./run.sh --address-review 17` | The agent works through the review comments on PR #17, on its branch — including plan PRs ("split item 3") |
| `./run.sh --next` | Dry run: print the next item. No API calls |
| `./run.sh --skills` | List the skills sessions can load, flag malformed ones. No API calls |
| `./run.sh --stats` | Per engine/model results from `logs/history.tsv`: merged, merged on first CI, empty sessions, tokens, cost. No API calls |
| `./run.sh --watch-issues LABEL` | An issue bot on top of `--issue`: polls open issues carrying LABEL (never pull requests), every `--watch MIN` minutes (default 10), and starts one ordinary `./run.sh --issue N` run per issue, one at a time, with your other options (`--model`, `--engine`, …). Skipped: issues whose author is not a maintainer (`--trust-input` lifts that gate, as for `--issue`), issues with an open loop PR (branch `issue/N-…`), and issues handled before — their numbers are kept in `logs/.watch-issues-done`, so a blocked or failed attempt is not retried until you delete the line. After each run the issue gets one comment with the PR link (the PR closes the issue when it merges). `./run.sh --stop` ends it |
| `./run.sh --coverage SPEC.md [--against OTHER/PLAN.md] [--tests DIR]…` | Which ids of a product spec (`F-01` features, `API-01` endpoints, `T-name` design tokens — the ids of `docs/product-spec-template.md`) appear in no plan item and in no test file. Deterministic (grep), read-only, no docker, GitHub or engine call, exit 0 whatever the result (a missing spec file is the one error). Test directories default to `tests`, `test`, `Tests`, `app/src/test` and `app/src/androidTest` when they exist. With `--against`, also the ids planned in only one of the two plans, for the Android and Apple repositories of one app: `./run.sh --coverage SPEC.md --against ../app-ios/PLAN.md` |
| `./run.sh --lint-plan` | A read-only review of the open plan items: one session (on `SMALL_MODEL` when set, else the normal model) reads `PLAN.md` and prints one `LINT <item> \| <problem> \| <better item text>` line per weak item — not self-contained, not testable, too big for one session or vague — or `LINT-OK`. It needs a clean working tree, changes nothing (anything the session touches anyway is put back), opens no branch or PR, and makes no GitHub call. A bad plan becomes many bad pull requests; use it before a long run, then fix the items yourself or run `--replan` for a plan PR |
| `./run.sh --report [html]` | The same history read as a story: result counts, tokens, cost and time, the last 20 items, the most expensive and most retried ones, and what still waits for a human (latest state per item). Read-only: no API, Docker or GitHub call; `html` also writes `logs/report.html` (item text escaped). For live PR state use `gh pr list` |
| `./run.sh --stop` | From another terminal: the running loop ends cleanly after its current item |
| `./run.sh --doctor` | Check everything a run needs (docker, stale image, tools, secrets, token access, labels, models, free quota, plan/skill format). Changes nothing |
| `./run.sh --build` | Build the agent image, stamped with the `Dockerfile.agent` hash so runs warn when it is stale |
| `./run.sh --reindex` | Rebuild the Graphify graph from scratch |
| `./run.sh --github-setup` | Branch protection + auto-merge + labels, from inside the container (`gh-admin` keychain token) |
| `./run.sh --github-setup --list-checks` | Which checks `main` requires, and which report on `main` without being required (merge does not wait for those). Names a required check that has not reported lately, since a wrong name blocks every PR |
| `./run.sh --github-setup --add-check "a,b"` | Require more checks later (a matrix job, `golden`…) without redoing the setup. Uses the status-check contexts API, so nothing else about the protection changes. Refuses a name that never reported on `main` |
| `./run.sh --github-setup --remove-check "a,b"` | Stop requiring them. Needs protection to exist already (on a private repo under the Free plan GitHub does not offer it) |
| `./run.sh --help` | All flags |

| Flag | Default | Use when |
|---|---|---|
| `-e, --engine NAME` | `opencode` | `claude` runs the same loop on paid Claude Code — see the next section |
| `--no-discover` | off | You want the plan consumed, not extended |
| `--no-learn` | off | Sessions may not record project skills (see [Skills](#skills)) |
| `--max-growth N` | 10 | Young project: raise it. Tight scope: lower it |
| `--ci-retries N` | 1 | On a red PR, feed the failing CI log back to the agent on the same branch, up to N times (0 = off) |
| `--set HUMAN_PATHS="GLOBS"` | empty | Risk policy. Always on, whatever this says: a PR that changes `setup-github.sh`, `run.sh`, `Dockerfile.agent`, `opencode.json`, `.claude/*`, `.mcp.json`, `.agentloop*`, `profiles/*` or a profile script (`scripts/tart-verify.sh`, `gradle-quiet.sh`, `swift-quiet.sh`) in the project root is held, because the host runs or trusts those. `HUMAN_PATHS` adds your own: space-separated globs (a `*` also matches across directories, e.g. `migrations/* infra/* *.lock .github/*`). A PR that changes a matching file is **not** labelled `automated` (an `automated` label the agent added is removed), gets one comment naming the files, and is treated like a `blocked` PR: the run stops (or goes on with `--continue-on-blocked`) and the PR waits for you. Add the `automated` label yourself to let it merge |
| `--set LOOP_REPEAT=N` | 8 (0 = off; 1 is refused) | Loop detector: the watchdog (checked every 30 seconds, from the session log the live view already reads) ends a session that repeats the **same tool call** — same tool, same input — N times in a row (OpenCode `tool_use`, Claude Code `tool_use` blocks, Codex `command_execution`). The reason names the call; the run then continues like after a stalled session, so a configured `FALLBACK_MODELS` model takes over when nothing was committed. Free models are the usual cause; raise N if a legitimate polling command trips it |
| `--escalate-model ID` | empty (off) | Escalation: the first attempt of an item runs on the cheap or free model; a fix session (CI failure, red `VERIFY_CMD`/`verify:`/`HOST_VERIFY_CMD`, merge conflicts) is the second attempt and runs on this model, on the same engine. An item that chose its own engine or model (a routing line or a role's `model:`) keeps it. The model is put back after each fix session, and `logs/history.tsv` shows `base -> escalated` in the model column. Persist with `ESCALATE_MODEL=ID` |
| `--set MAX_ITEM_TOKENS=N` | 0 (off) | Cap on the tokens one item may use across all its sessions. The watchdog that already guards against a silent hung session also reads the session log every 30 seconds (OpenCode step totals, Codex turn usage, Claude Code assistant usage — the same units as the `tokens` column of `logs/history.tsv`) and, once the item is over N, kills the container. The run then stops like any session that yielded nothing, the work branch is kept for `--resume`, the closing box shows the cap line, the history outcome is `token-cap` and `--report` lists the item as waiting for you. No fallback model is tried (the cap is per item). The first real run used 0.26 to 0.72 million tokens per small item, so a first cap of 1.5 to 2 million is a runaway guard, not a budget |
| `--set MAX_PR_LINES=N` | 0 (off) | Size guard: a PR with more than N added plus deleted lines (GitHub's per-file counts; lockfiles (by name: `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `uv.lock`, `poetry.lock`, `Pipfile.lock`, `Cargo.lock`, `Gemfile.lock`, `composer.lock`, `go.sum`, `Package.resolved` and a few more; a file that is merely called `*.lock` counts) and files marked `linguist-generated` in `.gitattributes` are not counted) is held exactly like a `HUMAN_PATHS` match: not labelled `automated`, one comment asking for a split, the run stops or carries on with `--continue-on-blocked`. A smaller item is easier to review and to retry |
| `--no-keep-awake` | on (macOS) | On macOS the run is wrapped in `caffeinate -i -w <pid>`, so an idle Mac does not sleep and pause colima mid-run; it ends with the run (also when the script is killed). Not started for `--doctor`, `--report`, `--stats` or `--save`, and skipped where `caffeinate` does not exist. Persist the off form with `KEEP_AWAKE=0` |
| `--continue-on-blocked` | off | A `blocked` PR does not stop the run: it is recorded, its work branch is kept (`--resume` picks it up later), the item stays open and the run goes on with the next item that does not depend on it. The closing box lists every blocked PR and the run exits 1. Items with a `depends: TEXT` line wait while an open item contains TEXT (see the per-item lines) |
| `--auto-replan` | off | When the plan runs out mid-loop, run one replan session (plan PR for your review) instead of just stopping |
| `--max-cost USD` | none (0 = no limit) | Paid engines: end the run (after the current item) once the engine-reported spend reaches this. Claude reports cost; OpenCode does on paid models; Codex doesn't (`MAX_COST=`) |
| `--notify` | off | Long unattended runs: a macOS notification — and a webhook post if keychain entry `agentloop-notify` holds a Slack/Discord/ntfy URL — when the run finishes or stops, with the reason (`NOTIFY=1`) |
| `--ambitious` | off | With `--replan`: adds a vision pass — the agent proposes 5-10 genuinely new product features under a "Proposed Features (vision)" milestone, for you to prune in the plan PR |
| `--headroom` | off | (opencode engine) route the session through an in-container Headroom proxy that compresses old tool outputs before they reach the model. Persist with `HEADROOM=1` in `.agentloop.local` |
| `--no-wait` | off | Rarely — `main` goes stale and items can repeat |
| `--timeout N` | 45 | CI takes longer than 45 minutes |
| `--stall-timeout N` | 45 (0 = off) | Kill a session that has produced no output for N minutes, a hung model or API (`STALL_MIN`) |
| `-m ID` | from config | Trying a different model for one run |
| `--fallback-models A,B` | none | Free endpoints churn and rate-limit. When a session yields nothing (no commits, no PR), the item is redone with the next model, which then stays for the rest of the run (`FALLBACK_MODELS=` in `.agentloop.local`) |
| `--verify CMD` | off | Local gate: after each session `CMD` runs in the container; a red result gets ONE fix session (output clipped like CI logs) before the PR goes to CI; still red = CI decides (`VERIFY_CMD=...`) |
| `--review MODEL` | off | A second model reviews each PR diff before the `automated` label: it may push `review:` fixes or flag the PR `blocked` (`REVIEW_MODEL=...`) |
| `--watch MIN` | 0 (off) | With an empty plan, poll the default branch every MIN minutes and continue when items land; `./run.sh --stop` ends it (`WATCH_MIN=...`) |
| `--no-graph` | off | Graphify is misbehaving |
| `--no-graph-context` | off | Don't put the graph's answer for the item into the prompt (`GRAPH_CONTEXT=0`) |
| `--image NAME` | `agent` | You keep multiple container variants |
| `--profile NAME` | from the `.agentloop` stamp | Platform profile: defaults from `profiles/NAME.env` (`PROFILE=NAME`); an installed profile is picked up from the stamp, `PROFILE=` switches it off |
| `--selftest NAME\|all [--xcode] [--emulator]` | off | Builds a profile's image and runs its checks; see "One command: `--selftest`" |
| `--resume [BRANCH] [N\|all]` | off | A run failed and kept its work branch (`agent/...`). Continue the item instead of starting from `main`: switches to the branch (default: the one checked out, else the newest `agent/` branch), re-applies the leftovers the failed run stashed, tells the session to pick up where the last one stopped, then PR / wait / merge as usual. A count goes on to later items afterwards and includes the resumed item: `--resume all` = it, then the rest of the plan; `--resume 5` or `--resume -n 5` = it plus four more. Every failed run prints the exact command, with the branch name, in its closing box. Run it from the default branch with a clean tree; engine and model flags still apply, so a different `--model` can take over a stuck item |
| `--small-model ID` | none | Cheap model for titles and summaries: opencode's `small_model` (inline config, `opencode.json` untouched) or Claude's haiku slot; ignored by codex (`SMALL_MODEL=`) |
| `--rpm N` `--rpd N` `--tpm N` `--tpd N` `--itpm N` `--otpm N` | 0 = unlimited | Free endpoints cap requests and tokens per minute / day. Every request is recorded in `logs/.rate-usage`; just before one more would break a limit the session container is **paused** (`docker pause`) and resumed when the window allows, so nothing errors with a 429. Daily limits can wait for hours (Ctrl+C ends it); the ledger survives between runs. Cached prompt tokens (read and write) count as input, because providers meter the whole prompt; `--no-rate-cache` (`RATE_CACHE=0`) ignores them where cache reads are free, e.g. Anthropic's ITPM. `--doctor` shows the limits and the usage recorded |
| `--retry-errors N` `--retry-wait SECS` | 3 / 60 | A 429, 5xx or timeout that ends a session is not the end: the loop waits (doubling from `--retry-wait`, a `retry-after` header wins, max 15 min) and continues the **same task on the same branch**. `N` is a budget **per task**, restarted for every task, so a long run survives a hiccup in each of them; `0` turns it off. Auth, billing and bad-request errors are never retried. See `docs/ENGINES.md` |
| `--set KEY=VALUE` | | Any setting from the list below, repeatable, **for this run only** (the run then goes on): `--set VERIFY_CMD="make test" --set WATCH_MIN=10` |
| `--save KEY=VALUE` | | Keep a setting: writes (or replaces) the line in `.agentloop.local` and exits; runs nothing, makes no docker, GitHub or engine call. Repeatable; an unknown key is an error and changes nothing |
| `--X` / `--no-X` pairs | | `--learn`, `--discover`, `--graph`, `--graph-context`, `--git-guard`, `--headroom`, `--wait`, `--notify`, `--auto-replan`, `--continue-on-blocked`, `--keep-awake`, `--ambitious`, `--rate-cache` each have an on and an off form, so a flag can undo `.agentloop.local` in either direction. Also `--graph-budget N`, `--base-branch NAME` |

**Per-machine defaults without touching git:** put `KEY=VALUE` lines in
`.agentloop.local` (gitignored; `--save` writes it, and a run creates it empty when missing so the agent container gets it read-only). Supported keys: `ENGINE`,
`MODEL`, `SMALL_MODEL`, `FALLBACK_MODELS`, `CI_RETRIES`, `TIMEOUT_MIN`,
`STALL_MIN`, `MAX_GROWTH`, `IMAGE`, `AUTO_REPLAN`, `CONTINUE_ON_BLOCKED`, `KEEP_AWAKE`, `HUMAN_PATHS`, `MAX_PR_LINES`, `MAX_ITEM_TOKENS`, `ESCALATE_MODEL`, `LOOP_REPEAT`, `HEADROOM`, `AMBITIOUS`,
`WAIT`, `DISCOVER`, `LEARN`, `USE_GRAPH`, `GRAPH_CONTEXT`, `GRAPH_BUDGET`,
`GIT_GUARD`, `BASE_BRANCH`, `MAX_COST`, `VERIFY_CMD`, `HOST_VERIFY_CMD`, `REVIEW_MODEL`,
`WATCH_MIN`, `NOTIFY`, `RPM`, `RPD`, `TPM`, `TPD`, `ITPM`, `OTPM`, `RATE_CACHE`,
`RETRY_ERR`, `RETRY_WAIT`, and the platform-profile keys `PROFILE`, `PLATFORM`,
`DOCKER_MEMORY`, `DOCKER_CPUS`, `CACHE_VOLUMES`, `NEED_CMDS`, `NEED_DISK_GB`,
`TART_IMAGE`, `TART_CPUS`, `TART_MEMORY` (explained in the README's mobile section). Booleans
take 1/0, true/false, yes/no or on/off. A last line without a trailing newline
is read, one pair of surrounding quotes is stripped, and an unknown key prints
a warning instead of being silently ignored. The same keys work on the command
line as `--set KEY=VALUE`. `BASE_BRANCH` is normally detected from `origin/HEAD`
(master, trunk… work out of the box).
Precedence: CLI flags > `.agentloop.local` > committed defaults
(`opencode.json`). This is the intended way to switch models freely — the
committed config stays the team/repo default; your experiments never require
a commit or push.

---

## Optional second engine: paid Claude Code

The loop is engine-agnostic: the loop (Go) picks the plan item, builds the prompt,
verifies the result and waits for the merge regardless of which CLI does the
work in the middle. `--engine claude` swaps OpenCode for Claude Code with
Anthropic models. Everything else — `PLAN.md`, the workflow contract, the
container, branch protection, auto-merge — is shared.

### One-time setup

1. Get an Anthropic API key from `console.anthropic.com` (API billing, not a
   Pro/Max subscription — headless containers authenticate with
   `ANTHROPIC_API_KEY`).
2. Store it:

```
$ security add-generic-password -s anthropic -a "$USER" -w 'sk-ant-...'
```

3. Rebuild the image if you built it before this section existed
   (`./run.sh --build`) and check:

```
$ docker run --rm agent claude --version
```

That's all — the repo files are already in place:

- **`CLAUDE.md`** imports `AGENTS.md`, so both engines follow the identical
  contract. Edit `AGENTS.md` only; never maintain two copies.
- **`.claude/settings.json`** mirrors the `opencode.json` deny rules (no force
  push, no push to main, no terraform apply, no workflow edits). Deny rules
  apply even in `bypassPermissions` mode.
- **The Graphify MCP server** is registered in the agent image for Claude Code (user scope, `claude mcp add`
  in `Dockerfile.agent`), so graph queries work in both engines (tool names appear as
  `mcp__graphify__query_graph` there). It is deliberately not in the project's `.mcp.json`: a Claude Code you
  open on your own machine reads that file, has no `/opt/graphify`, and would show a failing server. After
  updating, rebuild the image (`./run.sh --build`; `--doctor` says when it is stale).

### Usage

```
$ ./run.sh --engine claude --init "..."       # plan with the strong model
$ ./run.sh -n 5                               # routine items on the free engine
$ ./run.sh --engine claude --task "..."       # a hard bug the free model failed
$ ./run.sh --engine claude -n 3               # three plan items on Claude
$ ENGINE=claude ./run.sh --replan             # env var works too
```

`-m` passes through to `claude --model` if you want to pin a specific model;
otherwise Claude Code's default is used.

### Optional third engine: Codex CLI

`--engine codex` runs OpenAI's Codex CLI headlessly (`codex exec --json`)
under the exact same loop. Setup is one keychain entry plus an image rebuild:

```
$ security add-generic-password -s codex -a "$USER" -w '<openai-api-key>'
$ ./run.sh --build
$ docker run --rm agent codex --version
```

Two things to know. First, Codex ships its own sandbox (bubblewrap), which
cannot start inside our container — run.sh passes
`--dangerously-bypass-approvals-and-sandbox`, which is safe here for the same
reason `bypassPermissions` is for Claude Code: the container is the boundary.
Second, Codex has **no per-command deny rules** (only coarse approval/sandbox
modes), so it is the least-guarded engine — the GitHub-side layers (PAT
without workflow permissions, branch protection) do the real enforcement.
Codex reads `AGENTS.md` natively, so the workflow contract applies unchanged.
`-m` maps to Codex's `model` config key.

### The split that gets the most per dollar

Use the paid engine where judgement matters and mistakes compound; use the free
engine where the work is routine and CI catches errors:

| Job | Engine | Why |
|---|---|---|
| `--init`, `--replan` | claude | A bad plan becomes twenty bad PRs. This is exactly where model quality pays. |
| Routine plan items | opencode | CI is the safety net; free is fine. |
| Items the free model failed twice | claude | Cheaper than a third failed attempt. |
| CI-fix `--task` on a stuck PR | claude | Small, surgical, benefits from a strong model. |

### Cost visibility

Claude Code's final log event includes the session cost, and `run.sh` prints it
after each run:

```
  session cost: $0.4231
```

Watch it for the first few runs. API billing is per token — a heavy item can
cost real money, which is also why the plan/loop split above exists. The
container and all guardrails behave identically to the free engine;
`bypassPermissions` is as safe here as it is there, because the boundary is
Docker, not the permission prompt.

---

## How the loop stays honest

**The loop picks the item.** It reads the first `- [ ]` from `PLAN.md` and puts
that exact text in the prompt. Selection never goes through the model.

**The loop waits for the merge.** After the PR opens, the loop polls GitHub —
no tokens, no agent turns, one containerized `gh` call per poll using the
agent's own scoped token, so the host needs no GitHub login at all. This is
required, not a nicety: until the merge lands, `PLAN.md` on `main` still shows
the item unchecked, so the next iteration would redo it. `--no-wait` skips the
wait and warns about exactly this.

**Verification's ground truth is GitHub, not local git.** The agent commits
inside the container, and the host's view of refs on a macOS bind mount can lag
those writes — early versions trusted `git log` locally and produced false
"nothing happened" verdicts for sessions that had opened perfectly good PRs.
Each iteration now asks GitHub whether a PR exists for the work branch; local
commits are only a fallback diagnostic. Exit codes are trusted least of all —
"exit 0" doesn't mean the work happened, and non-zero doesn't mean it didn't.

**On CI failure, the log goes back to the agent.** the merge wait detects a
red PR, the loop fetches the failing job's log tail via the Actions API, switches
to the PR branch, and runs a fix session — up to `--ci-retries` times. The loop
does the deterministic parts (log fetching, branch switching); the model only
fixes code.

**Growth is measured.** Added items are computed from the done/remaining deltas,
printed, and capped.

**The PR title is checked.** A squash merge makes the PR title the commit on the
default branch, and release-please reads Conventional Commits from those. When
the loop labels a PR `automated` it keeps a title that already matches
`type(scope)!: text` (types: feat, fix, chore, docs, test, refactor, perf, ci,
build); otherwise it uses the newest matching commit subject on the branch
(never the loop's own tick commit), and failing that `chore: <item text>`. A PR
with an empty description gets the plan item and the commit subjects. PRs the
loop did not open, and plan or blocked PRs, are left alone.

---

## Graphify: why token usage stays low

Graphify parses the repo with tree-sitter and builds a knowledge graph — which
function calls which, which module imports what, where each type is used. The
agent queries that graph instead of reading files.

In practice: instead of "read `src/auth/session.py`" (thousands of tokens, most
irrelevant), the agent asks "what does `authenticate_user` depend on?" and gets
back a handful of lines with `file:line` citations. The project's own benchmark
claims ~71× fewer tokens; what you actually get depends on repo size and whether
your model bothers to use the tools — which is why 6.3 has you check for
`graphify_*` calls on the very first run.

Mechanics, all handled for you:

- the loop refreshes the index before every task (`graphify update`, incremental
  via per-file SHA256, fast after the first build).
- Indexing uses `--code-only`: pure tree-sitter, **no LLM calls, no API key, no
  network**. Works in a sealed container.
- `AGENTS.md` tells the agent to query the graph before opening files and names
  the tools. Without that instruction the MCP server sits unused — wiring it up
  is not enough, because the model defaults to reading files out of habit.
- `graphify-out/` is gitignored. It's regenerated locally; committing it would
  put a large JSON diff in every PR and cause merge conflicts.
- Failures are non-fatal. `run.sh` warns and continues. `--no-graph` skips it
  entirely. It's an optimisation, never a dependency.
- **Graph-seeded prompts.** Wiring the MCP server up is not enough — plenty of
  models never call it (a session log with zero `graphify_*` calls is common).
  So before each session the loop asks the graph itself: `graphify query "<item
  text>" --budget 1200` (local, no LLM) and puts the answer in the prompt
  under "Where to start". Every engine and every model gets the orientation,
  whether or not it would have asked. `--no-graph-context` (or
  `GRAPH_CONTEXT=0`) turns it off; `GRAPH_BUDGET` sizes it.

One caveat: edges marked `INFERRED` are model-generated guesses rather than
parsed facts. `AGENTS.md` tells the agent to verify those against the real file
before relying on them.

---

## Skills

`AGENTS.md` goes into every prompt, so everything in it costs tokens on every
step of every session — and every edit invalidates the prompt cache. Know-how
that only matters sometimes (fixing a red CI run, resolving a `PLAN.md`
conflict, writing CI proposals) lives in **skills** instead: folders under
`.agents/skills/<name>/SKILL.md` in the [Agent Skills](https://agentskills.io)
format. Sessions always see each skill's name and one-line description, and
load the body only when it applies.

Shipped with agentloop (managed — refreshed by `install.sh --update`):

| Skill | Used when |
|---|---|
| `agentloop-graph-navigation` | finding where to work through the knowledge graph (MCP or `graphify` CLI) |
| `agentloop-testing` | writing deterministic tests that prove the item |
| `agentloop-pull-request` | self-review, the right label, a PR description a reviewer can trust |
| `agentloop-plan-items` | `--init`, `--replan`, and appending discovered work |
| `agentloop-merge-conflicts` | a rejected push; `PLAN.md`, lockfile and generated-file conflicts |
| `agentloop-dependencies` | adding or upgrading a dependency, lockfile discipline |
| `agentloop-ci-fix` | a red CI run handed back by `--ci-retries` |
| `agentloop-ci-proposals` | plan items about `.github/workflows/` |
| `agentloop-skill-authoring` | recording a project skill for later sessions |

**Every engine sees the same skills.** OpenCode and Codex read
`.agents/skills/` natively. Claude Code only reads `.claude/skills/`, so for
`--engine claude` the loop mounts `.agents/skills/` read-only as Claude's
skills directory inside the container — nothing is duplicated in your repo.
Prompts also name the skill a session needs (the CI-fix prompt starts with
"Load the skill agentloop-ci-fix"), so loading never depends on a model
choosing to.

**Your own skills** go in the same directory under any name not starting
with `agentloop-` — the installer never touches them. A good project skill is
a procedure the agent would otherwise rediscover: how to start the local
database for integration tests, how to regenerate fixtures, which flag the
Windows job needs. `./run.sh --skills` lists everything and flags skills an
engine would skip (name not matching its directory, missing description).

**Sessions record skills too.** When a session works out something
non-obvious about your project, it may save it as a project skill (at most
one per session, named in its PR). After the merge the loop shows it, like
plan additions:

```
  the agent recorded a skill for later sessions:
    + run-local-db — Start the local database for integration tests. Use before ...
```

This is the loop's long-term memory: every session starts cold, but recorded
skills carry hard-won procedures forward. Review them like any other change
(they arrive in normal PRs); `--replan` prunes stale ones; `--no-learn` (or
`LEARN=0` in `.agentloop.local`) turns recording off.

For interactive Claude Code sessions on your own machine, link the skills you
want into `.claude/skills/` (`ln -s ../../.agents/skills/run-local-db .claude/skills/`).

---

## Why Docker means less configuration

Counterintuitive, but the container removes a bigger layer than it adds.

**Without Docker:** telling the agent never to ask means it can reach `~/.ssh`,
your other repositories, your documents. Preventing that takes long deny lists,
guard hooks and path rules — and you can never be sure you didn't miss one.

**With Docker:** the container only sees the repository. The worst it can do is
damage a git-tracked repo. So you can afford to say "allow everything" and mean
it. No deny list, because the operating system draws the boundary.

That's why `opencode.json` has one `"*": "allow"` line and no hook script. The
`deny` rules that remain cover the only thing the container can't protect: the
remote git history and real infrastructure. GitHub's branch protection covers the
same ground independently — three layers, none of which relies on the model
behaving.

A fourth layer is engine-independent: the **git guard**. Every container gets
a small `git` wrapper (written to `logs/.git-guard` at each start, mounted
read-only ahead of the real git) that refuses force pushes, remote deletions,
pushes to `main`/`master`, and any push whose unpushed commits contain the
value of a secret from the container's environment (the OpenRouter/Anthropic/
Codex/NVIDIA keys, the GitHub token). Besides reading the command line it asks
git itself — a dry run — where the push would really go, so `--all`, wildcard
refspecs, push config and aliases cannot route around it. It binds Codex,
which has no deny rules, and it holds on private Free-plan repos, where GitHub
refuses branch protection. A blocked push explains itself to the agent;
nothing else about git changes. It guards against accidents, not against an
agent set on evading it. `GIT_GUARD=0` in `.agentloop.local` turns it off.

A fifth layer protects what the host itself runs. The container sees `.git/hooks`,
`.agentloop-bin`, `.agentloop.local` (created empty when missing) and an untracked `run.sh`
read-only. After every container step the loop puts `.git/config` back to what it was before
the run (except a branch's upstream and the user name and email), deletes a planted
`.git/config.worktree`, and throws away uncommitted edits to the files the host runs; it says so
("a session changed the git setting … put back as it was"). The loop's own writes into `logs/`
refuse to follow a symlink the agent planted. A new PR is stripped of its `automated` label and
of any pending auto-merge the moment it is opened, and gets the label back only after the
review, the gates and the risk policy passed. A PR that changes the files the host runs is always
held for a human (see `HUMAN_PATHS`). Limits, stated plainly: the agent holds the GitHub token, so
the server-side rules (branch protection, a non-admin bot account, CODEOWNERS with a required
review on these paths) are the real boundary; `HOST_VERIFY_CMD` runs the session's working tree on
your machine, so only set it for a project you trust the agent in; and host git on a git older
than 2.31 ignores the trusted-config environment (`--doctor` warns; the loop still starts).

Three smaller points. The host's git calls use `.git/hooks` as the hooks directory, so a hook manager
the project sets up itself (husky, lefthook, a `core.hooksPath` of its own) does not run on the host;
it still runs in the container. The config restore also puts back a git setting you change by hand
while a run is going, except the few it keeps (a branch's upstream, `user.name`, `user.email`): change
settings between runs. And a PR branch checked out after a stop (`git switch <branch> && ./run.sh`)
brings that branch's own `run.sh` with it: read `git diff <base> -- run.sh` before you run it.

---

## Division of responsibility

```
THE LOOP (Go)               AGENT (container)          GITHUB
────────────────────         ──────────────────         ──────────────
pick next item + details     load skills, query graph   run CI
refresh graph, seed prompt   write code                 auto-merge if green
create branch, tick item     run tests, fix             tag via release-please
guard every git push         append discovered work
label PR, link issue         record learned skills
verify commits / PR          push + open PR
wait for merge               stop
feed CI logs back, retry
switch models on failure
measure plan growth
record history, notify
stop on failure
```

Everything deterministic lives in the loop (Go) or GitHub. The agent does the parts that
genuinely need a model: writing code, and noticing what else the project needs.

---

## Token and context budget

On OpenRouter's free tier the scarce resource is REQUESTS (20/min, 1000/day),
not tokens — tokens cost $0. Bloated context still hurts, indirectly: it
forces OpenCode's automatic compaction (summarisation = lost detail + extra
requests), slows every step, and can overflow the model's window entirely.
The defence has four layers:

1. **Graphify** (already installed): the agent queries a knowledge graph over
   MCP instead of reading whole files.
2. **opencode.json settings** (in the template): `compaction.prune: true`
   drops old tool outputs from the context instead of carrying them forever;
   `tool_output: {max_lines: 500, max_bytes: 20480}` truncates giant command
   outputs at the source (the full text is saved to disk in the container and
   the agent can grep it if needed); `setCacheKey: true` pins OpenRouter
   routing to one provider so prompt caches stay warm.
3. **AGENTS.md output discipline**: the agent is instructed to run tests
   quietly, tail long outputs, and grep before reading.
4. **Headroom (optional, `--headroom`)**: an in-container proxy that
   compresses old tool outputs (locally, reversibly — nothing leaves the
   machine) before each request. Adds a moving part; measure first — enable
   it if the "session tokens" line in run summaries keeps growing past the
   model's context size, i.e. compaction is triggering anyway. Requires a
   rebuilt image (`./run.sh --build`).

Paid engines cache automatically — nothing to configure: Claude Code applies
Anthropic prompt caching in headless `-p` mode by itself (cache reads are
~10x cheaper, this is where the real money is saved), and Codex gets OpenAI's
automatic prefix caching for prompts over ~1-2k tokens. What YOU control on
paid engines is prefix stability: `AGENTS.md` and `CLAUDE.md` are the cached
prefix, so keep them lean and change them rarely — every edit invalidates
the cache once.

---

## How releases work

> **If no release PR appears after an auto-merge:** merges performed with the
> default `GITHUB_TOKEN` do not trigger `on: push` workflows (GitHub's
> recursion guard), so release-please never runs on bot-merged commits. Fix:
> add a repo secret `AUTOMERGE_TOKEN` (Settings → Secrets and variables →
> Actions) containing a PAT with Contents + Pull requests write — the
> gh-agent token works — and `automerge.yml` will merge with it. One-off
> workaround: Actions → release → Run workflow, or just push any commit.

A recurring confusion, worth its own mental model: **merged code is not
released code.** `main` is a continuously written ledger; a release is the act
of stamping "everything up to HERE is vX.Y.Z" — a git tag, a changelog entry,
and a human decision about the moment.

The release PR (opened by release-please from its own branch
`release-please--branches--main`) carries **no code** — its diff is just the
changelog bookkeeping. It exists for two reasons: the changelog is a file on
protected `main` (so it must travel like any change), and a release is a
*decision*, not an automatic consequence of merging. The open PR is a standing
question — "cut it now?" — that keeps updating itself as feats land. Your merge
is the answer: that merge triggers the release workflow, which creates the tag
**at that commit** plus the GitHub release.

Practical rules that follow: merge the release PR between runs, never during
one; batch it (merging after every feat produces version-number sprawl — one
merge at end-of-day gives one clean version); and with hatch-vcs the tag IS the
package version, so the two can never desync. Commit types drive the numbers:
`fix:` → patch, `feat:` → minor, `feat!:` → major; `chore:`/`ci:`/`docs:`
neither trigger nor appear.

---

## Notes

**CI plan items work through proposals.** The agent can't touch
`.github/workflows/` (denied by config, and its token lacks the Workflows
permission, so GitHub rejects such pushes regardless). Plan items about CI are
still fine: the agent writes the proposed workflow to `ci-proposals/<name>.yml`
— inert by location — and the PR tells you the one `git mv` that applies it.
Deliberate: an agent that can edit its own gate can learn to pass by weakening
it.

**Item quality is the whole game.** One PR per item, independently testable,
ordered so each depends only on items above it, written as an instruction rather
than a topic. "Add rate limiting to the login endpoint" finishes in 8 turns;
"rewrite the auth module" burns 40 and breaks halfway.

**Flaky tests are the loop's worst enemy.** A nondeterministic test (unseeded
RNG, time-dependent assertion) turns your merge gate into a dice roll: the
agent's correct PR fails randomly, `--ci-retries` burns sessions on unfixable
"failures", and trust in red erodes. When one surfaces, fixing it IS the next
task — seed the RNG or assert the real contract.

**Long test suites vs the agent's shell timeout.** The agent's in-container
commands time out around two minutes; a 10-minute suite cannot be verified
locally by it, so it silently falls back to letting CI be the judge. Give it a
fast targeted command in `AGENTS.md`'s Project reference (e.g.
`uv run pytest -q -x tests/unit`) alongside the full-suite command CI runs.

**While a run is in progress, the repo is the agent's.** Same checkout, same
branches: don't run git commands in it, and don't merge other PRs (the
"branch must be up to date" rule would strand the agent's PR). Your commits
and merges happen between runs, from `main`.

**Rate limits.** OpenRouter caps free models at 20 requests/minute regardless of
credit, and 1,000 requests/day once you've put $10 on the account (50/day below
that, which is not enough to run this). The loop is serial by design, so you
won't hit the per-minute ceiling — but don't run two copies of `run.sh` at once (in the same checkout the run lock in `.git/agentloop.lock` refuses a second run; two clones with one key share the 20/min).

**The volumes.** First run is slow; later ones reuse the project's package cache. The venv, the package cache and the claude home are named volumes **per project** (`agent-venv-<dir>-<id>`, `agent-cache-<dir>-<id>`, `agent-claude-home-<dir>-<id>`, see `docker volume ls`), so one project's session cannot plant anything that another project's container runs. Reset one with `docker volume rm agent-cache-<dir>-<id>`. The shared volumes of earlier releases (`agent-venv`, `agent-cache`, `agent-claude-home`) are no longer used; remove them when you like.

**No `~/.ssh` mount.** The agent pushes over HTTPS with `GH_TOKEN`. Keeping keys
out of the container entirely is cleanest.

**Token expiry.** The agent's fine-grained token expires (90 days if you took the
suggestion). Symptom: `git push` fails with `403`. Regenerate and update the
keychain entry.

**File permission errors.** If container-written files show up with odd
ownership, build the image with your user id (a `useradd -u $(id -u)` step in `Dockerfile.agent`), or `chown` the files afterwards: the loop starts the container as the image's `agent` user.

---

## Every stop message and what to do

`run.sh` stops loudly rather than continuing on a bad assumption. Here's each
message.

### `STOPPING: no PR was opened and no commits are visible.`

The agent produced nothing. Almost always the model failing at tool calls (or
a free endpoint that vanished or hit its rate limit).

```
$ jq -r 'select(.type=="tool_use") | .part.tool // .tool // .name' logs/<latest>.jsonl | sort | uniq -c
```

No `bash` or `edit` entries → change the model in `opencode.json`, or let the
loop switch by itself next time: `--fallback-models vendor/a,vendor/b` (it
redoes the item with the next model instead of stopping). Some entries but it
gave up → the item is probably too big; split it in `PLAN.md`.

### `STOPPING: commits exist but no pull request was opened (and pushing from here failed).`

Code was written, the session opened no PR, and the loop's own push also failed. Usually the token.

```
$ docker run --rm -e GH_TOKEN="$(security find-generic-password -s gh-agent -w)" agent gh auth status
```

If that fails, the token expired or lacks Pull requests: write. Regenerate it
(4.2). Then push and open the PR by hand — the work isn't lost.

### `WARNING: the item was not ticked off in PLAN.md`

The loop ticks the item itself when it creates the work branch, so a merged PR
without the tick means the agent reverted it (it decided it had not finished
the item) or a `PLAN.md` merge conflict was resolved against the tick. Without
the tick the next iteration would redo the item, so the loop refuses to
continue. Read the PR; if the item is done, tick it yourself:

```
$ git switch main && git pull
$ # edit PLAN.md, change the item's [ ] to [x]
$ git commit -am "chore: tick completed plan item" && git push
```

### `STOPPING: CI is still failing on PR #N after K automatic fix attempt(s).`

The loop already handed the failing log back to the agent `--ci-retries`
times (default 1). Raise it for flaky-but-fixable stacks, or take over on the
same branch so the existing PR updates:

```
$ git switch $(gh pr view N --json headRefName -q .headRefName)
$ git diff main -- run.sh .agentloop-bin     # nothing? then the branch's run.sh is the one you know
$ ./run.sh --task "CI failed with: <paste the error>. Fix it."
```

Or comment on the PR what is wrong and run `./run.sh --address-review N`.
If the same class of failure keeps happening, your CI and `AGENTS.md`
disagree about what "green" means. Make them identical.

### `STOPPING: the agent labelled PR #N 'blocked'`

The agent got stuck (or found the item wrong) and handed over — nothing
auto-merges a `blocked` PR, so the loop stops at once instead of waiting out
the merge timeout. Read the description: what it tried, what happened, what it
needs. Then fix the item in `PLAN.md`, or reply with review comments and run
`./run.sh --address-review N`.

### `STOPPING: PR #N is out of date with BASE and K automatic sync attempt(s) did not fix it.`

Another PR merged first and the branch could not be synced (conflicts). Merge `origin/BASE` into the branch by
hand, push, then `./run.sh --resume`.

### `STOPPING: a plan was committed but no pull request was opened.`

`--init` or `--replan` committed the plan but could not open its PR (usually a push or `gh` failure). Push the
branch and open the PR by hand, or fix the cause and run the mode again.

### `STOPPING: could not switch to BASE: …`

The loop could not return to the default branch (an untracked file in the way, a failed stash). It stops instead of
stacking the next item on the previous work branch. Fix the tree (`git status`), then start again.

### `STOPPING: PR #N is held for a human (…)`

The risk policy did its job: the PR changes a file the host trusts and runs
(`setup-github.sh`, `run.sh`, `Dockerfile.agent`, `opencode.json`, `.claude/*`, `.mcp.json`,
`.agentloop*`, `profiles/*`, `.github/*`, `scripts/tart-verify.sh`, `gradle-quiet.sh`,
`swift-quiet.sh`: always held, whatever `HUMAN_PATHS` says) or a file matching your
`HUMAN_PATHS`, its plan item says `approve: human`, it is larger than `MAX_PR_LINES`, or
GitHub did not return its labels or files so they could not be checked. The loop did
not label it `automated`, so it will not auto-merge, and left one comment with the
reason. Review it; to let it merge, add the `automated` label yourself. With
`--continue-on-blocked` the run goes on instead of stopping, and the closing box
lists these PRs (exit code 1).

### `✖ agent stopped by watchdog: item token cap reached …` / `… loop detected: the same tool call N times …`

`MAX_ITEM_TOKENS` or `LOOP_REPEAT` ended the session: the item used more tokens than
the cap, or the model repeated one tool call N times in a row. The work branch is
kept (`./run.sh --resume`). Usually the item is too big or too vague (`./run.sh --lint-plan`
says which): split it, or raise the setting if the work was legitimate. No fallback
model is tried after a token cap, because the cap is per item.

### `No item can run: every open item is blocked or waits on one that is not merged.`

With `--continue-on-blocked` or `depends:` lines, every remaining open item is either a
PR that waits for you or depends on one. Merge or close the waiting PRs, or fix the
plan, and run again; items that waited on a merged item run on the next run.
The exit code is 1 when nothing ran in this run (a plan that cannot move must not read as a success); a run that did some work first and then ran out of runnable items exits 0, and a finished plan exits 0.

### `STOPPING: PR #N did not merge.`

Timed out or the PR was closed. Check:

```
$ gh pr view N --json state,mergeStateStatus,labels
```

- `BLOCKED` → a required check hasn't reported. Name mismatch: re-run
  `CHECK=<job-name> ./setup-github.sh`
- `CLEAN` but not merged → auto-merge isn't on. See 4.1.

`./run.sh --doctor` checks labels, auto-merge settings and the token's access
in one go.

### `STOPPING: the agent has added N items this run`

Plan growing faster than it shrinks. Either the items are too broad (each one
uncovers three more) or the model is padding.

```
$ ./run.sh --replan              # prune and consolidate
$ ./run.sh -n 5 --no-discover    # or turn discovery off for a while
```

### `error: image 'agent' not found`

```
$ ./run.sh --build
```

### `⚠ image 'agent' was built from an older Dockerfile.agent`

`Dockerfile.agent` changed since the image was built with `./run.sh --build`
(an update brought a new tool, or you added one). The run continues, but
anything new is missing until you rebuild: `./run.sh --build`.

### `agentloop git guard: push refused — …`

Printed to the agent, not to you: the in-container git guard blocked a force
push, a push to `main`/`master`, or a push carrying one of the container's
secrets. The agent is told how to recover (new commits instead of rewritten
history; remove the secret from the unpushed commits). If a session ends
without a PR because of it, read the log — a refused secret means a key
nearly leaked, and the session transcript shows where it came from.

### `error: Docker is not running`

```
$ colima start
```

### `error: secret 'X' not found`

```
$ security add-generic-password -s X -a "$USER" -w '<secret>'
```

No macOS keychain (Linux, WSL, a CI runner)? Every secret can come from an
environment variable instead — the keychain is tried first, the variable is
the fallback:

| Secret | Variable |
|---|---|
| `openrouter` | `OPENROUTER_API_KEY` |
| `anthropic` | `ANTHROPIC_API_KEY` |
| `codex` | `CODEX_API_KEY` |
| `nvidia` | `NVIDIA_API_KEY` |
| `gh-agent` | `AGENTLOOP_GH_AGENT_TOKEN` |
| `gh-admin` | `AGENTLOOP_GH_ADMIN_TOKEN` |
| `agentloop-notify` | `AGENTLOOP_NOTIFY_URL` |

### `PLAN.md not found`

```
$ ./run.sh --init "<description>"
```

---

## Private repositories on GitHub Free

Mobile apps usually live in private repositories, and GitHub Free gives a private repo **no branch protection, no required status checks and no native auto-merge**. agentloop works there; the merge gate just sits in different places. (Public repos and paid plans keep the server-side gate that `./setup-github.sh` sets up, section 4.1.)

### Where the gate is instead

1. **Local gates in `run.sh`, before a PR is ready (they do not depend on GitHub):**
   - `VERIFY_CMD` runs in Docker after every session: red gives the agent one fix session. If a pull request is already open and the fix session committed without pushing, the loop pushes the commit itself (all three gates: `VERIFY_CMD`, `verify:` and `HOST_VERIFY_CMD`). The profiles set it (`scripts/gradle-quiet.sh build`, `scripts/swift-quiet.sh test`).
   - `HOST_VERIFY_CMD` (optional, set only by you in `.agentloop.local`) runs on your Mac after a green Docker gate: Xcode builds and UI tests in Tart. Still red after the fix session: the PR is labelled `blocked` and the loop stops. It is skipped when the session changed a file the host itself runs (`scripts/tart-verify.sh`, `run.sh`, `Dockerfile.agent`, …, the always-held paths): that code must not run on your Mac before you have looked, and the PR is held for review anyway.
   - The git guard blocks pushes to `main`, force pushes and secret leaks from the agent. It works on Free private repos, where GitHub refuses protection.
2. **CI, Linux only:** one job named `ci` on `ubuntu-latest`. There are no macOS runners: they cost ten times the minutes of Linux on private repos, so Xcode work is verified locally (above), never in CI. The Android proposal (`ci-proposals/ci.yml`) is Linux-only by design. Check GitHub's current free minutes before you add heavy jobs.
3. **The automerge workflow's fallback:** where native auto-merge is unavailable it does not merge at once (that would skip CI). It polls the PR's own check runs and squash-merges only when every one has completed and none failed; a failure leaves the PR open for the loop's CI-fix cycle. The merge itself uses the `AUTOMERGE_TOKEN` secret (the agent token, see 4.2 and 4.3), so release-please still sees the merge.

### What to expect

- `./run.sh --github-setup` prints `WARN branch protection failed (private repo on the Free plan?)`. That is the expected answer here; it still creates the labels and repo settings.
- The fallback needs **at least one check run**: with no CI workflow at all it waits until it times out and leaves the PR open. Keep a `ci` job that always reports (the default `ci.yml` and the Android proposal skip their steps and stay green until the project has code).
- Nothing stops a human from pushing to `main` directly. The guard covers the agent only.
- A pending or absent CI is visible, not enforced: `./run.sh --github-setup --list-checks` shows what `main` requires (on Free: nothing).

### One-time steps for a new private repo

1. `gh repo create NAME --private --clone`, then `install.sh . --profile android` (or `apple`).
2. Create the `AUTOMERGE_TOKEN` repo secret with the agent token (4.2; Contents and Pull requests write; create it under Settings, Secrets and variables, Actions, New repository secret); without it merges still happen, but release-please waits for the next human push.
3. Apply the CI proposal yourself, because the agent may not edit workflows: `git mv -f ci-proposals/ci.yml .github/workflows/ci.yml`, commit and push.
4. `./run.sh --github-setup` (labels and settings; the protection warning is expected), then `./run.sh --doctor`.

## Manual verification (one-time, per machine)

Agent sessions run inside Docker and cannot build images, start Tart VMs or boot emulators. The items below are therefore checked once by a human, per machine, not per app. Once they pass, `run.sh` does all of this automatically for every project.

Quickest path: `./run.sh --selftest android`, `./run.sh --selftest apple` and `./run.sh --selftest apple --xcode` do most of the checks below in one go and write `logs/selftest-NAME.txt`. The list shows what each one proves, so you can also run a step by hand when a selftest fails.

### A. Setup only a human can do (once per machine)

| Step | Command | Success |
|---|---|---|
| Docker VM with room | `colima start --vm-type vz --cpu 4 --memory 8 --disk 100` (no Rosetta needed: both images are native arm64) | `docker info` works; `./run.sh --doctor` shows `docker disk ... % full` below 85% |
| Tart (Apple profile only) | `brew install cirruslabs/cli/tart`; keep **100 GB free** (the base image is 83 GB on disk) | `tart --version` prints a version; `./run.sh --doctor` (with the profile active) shows `tart` and the free space as ✓ |
| Install a profile into a project | `./install.sh /path/to/project --profile android` (or `apple`) | `./run.sh --doctor` in the project has a `profile NAME` section; nothing else to set (the profile is read from the `.agentloop` stamp) |
| Android: apply the CI proposal | `git mv -f ci-proposals/ci.yml .github/workflows/ci.yml`, commit it yourself (the agent may not edit workflows) | the next PR gets a green check named `ci` |
| Apple: let the host verify the UI (optional) | in the project's `.agentloop.local`: `HOST_VERIFY_CMD=scripts/tart-verify.sh -- xcodebuild -scheme App -destination 'platform=iOS Simulator,name=iPhone 17' test`. It runs on your Mac after every green Docker gate: your decision, off by default | `./run.sh --doctor` prints the `host verify:` line; a red command gives the agent one fix session, then the PR is labelled `blocked` |
| This repository's own gate (agentloop developers) | in `.agentloop.local`: `HOST_VERIFY_CMD=./run.sh --selftest all` | items that touch images or Tart scripts are held for your review (the host gate does not run on files the host itself runs) |

### B. Checks (run once, re-run after changing an image or script)

| Check | Command | Success | Record in |
|---|---|---|---|
| Android image builds natively | `./run.sh --selftest android` | `PASS docker build`, `PASS image starts` | Recorded results |
| Arm64 aapt2 works (the reason the Android image carries a pinned community build) | the same selftest: it builds a sample app | `PASS sample project builds`; with `GRADLE_OPTS=` unset the same build fails with `AAPT2 ... Daemon startup failed` | Recorded results |
| Roborazzi screenshot tests (no emulator) | build a Compose + Robolectric + Roborazzi sample in the image (see the `agentloop-android-ui-tests` skill for the versions) | `recordRoborazziDebug` writes a PNG, `verifyRoborazziDebug` passes unchanged and fails after a UI change | the skill |
| Swift image builds | `./run.sh --selftest apple` | `PASS docker build` (includes a `swift build` and `swift test` smoke test), `PASS image starts` | Recorded results |
| Tart base image | the first `./run.sh --selftest apple` clones `ghcr.io/cirruslabs/macos-tahoe-xcode:latest` as `agentloop-base` (large download, progress shown); by hand: `tart clone ghcr.io/cirruslabs/macos-tahoe-xcode:latest agentloop-base` | `tart list --source local` shows `agentloop-base` | Recorded results |
| Tart verify run | `./run.sh --selftest apple`, or by hand `scripts/tart-verify.sh` in a SwiftPM project | `PASS tart sample`, `PASS no leftover VM`; `tart list --source local -q` shows only `agentloop-base` | Recorded results |
| Xcode build and UI tests | `./run.sh --selftest apple --xcode` | `PASS xcode sample`: iOS simulator and macOS unit + UI tests pass | Recorded results |
| Interruption cleanup | start `scripts/tart-verify.sh -- sleep 300`, press Ctrl-C | exit code 130 and `tart list --source local -q` shows no `agentloop-run-*` VM | none (covered by loop-test) |
| Docker disk warning | `./run.sh --doctor` | `docker disk N% full`; warning from 85%, failure from 95% (free space: `docker builder prune -f`, `docker image prune -f`) | none |
| Android emulator (optional) | `colima stop && colima start --vm-type vz --nested-virtualization --arch aarch64`, then `./run.sh --selftest android --emulator` (or by hand `docker run --rm --privileged agent-android ls -l /dev/kvm`) | `/dev/kvm` exists and an arm64 emulator image boots (`adb wait-for-device shell getprop sys.boot_completed` returns 1) | Recorded results: go or no-go, Mac model, macOS version |

If a check fails, paste the last 30 lines of its output into the pull request and leave the plan item unchecked.

### Recorded results: bash loop vs Go loop

Parity run of 2026-12-31 on the trial project (private repository, taskbox, OpenCode with NVIDIA NIM `nemotron-3.5-super`),
six small items of one milestone: the first three run by the bash loop, the other three by the Go binary on the same machine.

| Loop | Item | Result | Minutes | Tokens | CI-fix sessions |
|---|---|---|---|---|---|
| bash | `clear-done` command | merged | 3.2 | 0.77 M | 0 |
| bash | `rename ID TEXT` command | merged | 2.6 | 0.48 M | 0 |
| bash | `count` command | merged | 2.3 | 0.45 M | 0 |
| Go | `reopen ID` command | merged | 3.3 | 0.79 M | 0 |
| Go | `first` command | merged | 2.5 | 0.48 M | 0 |
| Go | `last` command | merged | 4.1 | 0.96 M | 0 |

Same flow, same messages, same outcomes: 3 of 3 merged on each side, no stop, no fix session. The items differ, so minutes and
tokens are not a benchmark, they show the same range. The checks behind the cutover: `tests/loop-test.sh` (the end-to-end scenarios) passes with the
Go binary serving every mode, and `tests/parity/diff.sh`, which records every `run.sh` invocation
of the suite under both implementations (arguments, exit code, output, history, `docker`, `gh` and engine call logs, git graph),
reports **0 unexplained differences in 2802 files** (before the bash loop was retired).

### Recorded results

Mac mini or MacBook with **Apple M5, 32 GB, macOS 27.3**; Docker 29.10 on colima 0.10.3 (vz, no Rosetta); Tart 2.43.0. 2026-12-22.

| Check | Result |
|---|---|
| Android image | native arm64 (no Rosetta, no emulation); `./run.sh --selftest android` PASS with the sample app (needs the pinned community arm64 aapt2); Robolectric 4.18.1 + Roborazzi 1.32.0 screenshot tests pass (4.14.x does not run on arm64 Linux) |
| Swift image | Swift 6.2.1 on Ubuntu 24.04 arm64; `./run.sh --selftest apple` PASS |
| Tart base image | `ghcr.io/cirruslabs/macos-tahoe-xcode:latest`, cloned as `agentloop-base`: **83 GB on disk** (140 GB virtual), about 155 GB under `~/.tart` with the OCI cache entry; Xcode 27.2, Swift 6.4.2, iOS 27.2 simulator runtime, guest macOS 26.6.2; VM default 4 CPUs / 8 GB |
| `tart-verify.sh` | sample SwiftPM package `swift test`: **60 s** per run once the base exists (clone, boot, copy, test, delete); no VM left behind; failure keeps the exit code; Ctrl-C/SIGTERM deletes the VM |
| `./run.sh --selftest apple --xcode` | **160 s**: XcodeGen is installed with brew (about 20 s), then `xcodebuild test` on the iPhone 17 simulator (unit + XCUITest, about 90 s) and on macOS (unit + XCUITest); all pass |
| Android emulator (`--selftest android --emulator`) | **NO-GO** on a native arm64 image. Nested virtualization works (`/dev/kvm` exists in a privileged container after `colima start --vm-type vz --nested-virtualization`, M5 and macOS 27.3), but Google publishes the `emulator` package for Linux x64, macOS and Windows only: the image's `sdkmanager` cannot install it (`Failed to find package 'emulator'`, confirmed against the repository manifest). The x86-64 emulator would need QEMU emulation, which already hung on this machine. Untried: Cuttlefish. Robolectric + Roborazzi stay the only UI feedback for the Android profile; real-device or emulator checks run on the Mac host (Android Studio's emulator is native arm64 there) as a human step. |

What the Xcode run taught (also in the skills):
- XCUITest works in the headless VM with no extra permissions, on iOS and on macOS.
- On macOS a SwiftUI `Text` exposes its string as the element's `value`; its `label` is empty (the first macOS run failed on that assertion, not on the environment).
- The VM has network access, so `brew install xcodegen` works; the image already has tuist, swiftlint and xcbeautify but not XcodeGen.
- Docker disk: after the Android and Swift images the Docker VM was 70% full; `--doctor` warns from 85%.

### First real run: a small CLI built end to end

The first run with a real model on a real repository (2026-12-29): a Python command-line task manager ("taskbox", standard library only) in a new **private repository on GitHub Free**, built from an eleven-item plan by **OpenCode with NVIDIA NIM `nemotron-3.5-super-vl-120b-a12b`** (`SMALL_MODEL` `nemotron-3.5-lightning-30b-a3b`), local gate `VERIFY_CMD=uv run ruff check . && uv run pytest -q`, Docker 29.10 on colima. Two items used the optional lines: `verify:` on two items and `role:` (tester, docs, analyst) on three.

| Measure | Result |
|---|---|
| Items merged | 14 of 14: the 11 plan items plus 3 items the analyst role appended to the plan, which the loop then did as well (one run stopped on a `blocked` PR and was continued with `--resume`) |
| Time per item | 2.2 to 6.4 minutes, mean 3.9 (session start to merged PR) |
| Tokens per item | 0.26 to 0.72 million session tokens, 5.7 million over the merged attempts; NIM reports no cost, so every cost column reads $0 |
| CI fix sessions | 0 (the one red PR was caused by the loop, see the second finding) |
| Merge gate | branch protection is unavailable on a private Free repository (`--github-setup` says so); the automerge fallback, watching CI, merged every PR |
| Roles | the tester role found a real defect (a read-only data file was silently overwritten because `os.replace` ignores the file mode) and opened a `blocked` PR as designed; the analyst role appended findings as plan items and changed no code |

What the run taught, each with the plan item that fixes it (Milestone 12):
- **PR titles were branch names.** `gh pr create --fill` on a branch with two commits (the loop's tick commit and the agent's commit) uses the branch name, and squash merge made that the commit on `main`, so release-please would see no `feat` or `fix`. Fix: a Conventional Commit title check when the loop labels the PR.
- **A fix session committed but did not push.** After the verify gate failed, the one fix session repaired the code and committed, but the PR was already open and the model did not push, so CI stayed red while the local gate was green. Fix: the loop pushes after every fix session.
- **`--set` is for one run.** `./run.sh --set KEY=VALUE` applies the value and then starts the loop; nothing is saved. Fix: `--save` (done).
- **`install.sh --model nvidia-nim/...` produced `openrouter/nvidia-nim/...`.** The installer assumed every id is an OpenRouter id. Fix: leave provider-qualified ids alone.
- **`--doctor` could not check a NIM model** (it printed "not an OpenRouter model, not checked"). Fix: ask NIM's model list. (done)
- **One `blocked` PR stopped the loop** with seven items waiting. Fix: `--continue-on-blocked` and `depends:` (done).

Practical notes from the same run: a plan file that opens with an HTML comment must keep its closing `-->`, otherwise GitHub renders nothing of it (the loop reads the file line by line and is unaffected); give the agent image time on the first `--build` (it is shared by all projects on the machine); run the loop as a tracked background job when something else is waiting for its end.

### Second real run: the Milestone 12 to 15 features

Same repository and model, 2026-12-30, after the features the first run called for. Settings: `ESCALATE_MODEL` (NVIDIA NIM `nemotron-3-ultra-550b-a55b`), `MAX_ITEM_TOKENS=3000000`, `HUMAN_PATHS=README.md`, `MAX_PR_LINES=600`, `LOOP_REPEAT` at its default 8, run with `--continue-on-blocked`; a milestone of seven items (one vague, one `approve: human`, one `depends:` on it, one that documents in the README, one with a `verify:` line).

| What was exercised | Result |
|---|---|
| `--save` | wrote four settings to `.agentloop.local`, nothing else ran |
| `--doctor` NIM check | `nvidia/nemotron-3.5-super-vl-120b-a12b: listed on NVIDIA NIM` against the live endpoint (the escalation model was not checked yet: fixed afterwards) |
| `--lint-plan` | on the small NIM model it flagged exactly the vague item ("Improve the CLI.") with a concrete rewrite; it also added a summary sentence and repeated its line (the prompt now forbids both) |
| `--coverage SPEC.md` | listed the spec ids that no plan item or test mentioned |
| Conventional PR titles | every PR the loop labelled got a `feat:`, `fix:` or `test:` title; PRs held for a human kept the branch name (fixed afterwards: they now get the title too) |
| `approve: human` and `HUMAN_PATHS` | the migration PR and the README PR were not labelled `automated`, each got one comment naming the reason, CI went green and they waited |
| `--continue-on-blocked` and `depends:` | the loop went on past both held PRs, skipped the item that depended on the migration, did the remaining item and a follow-up the agent discovered, then listed the held PRs and exited 1; after the held PRs were approved by hand (label added) a second run did the dependent item |
| Escalation, token cap, loop detector, size guard | configured but not triggered: no verify or CI failure, no session over 3 million tokens, no repeated call, no PR over 600 lines |

What it taught beyond the fixes: `HUMAN_PATHS=README.md` holds *every* item that documents a feature, which is the policy working but is a lot of waiting; a discovered plan item can duplicate work another PR already did (the second README PR conflicted and was closed by hand).

### Measuring a change: the benchmark

`scripts/bench.sh` runs the same plan every time, so a change to a prompt, a
loop setting or a model can be compared. The fixture is `tests/bench/taskbox`:
the eleven-item plan of the first real run above (a small Python command-line
task manager; two items with a `verify:` line, three with a role).

```
scripts/bench.sh --dry-run --repo OWNER/NAME --model ID     # show the steps, do nothing
scripts/bench.sh --repo OWNER/NAME --model ID [--engine NAME] [--small-model ID] [--items N]
scripts/bench.sh --table logs/history.tsv                   # the table of a finished run
```

`--repo` must be an **empty** repository you made for this (private is best): the
script clones it, installs agentloop from the checkout, saves the settings with
`--save`, pushes the fixture to `main`, runs `./run.sh --github-setup` and then the
plan, and prints per item the result, PR, minutes, tokens, sessions and CI fix
sessions (an item tried more than once is one row: its latest result, the sum of
its effort), a summary line and a line to paste by hand into Recorded results. It
needs the model key and the Docker image like any run, uses real pull requests in
that repository and never runs in CI. `--table` also reads the `history.tsv` of any
other run (only plan items count).

### One command: `--selftest`

`./run.sh --selftest NAME` checks an installed profile on this machine: the host tools in its `NEED_CMDS`, a throwaway `docker build` (with the profile's `PLATFORM`), a smoke `docker run`, and `tart list` when the profile needs `tart`. `--selftest android --emulator` also records GO or NO-GO for the Android emulator (it never fails the selftest). It prints PASS/FAIL per step and writes `logs/selftest-NAME.txt`; `--doctor` warns when a profile was never verified or its last run failed. `--selftest all` checks every installed profile and skips the rest, so `HOST_VERIFY_CMD=./run.sh --selftest all` is safe to enable early.

## Deriving a PLAN.md from a product spec (Android and Apple)

When both plans exist, `./run.sh --coverage SPEC.md --against ../other-repo/PLAN.md` lists the spec ids that no plan item or test mentions and the ids planned on one platform only.

An app for two platforms lives in two repositories, each with its own `PLAN.md`. Both come from one product spec (`docs/product-spec-template.md`, copied into each repo as `SPEC.md`): the spec says **what** the app does, each plan says **how and in which order** that platform builds it.

### 1. Write the spec once, copy it twice

Fill in `SPEC.md` (features with IDs `F-01`..., API contract `API-01`..., design tokens, acceptance criteria), then copy it unchanged into the Android repo and the Apple repo. Keep the open questions section honest: an agent that meets an undecided point must stop with a `blocked` PR, not guess.

### 2. Let the agent draft each plan from the spec

In each repo, after `install.sh --profile android` (or `apple`):

```bash
./run.sh --init "Read SPEC.md. Write PLAN.md for this platform: Milestone 1 project skeleton, design tokens and theme; Milestone 2 API client and models from the API contract; then one milestone per group of features in spec order; last a milestone for accessibility, localization and polish. One pull request per item. Every item names the spec IDs it implements (F-xx, API-xx) and turns the acceptance criteria into tests."
```

Read the generated plan before you run it. A good item looks like this (the same feature, per platform):

```markdown
- [ ] Implement F-01 sign in (API-01): login screen, view model and session storage
  - acceptance: the two Given/When/Then cases of F-01, each as a test
  - tokens: color.primary, color.error, type.body, space.3
```

- **Android:** repository and view model with unit tests first, then the Compose screen with a Roborazzi screenshot test.
- **Apple:** the logic in the Swift package with tests first, then a thin SwiftUI view (its UI test runs on the host in the Tart VM; see Manual verification).

### 3. Keep the two plans in sync

- **One change path:** edit `SPEC.md` in BOTH repos in the same sitting, with the same commit message, then add plan items for the change to both plans (`./run.sh --task` for small changes, or append a `- [ ]` item that names the spec ID).
- **Check the copies:** `diff android-repo/SPEC.md apple-repo/SPEC.md` must print nothing.
- **Check coverage:** the IDs each plan mentions, side by side:

  ```bash
  for r in android-repo apple-repo; do echo "$r:"; grep -o 'F-[0-9][0-9]*\|API-[0-9][0-9]*' "$r/PLAN.md" | sort -u | tr '\n' ' '; echo; done
  ```

  An ID in one list but not the other is a feature one platform has not planned yet.
- The platforms do not have to finish a feature at the same time; the spec IDs make the difference visible. Do not let one repo's `PLAN.md` be copied into the other: the build order and the technical items differ.

## Writing a profile

A profile adapts agentloop to a platform (Android, Apple, ...). It is a directory in the agentloop source, `template/profiles/NAME/`, installed with `install.sh --profile NAME`:

| File in `template/profiles/NAME/` | Installed as | What it does |
|---|---|---|
| `profile.env` | `profiles/NAME.env` | `KEY=VALUE` defaults for any setting (`PLATFORM`, `DOCKER_MEMORY`, `CACHE_VOLUMES`, `NEED_CMDS`, `NEED_DISK_GB`, `VERIFY_CMD`, ...). Only fills keys you did not set; `.agentloop.local` and flags win. It may not set `HOST_VERIFY_CMD` (that runs outside Docker). |
| `Dockerfile.agent` | `Dockerfile.agent` | Replaces the default image (a user file: `--update` keeps your edits). |
| `AGENTS.section.md` | appended to `AGENTS.md` once | Platform rules for the agent, between `agentloop-profile:NAME` markers. |
| `skills/*/SKILL.md` | `.agents/skills/` | Managed skills for the platform. |

To verify a profile on a machine, run `./run.sh --selftest NAME`. Set `NEED_CMDS` and `NEED_DISK_GB` in `profile.env` so `--doctor` and the selftest check the host first. Add every new file to `MANAGED_FILES` or `USER_FILES` in `install.sh` and assert it in `tests/install-test.sh`.

### The `windows` profile (not implemented)

There is no `windows` profile yet, on purpose: this section only marks the extension point. A Windows profile would follow the table above. The parts that need design first:

- The agent runs in a Linux container, so a Windows build needs a Windows host step. That fits `HOST_VERIFY_CMD` and `NEED_CMDS` (the way the Apple profile uses Tart), not the container.
- `run.sh` is a bash shim that starts a Go binary built for macOS and Linux (arm64 and amd64; the loop test runs on Ubuntu in CI); on a Windows host it means WSL2 with the project inside the WSL filesystem, which is untested. Native PowerShell is not supported.

Until someone builds it, `install.sh --profile windows` correctly fails with "no profile 'windows'".

## Quick reference

### Daily commands

```bash
./run.sh                      # next item
./run.sh -n 5                 # next five
./run.sh -n all --notify      # until the plan is done; notify at the end
./run.sh --next               # what's next (free, no API calls)
./run.sh --task "fix X"       # one-off, ignores PLAN.md (also how scheduled chores run)
./run.sh --issue 42           # one-off from a GitHub issue
./run.sh --address-review 17  # work through review comments on PR #17
./run.sh --replan             # restructure the plan
./run.sh --stop               # (other terminal) finish this item, then stop
./run.sh --resume             # carry on with the work branch a failed run kept
./run.sh --doctor             # can a run start?
./run.sh --lint-plan          # which open plan items are too vague or too big?
./run.sh --coverage SPEC.md   # spec ids no plan item or test mentions
./run.sh --report             # what did the loop do, what waits for me?
./run.sh --stats              # how are runs going, per model?
./run.sh --save KEY=VALUE     # keep a setting in .agentloop.local (--set: this run only)
./run.sh --watch-issues bug   # turn labelled issues into PRs, one at a time
./run.sh --skills             # what can sessions load?
./run.sh --build              # rebuild the image after Dockerfile changes
./run.sh --reindex            # rebuild the graph
./run.sh --help               # all flags
```

### Files you edit

| File | When |
|---|---|
| `PLAN.md` | Adding work, fixing order, pruning |
| `.agentloop.local` | Per-machine settings (use `./run.sh --save`) |
| `.agents/roles/<name>.md` | A role a plan item can pick with `role:` |
| `AGENTS.md` → Project reference | Commands changed |
| `.agents/skills/<name>/SKILL.md` | A procedure every session should know (not `agentloop-*`) |
| `opencode.json` | Changing model or guardrails |
| `Dockerfile.agent` | Agent needs a new tool (then `./run.sh --build`) |
| `.github/workflows/ci.yml` | CI changed |

### Files you don't touch

| File | Why |
|---|---|
| `run.sh` and `.agentloop-bin/agentloop` | A short shim and the verified Go binary; both replaced by `--update` |
| `setup-github.sh` | Run once, done |
| `automerge.yml` | Works as-is |
| `release.yml` | Yours: set `release-type` once |
| `.agents/skills/agentloop-*` | Replaced on every update — copy one under a new name to customise it |

### Health check in one command

```bash
./run.sh --doctor   # can a run start? (docker, image, secrets, token, labels, models)
./run.sh --stats    # how are the runs going? (merged, first-try CI, empty sessions, cost)
./run.sh --report   # what did the loop do, and what waits for you? (held and blocked PRs)
./run.sh --next     # where does the plan stand?
```

Plus `gh pr list --label blocked` (host gh) for the PRs that need you —
`--doctor` counts those too.

---

## Later: reuse the same image in CI

Push `Dockerfile.agent` to GHCR and CI runs in the identical environment, which
eliminates the whole "works locally, fails in CI" category:

```yaml
jobs:
  ci:
    runs-on: ubuntu-latest
    container: ghcr.io/<user>/agent:latest
    steps:
      - uses: actions/checkout@v4
      - run: uv run ruff check . && uv run pytest -q
```

Later still, you can run the agent itself inside GitHub Actions with OpenCode's
`/oc` bot (`opencode github install`). The same `opencode.json` and `AGENTS.md`
apply there, so this setup doesn't lock you in.

---

## References

- [OpenCode — permissions](https://opencode.ai/docs/permissions/)
- [OpenCode — config](https://opencode.ai/docs/config/)
- [OpenCode — MCP servers](https://opencode.ai/docs/mcp-servers/)
- [OpenCode — CLI (`run`, `--format json`)](https://opencode.ai/docs/cli/)
- [OpenCode — rules / AGENTS.md](https://opencode.ai/docs/rules/)
- [OpenCode — models & tool calling](https://opencode.ai/docs/models/)
- [Graphify — repository](https://github.com/Graphify-Labs/graphify)
- [Graphify — docs](https://graphify.com/docs)
- [Graphify — MCP tool reference](https://graphify.com/docs/mcp-tools)
- [Graphify — PyPI (`graphifyy`)](https://pypi.org/project/graphifyy/)
- [OpenRouter — models with tool calling](https://openrouter.ai/collections/tool-calling-models)
- [OpenRouter — free models](https://openrouter.ai/collections/free-models)
- [GitHub — branch protection API](https://docs.github.com/en/rest/branches/branch-protection)
- [release-please action](https://github.com/googleapis/release-please-action)

# Plan

<!--
  This file is the agent's queue AND its notebook.

  `./run.sh` finds the first unchecked item, hands that exact text to the
  agent, and the agent ticks it off in the same pull request. While working,
  the agent may APPEND newly discovered work — to the end of the milestone it
  belongs to, or to "## Discovered" below. It may never delete, reorder or
  reword an existing item.

  Format rules — `run.sh` parses these lines, so keep them exact:
    · headings:  ## Milestone N: name
    · todo:      - [ ] text
    · done:      - [ ] text
    · details:   lines indented two spaces right under an item — constraints,
                 edge cases, acceptance criteria. The session doing the item
                 receives them; a blank line ends them.
    · routing:   a detail line "engine: claude" and/or "model: vendor/x"
                 runs that one item on another engine/model (it is not shown
                 to the session). Needs that engine's keychain entry.

  Writing good items is the highest-leverage thing you do here:
    · One pull request per item. If it needs two PRs, split it.
    · Independently testable. If you can't test it, it's not an item.
    · Ordered. Each item may only depend on items above it.
    · Written as an instruction, not a topic.
        good: "Add config loading from environment variables with validation"
        bad:  "Config"

  Starting a new project? Don't write this by hand:
      ./run.sh --init "what you're building, constraints, stack"
  The agent drafts the plan, opens a PR labelled `plan`, and stops so you can
  review it. Reviewing the plan is where your judgement pays off.

  Plan grown messy after a few dozen items? Tidy it up:
      ./run.sh --replan
  That is the only mode allowed to promote, split, reorder and delete items.

  Delete this comment block once you have real content.
-->

## Milestone 1: Core

- [ ] Scaffold the Python project: pyproject.toml (uv, ruff, pytest; package `taskbox` under src/taskbox), a `taskbox --version` entry point, one passing test, and a committed uv.lock
  - Python 3.12, standard library only at runtime; ruff and pytest as dev dependencies
  - verify: uv run taskbox --version
- [ ] Add a Task dataclass (id, title, done, created) and an in-memory TaskStore with add, list, get, complete and delete, with unit tests
  - ids are increasing integers starting at 1 and are never reused after a delete
  - unknown ids raise a TaskNotFound error
- [ ] Persist the store as JSON: path from the TASKBOX_FILE environment variable, default ~/.taskbox.json; atomic write (temp file, then rename); a corrupt file gives a clear error instead of a traceback
  - tests use tmp_path, never the real home directory

## Milestone 2: Command line

- [ ] Add `taskbox add TITLE` and `taskbox list` (argparse subcommands), list prints `ID [x| ] TITLE`, exit code 0 on success
  - verify: export TASKBOX_FILE="$(mktemp)"; rm "$TASKBOX_FILE"; uv run taskbox add "write docs" && uv run taskbox list | grep -q "write docs"
- [ ] Add `taskbox done ID` and `taskbox rm ID`; an unknown id prints an error to stderr and exits with code 1
- [ ] Add tags: `taskbox add TITLE --tag work` (repeatable) and `taskbox list --tag work`
  - tags are lower-cased and de-duplicated
- [ ] Add due dates: `taskbox add TITLE --due 2026-01-31`, `taskbox list --overdue`, and a clear error for an invalid date

## Milestone 3: Quality and output

- [ ] Add edge-case tests for TaskStore and the CLI: empty title, very long title, unicode titles, concurrent writes to the same file, a read-only data file
  - role: tester
- [ ] Add `taskbox export --format json|csv` writing to stdout, with tests for both formats and for an empty store
- [ ] Write README.md with install, usage examples for every command, and the TASKBOX_FILE variable
  - role: docs
- [ ] Review the whole code base for missing error handling and unclear messages; do not change code, write the findings in the PR description and append at most three new plan items
  - role: analyst

## Discovered

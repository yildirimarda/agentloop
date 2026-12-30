## Project reference

- Tests:        `uv run pytest -q 2>&1 | tail -30`
- Lint:         `uv run ruff check .`
- Format:       `uv run ruff format .`
- Dependencies: `uv sync` / `uv add <package>` (commit `uv.lock`)
- Source:       `src/taskbox/`
- Tests dir:    `tests/`
- App:          `taskbox`, a small command-line task manager (Python 3.12, standard library only).

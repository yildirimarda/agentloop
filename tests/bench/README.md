# Benchmark fixture

`taskbox/` is the plan the first real end-to-end run used: a small Python
command-line task manager built from eleven items (two with a `verify:` line,
three with a role: tester, docs, analyst). It exists so that a change to the
loop, a prompt or a model can be compared on the same work.

Run it with `scripts/bench.sh` (needs an empty private GitHub repository, a
model key and the Docker image; it never runs in CI). `--dry-run` shows the
steps without doing anything, `--table logs/history.tsv` prints the result
table of a finished run.

Files: `taskbox/PLAN.md` (the plan, all items open), `taskbox/AGENTS.reference.md`
(the "Project reference" section for AGENTS.md), `taskbox/VERIFY_CMD` (the local
gate used for the run).

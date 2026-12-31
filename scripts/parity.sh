#!/usr/bin/env bash
# docs/PARITY.md: one row per ticked plan item (Milestones 1 to 15) and per line of
# docs/INVENTORY.md, saying where it goes in the Go port (docs/GO-MIGRATION.md).
#   scripts/parity.sh --sync     add rows for new items and inventory lines (keeps edited rows)
#   scripts/parity.sh --check    exit 1 on a missing row, an unknown class or status, or a
#                                "not-moving" row without a reason
#   scripts/parity.sh --status   counts per status and class
#   scripts/parity.sh --mark REGEX STATUS COVERED [NOTES]
#                                set status, "covered by" and notes on every row whose key matches
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
exec python3 -I - "$ROOT" "${@:---check}" <<'PY'
import os, re, sys
root, mode = sys.argv[1], sys.argv[2]
rest = sys.argv[3:]
PLAN, INV, OUT = (os.path.join(root, p) for p in ("PLAN.md", "docs/INVENTORY.md", "docs/PARITY.md"))
CLASSES = {"behaviour", "docs", "bash-only", "tooling"}
STATUSES = {"open", "ported", "not-moving"}
ITEMS = {  # short label -> the Milestone 16 item that owns it
 "config": "Port settings", "args": "Port argument parsing and --help", "plan": "Port the plan parser",
 "history": "Port history, --stats and --report", "modes": "Port --coverage, --skills, --lint-plan",
 "doctor": "Port the host preconditions", "exec": "Port process execution", "secrets": "Port secrets and the git guard install",
 "github": "Port the GitHub layer", "gitops": "Port git operations", "engines": "Port the engine command lines",
 "streams": "Port the stream parsers", "limits": "Port rate limits and transient errors", "session": "Port the session runner",
 "prflow": "Port the PR flow", "gates": "Port the verify gates and review", "oneoff": "Port the one-off modes",
 "loop": "Port the plan loop", "watch": "Port the long-running modes", "-": "-",
}
SECTION_ITEM = [  # (substring of the section title, label)
 ("Settings", "config"), ("Argument parsing", "args"), ("Helpers", "exec"), ("Skills", "modes"), ("Run accounting", "history"),
 ("Dry run", "plan"), ("Graceful stop", "session"), ("Stats", "history"), ("Report", "history"), ("Coverage", "modes"),
 ("Docker wrappers", "exec"), ("Git guard", "secrets"), ("Image build", "exec"), ("Selftest", "doctor"), ("Doctor", "doctor"),
 ("Cheap guards", "doctor"), ("Preflight", "doctor"), ("Rate limits", "limits"), ("Transient", "limits"), ("Per-item routing", "plan"),
 ("Prompt fragments", "oneoff"), ("Text from GitHub", "github"), ("One-off flow", "oneoff"), ("One-shot modes", "oneoff"), ("Plan loop", "loop"),
]
KIND_ITEM = {"Flags": "args", "Settings": "config", "Item outcomes": "prflow", "Environment": "secrets", "Messages": "session"}

def plan_rows():
    rows, on = [], False
    for line in open(PLAN, encoding="utf-8"):
        if line.startswith("## Milestone 16"): break
        m = re.match(r"- \[x\] (.*)", line)
        if m:
            t = m.group(1).strip()
            rows.append((("plan: " + t[:90]).replace("|", "/").rstrip(), t))
    return rows

OVERRIDE = [  # (start of the item text, class, Go item): where the keyword rules guess wrong
 ("Add Codex CLI as a third engine", "behaviour", "engines"), ("Read the last line of .agentloop.local", "behaviour", "config"),
 ("Make an installed profile active", "behaviour", "config"), ("Add PROFILE (default", "behaviour", "config"),
 ("Make `--doctor` check a NVIDIA NIM", "behaviour", "doctor"), ("Add a risk policy", "behaviour", "prflow"),
 ("Add apple.env profile defaults", "tooling", "-"), ("Make Gradle builds fit", "tooling", "-"),
 ("Print a unified diff summary", "tooling", "-"), ("Add a `windows` profile stub", "tooling", "-"),
]

def classify_plan(t):
    for pre, c, i in OVERRIDE:
        if t.startswith(pre): return c, i
    l = t.lower()
    def has(*w): return any(x in l for x in w)
    if has("shellcheck", "bash 3.2", "last line of .agentloop.local", "dry-run assertion", "per-engine smoke tests"):
        return "bash-only" if has("shellcheck", "bash 3.2") else "tooling", "-"
    if has("document", "docs/", "readme", "record the first real run", "write a ten-minute", "manual verification", "log of the work", "derivation helper", "product-spec template", "private-repo"):
        if not has("run.sh") or has("document ", "readme", "log of the work", "write a ten"): return "docs", "-"
    if has("install.sh", "--uninstall", "--only", "--profile name", "windows` profile stub", "dockerfile", "android.env", "gradle-quiet", "swift-quiet", "tart-verify", "ci-proposals", "ship portable agent skills", "add skills agentloop", "ship the full set", "template/profiles", "agents.md reference", "edit/write deny rules", "end-to-end loop test", "android scenario", "stub `tart`", "benchmark harness", "emulator", "roborazzi", "sample-project", "first real xcodebuild", "multi-arch", "pre-warm", "named cache volumes"):
        if not has("`--selftest", "--doctor"): return "tooling", "-"
    guess = [("rate", "limits"), ("rpm/", "limits"), ("--stats", "history"), ("history.tsv", "history"), ("--report", "history"), ("--coverage", "modes"),
             ("--skills", "modes"), ("lint-plan", "modes"), ("--doctor", "doctor"), ("--build", "doctor"), ("--selftest", "doctor"), ("verify", "gates"),
             ("--review", "gates"), ("git guard", "secrets"), ("secrets", "secrets"), ("--watch", "watch"), ("--stop", "session"), ("--notify", "loop"),
             ("--max-cost", "loop"), ("--resume", "loop"), ("task position", "loop"), ("continue_on_blocked", "loop"), ("depends", "plan"), ("detail", "plan"),
             ("route single items", "plan"), ("role", "plan"), ("--issue", "oneoff"), ("--task", "oneoff"), ("replan", "oneoff"), ("fallback-models", "limits"),
             ("pr ", "prflow"), ("pull request", "prflow"), ("risk policy", "prflow"), ("token cap", "session"), ("loops", "session"), ("caffeinate", "session"),
             ("keep the mac awake", "session"), ("escalate", "limits"), ("--set", "config"), ("setting", "config"), ("profile", "config"), ("default branch", "gitops"),
             ("--github-setup", "watch"), ("small_model", "engines"), ("cached prompt tokens", "streams"), ("engine", "engines"), ("knowledge graph", "oneoff"),
             ("plan.md", "plan"), ("resume", "loop"), ("platform", "exec"), ("docker", "exec")]
    for k, v in guess:
        if k in l: return "behaviour", v
    return "behaviour", "loop"

def inv_rows():
    rows, kind, sec = [], "", ""
    for line in open(INV, encoding="utf-8"):
        line = line.rstrip("\n")
        if line.startswith("## "): kind = line[3:].split(" (")[0].split(" ")[0] if not line.startswith("## Item") and not line.startswith("## Environment") else line[3:].rsplit(" (",1)[0]; sec = ""; continue
        if line.startswith("### "): sec = line[4:]; continue
        if line.startswith("- "):
            label = KIND_ITEM.get(next((k for k in KIND_ITEM if kind.startswith(k)), ""), None)
            if kind.startswith("Functions"):
                label = next((v for k, v in SECTION_ITEM if k in sec), "loop")
            key = ("inv:" + (sec[:24] if sec else kind[:14]) + ": " + line[2:].replace("`", "").replace("|", "/")[:100]).rstrip()
            rows.append((key, label or "loop"))
    return rows

def load():
    rows = {}
    if os.path.exists(OUT):
        for line in open(OUT, encoding="utf-8"):
            if line.startswith("| plan:") or line.startswith("| inv:"):
                c = [x.strip() for x in line.strip().strip("|").split(" | ")]
                if len(c) >= 6: rows[c[0]] = c[:6]
    return rows

NOTE = {"docs": "documentation; rewritten by the documentation item", "bash-only": "specific to bash, nothing to port",
        "tooling": "shell script or file that ships unchanged (installer, profiles, container scripts, tests)"}
want = []
for key, t in plan_rows():
    cls, item = classify_plan(t)
    want.append((key, cls, item))
for key, item in inv_rows(): want.append((key, "behaviour", item))
have = load()
if mode == "--mark":
    pat, status, covered = re.compile(rest[0]), rest[1], rest[2]
    notes = rest[3] if len(rest) > 3 else None
    if status not in STATUSES: sys.exit("unknown status " + status)
    n = 0
    for k, r in have.items():
        if pat.search(k):
            r[4], r[3] = status, covered.replace("|", "/")
            if notes is not None: r[5] = notes.replace("|", "/")
            n += 1
    if n == 0: sys.exit("no row matches " + rest[0])
    out = open(OUT, encoding="utf-8").read().split("\n")
    for i, line in enumerate(out):
        if line.startswith("| plan:") or line.startswith("| inv:"):
            key = line.strip().strip("|").split(" | ")[0].strip()
            if key in have: out[i] = "| " + " | ".join(have[key]) + " |"
    open(OUT, "w", encoding="utf-8").write("\n".join(out))
    print(f"marked {n} rows")
elif mode == "--sync":
    out = ["# Parity of the Go port", "",
           "Generated and kept by `scripts/parity.sh` (see GO-MIGRATION.md). One row per ticked item of",
           "Milestones 1 to 15 and per line of INVENTORY.md. **Status:** `open` (not ported yet), `ported`",
           "(a Go test and the loop-test scenarios named under *Covered by* pass), `not-moving` (needs a",
           "reason). **Go item** is the Milestone 16 item that owns it: " + "; ".join(f"`{k}` = {v}" for k, v in ITEMS.items() if k != "-") + ".", "",
           "| Key | Class | Go item | Covered by | Status | Notes |", "|---|---|---|---|---|---|"]
    for key, cls, item in want:
        r = have.get(key)
        if r is None:
            st = "open" if cls == "behaviour" else "not-moving"
            r = [key, cls, item, "", st, NOTE.get(cls, "") if st == "not-moving" else ""]
        out.append("| " + " | ".join(r) + " |")
    open(OUT, "w", encoding="utf-8").write("\n".join(out) + "\n")
    print(f"wrote {OUT} ({len(want)} rows)")
else:
    bad = []
    keys = {k for k, _, _ in want}
    for k in sorted(keys - set(have)): bad.append("missing row: " + k)
    for k, r in have.items():
        if r[1] not in CLASSES: bad.append(f"unknown class '{r[1]}': {k}")
        if r[4] not in STATUSES: bad.append(f"unknown status '{r[4]}': {k}")
        if r[2] not in ITEMS: bad.append(f"unknown Go item '{r[2]}': {k}")
        if r[4] == "not-moving" and not r[5]: bad.append("not-moving without a reason: " + k)
    if mode == "--status":
        from collections import Counter
        print(Counter(r[4] for r in have.values()), Counter(r[1] for r in have.values()))
    elif bad:
        print("docs/PARITY.md is out of step (scripts/parity.sh --sync, then fix the rows):", file=sys.stderr)
        for b in bad[:15]: print("  " + b, file=sys.stderr)
        if len(bad) > 15: print(f"  ... and {len(bad) - 15} more", file=sys.stderr)
        sys.exit(1)
PY

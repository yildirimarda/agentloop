#!/usr/bin/env bash
# Two changes to agentloop's own CI (.github/workflows/), kept here because a session may not edit that path.
# Run once from the repository root, review with `git diff`, commit:
#   bash docs/pending-workflow-changes.sh
#   - go-ci.yml: REQUIRE_ORACLE=1 (tests that compare with the frozen bash loop fail instead of skipping)
#     and a -race run on Linux
#   - ci.yml: a job that installs, updates and uninstalls with macOS's own bash 3.2
# Safe to run twice (it changes nothing the second time). After it has been applied, delete this file.
set -euo pipefail
dir="${1:-.github/workflows}"
python3 - "$dir" <<'PY'
import sys, os
d = sys.argv[1]

p = os.path.join(d, "go-ci.yml")
s = open(p).read()
if "REQUIRE_ORACLE" not in s:
    old = "      - run: go test ./...\n"
    new = (
        "      # REQUIRE_ORACLE: the tests that compare with the frozen bash loop fail, not skip, if it is missing\n"
        "      - run: go test ./...\n"
        "        env:\n"
        "          REQUIRE_ORACLE: \"1\"\n"
        "      - name: race detector\n"
        "        if: runner.os == 'Linux'\n"
        "        run: go test -race ./...\n"
        "        env:\n"
        "          REQUIRE_ORACLE: \"1\"\n"
    )
    assert old in s, "go-ci.yml: the 'go test' step was not found"
    open(p, "w").write(s.replace(old, new, 1))

p = os.path.join(d, "ci.yml")
s = open(p).read()
if "installer-bash32" not in s:
    s = s.rstrip("\n") + "\n" + '''
  # The installer must keep working on macOS's own bash 3.2 (no associative arrays, no mapfile).
  installer-bash32:
    runs-on: macos-latest
    steps:
      - uses: actions/checkout@11d5960a326750d5838078e36cf38b85af677262 # v4
      - name: Install, update and uninstall with /bin/bash
        run: |
          /bin/bash --version | head -1
          /bin/bash -n install.sh
          d="$(mktemp -d)"
          git -C "$d" init -q
          /bin/bash install.sh "$d" --no-binary
          /bin/bash install.sh "$d" --update --no-binary
          /bin/bash install.sh "$d" --uninstall
'''
    open(p, "w").write(s)
PY
echo "done: review with  git diff .github/workflows"

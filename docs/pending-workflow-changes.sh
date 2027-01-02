#!/usr/bin/env bash
# One-off: applies the edits a session may not make itself (it may not write under .github/workflows/ or
# .agents/skills/agentloop-*). Run it from the repository root on a new branch, review `git diff`, then
# commit and delete this script in the same commit.
#   bash docs/pending-workflow-changes.sh [repo-root]      (default: .)
#
#   1. .github/workflows/renovate.yml   the header names the Workflows permission the token needs
#   2. .github/workflows/ci.yml         builds the default agent image when a Dockerfile.agent changes and
#                                       runs every pinned tool once (inside the required `ci` job)
#   3. .agents/skills/agentloop-*       the repository's own copies are refreshed from template/
set -euo pipefail

root="${1:-.}"
cd "$root"

# ── 1. renovate.yml header ───────────────────────────────────────────────────
f=.github/workflows/renovate.yml
if grep -q "Contents and Pull requests set to read and write" "$f"; then
  awk '{
    if ($0 == "# Contents and Pull requests set to read and write. The default GITHUB_TOKEN is not enough:") {
      print "# Contents, Pull requests and Workflows set to read and write (action SHA updates change files under"
      print "# .github/workflows/, and GitHub refuses that push without the Workflows permission). The default"
      print "# GITHUB_TOKEN is not enough:"
    } else print
  }' "$f" > "$f.new" && mv "$f.new" "$f"
  echo "updated  $f"
else
  echo "already  $f"
fi

# ── 2. ci.yml: image build and tool smoke test ───────────────────────────────
f=.github/workflows/ci.yml
if grep -q "id: img" "$f"; then
  echo "already  $f"
else
  awk '
    BEGIN { seen_checkout = 0 }
    {
      print
      if (!seen_checkout && $0 ~ /- uses: actions\/checkout@/) {
        seen_checkout = 1
        print "        with:"
        print "          fetch-depth: 0   # the image step below diffs against the pull request base"
      }
      if ($0 == "        run: bash tests/install-test.sh") {
        print ""
        print "      # A bump of a pinned tool (Renovate, or by hand) must not break the agent image: build it and run"
        print "      # every tool once. Only when a Dockerfile.agent changes, so most pull requests skip it."
        print "      - name: Does this change the agent image?"
        print "        id: img"
        print "        env:"
        print "          BASE_SHA: ${{ github.event.pull_request.base.sha }}"
        print "        run: |"
        print "          changed=false"
        print "          if [ -n \"$BASE_SHA\" ] && [ -n \"$(git diff --name-only \"$BASE_SHA\" HEAD -- Dockerfile.agent template/Dockerfile.agent)\" ]; then"
        print "            changed=true"
        print "          fi"
        print "          echo \"changed=$changed\" >> \"$GITHUB_OUTPUT\""
        print ""
        print "      - name: Build the agent image"
        print "        if: steps.img.outputs.changed == '"'"'true'"'"'"
        print "        run: docker build -t agent-ci - < template/Dockerfile.agent"
        print ""
        print "      - name: Run every pinned tool once"
        print "        if: steps.img.outputs.changed == '"'"'true'"'"'"
        print "        run: |"
        print "          docker run --rm agent-ci bash -c '"'"'"
        print "            set -e"
        print "            opencode --version"
        print "            claude --version"
        print "            codex --version"
        print "            headroom --version"
        print "            graphify --help > /dev/null"
        print "            /opt/graphify/bin/python -c \"import graphify.serve\""
        print "            terraform version"
        print "            uv --version"
        print "            gh --version"
        print "            git --version"
        print "          '"'"'"
      }
    }
  ' "$f" > "$f.new" && mv "$f.new" "$f"
  echo "updated  $f"
fi

# ── 3. the repository's own skill copies ─────────────────────────────────────
for s in agentloop-plan-items agentloop-pull-request; do
  if [ -d "template/.agents/skills/$s" ]; then
    if diff -rq "template/.agents/skills/$s" ".agents/skills/$s" > /dev/null 2>&1; then
      echo "already  .agents/skills/$s"
    else
      rm -rf ".agents/skills/$s"
      cp -R "template/.agents/skills/$s" ".agents/skills/$s"
      echo "updated  .agents/skills/$s"
    fi
  fi
done

echo "done: review with  git status  and  git diff, then commit and delete this script"

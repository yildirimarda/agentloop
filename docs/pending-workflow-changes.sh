#!/usr/bin/env bash
# One-off: adds the self-hosted Renovate workflow. A session may not write under
# .github/workflows/, so the file is created by this script. Run it from the repository
# root on a new branch, review `git diff`, commit, and delete this script in the same commit.
#   bash docs/pending-workflow-changes.sh [target-dir]      (default: .github/workflows)
set -euo pipefail

dir="${1:-.github/workflows}"
mkdir -p "$dir"
out="$dir/renovate.yml"

if [ -e "$out" ]; then
  echo "already there: $out"
  exit 0
fi

cat > "$out" <<'EOF'
name: renovate

# Self-hosted Renovate: keeps the pinned tool versions in the Dockerfile.agent files, the base
# image digest and the action SHAs current (config: renovate.json). It needs the repository
# secret RENOVATE_TOKEN, a fine-grained personal access token for this repository only with
# Contents and Pull requests set to read and write. The default GITHUB_TOKEN is not enough:
# pull requests it opens do not start CI.

on:
  schedule:
    # Monday 03:00 UTC, inside the "before 6am on monday" window in renovate.json
    - cron: "0 3 * * 1"
  workflow_dispatch:

permissions:
  contents: read

concurrency:
  group: renovate
  cancel-in-progress: false

jobs:
  renovate:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: renovatebot/github-action@6207c0d561960041bfbfef7521f6603c895b286a # v48.0.4
        with:
          token: ${{ secrets.RENOVATE_TOKEN }}
        env:
          RENOVATE_REPOSITORIES: ${{ github.repository }}
          RENOVATE_ONBOARDING: "false"
          RENOVATE_REQUIRE_CONFIG: "required"
          LOG_LEVEL: info
EOF
echo "done: review with  git diff  (new file $out), then commit and delete this script"

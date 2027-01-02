#!/usr/bin/env bash
#
# agentloop installer — copies the autonomous development loop into a project.
#
#   Local clone:   /path/to/agentloop/install.sh [target-dir] [options]
#   One-liner:     curl -fsSL https://raw.githubusercontent.com/yildirimarda/agentloop/main/install.sh | bash -s -- [options]
#
# Options
#   --ref REF            install a specific tag or branch (default: newest
#                        version tag on the repo, falling back to the default
#                        branch). Only relevant in remote mode.
#   --repo URL           agentloop repo URL (default baked below; also
#                        AGENTLOOP_REPO env var)
#   --update             refresh an existing install (managed files are
#                        replaced, yours are not; without the .agentloop stamp
#                        it behaves as a fresh install)
#   --force              skip the already-installed and not-a-git-repo guards
#   --model ID           set opencode.json "model". A plain vendor/model id gets
#                        the openrouter/ prefix; an id that already starts with
#                        openrouter, nvidia-nim or a provider declared in
#                        opencode.json is kept as given
#   --small-model ID     set opencode.json "small_model" (same rule)
#   --dry-run            print what would happen, change nothing
#   --check              report installed version vs the newest release tag,
#                        change nothing
#   --only GROUPS        install only a subset (comma-separated groups):
#                          scripts    run.sh, setup-github.sh
#                          workflows  automerge.yml, release.yml, ci.yml, ci-proposals/agentloop-run.yml
#                          config     opencode.json, Dockerfile.agent, .agents/roles/*.md
#                          plan       PLAN.md, AGENTS.md
#                          claude     CLAUDE.md, .mcp.json, .claude/settings.json
#                          skills     .agents/skills/agentloop-*/SKILL.md
#                        e.g. --only workflows,claude — for repos that already
#                        have parts of the setup. Housekeeping (stamp,
#                        .gitignore) still runs; later full --update fills in
#                        the rest.
#   --profile NAME       also install a platform profile from template/profiles/NAME/
#                        (profiles/NAME.env, its Dockerfile.agent in place of the
#                        default, an AGENTS.md section, its skills and scripts, CI proposals). Remembered
#                        in the stamp, so --update refreshes it without the flag
#   --no-binary          do not fetch the Go binary (run.sh will not start until a binary is installed)
#   --binary PATH        install this Go binary instead of downloading one
#                        (local builds: scripts/go.sh build, then --binary dist/agentloop)
#   --uninstall          remove agentloop's managed files and the .agentloop
#                        stamp; your files (PLAN.md, AGENTS.md, opencode.json,
#                        Dockerfile.agent, ci.yml, release.yml) and the merged
#                        files (CLAUDE.md, .mcp.json, .claude/settings.json)
#                        are left untouched
#   -h, --help           this
#
# File classes — nothing of yours is ever silently overwritten:
#   managed  run.sh, setup-github.sh, workflows/automerge.yml, and the
#            agentloop-* skills in .agents/skills/ (your own skills there
#            are never touched)
#            → replaced on --update. If a FOREIGN file with the same name
#              exists on fresh install, yours is kept and ours lands as
#              <file>.agentloop-new with a warning.
#   merged   CLAUDE.md, .mcp.json, .claude/settings.json
#            → combined with what you have: CLAUDE.md gains an @AGENTS.md
#              import line, .mcp.json gains the graphify server alongside
#              your servers, settings.json gains our deny rules alongside
#              your rules. Idempotent; your entries always survive.
#   yours    PLAN.md, AGENTS.md, opencode.json, Dockerfile.agent,
#            workflows/release.yml (projects customize release-type)
#            → installed once, then never touched. On --update, if the
#              TEMPLATE version actually changed since your install, the new
#              template lands as <file>.agentloop-new for you to diff.
#              PLAN.md never even gets a .agentloop-new — your plan is
#              authoritative by design.
#   ci       workflows/ci.yml
#            → installed only when the project has no ci.yml. An existing CI
#              pipeline is authoritative: kept untouched, no .agentloop-new,
#              nothing to merge — `run.sh --github-setup` auto-detects its
#              check name from the runs on main.
#
set -euo pipefail

DEFAULT_REPO="https://github.com/yildirimarda/agentloop.git"
REPO="${AGENTLOOP_REPO:-$DEFAULT_REPO}"
REF=""
TARGET=""
FORCE=0
UPDATE=0
DRY=0
CHECKMODE=0
UNINSTALL=0
ONLY=""
PROFILE_NAME=""
MODEL=""
SMALL_MODEL=""
CONFLICTS=0
BINARY_MODE="auto"   # auto | none (--no-binary) | local (--binary PATH)
BINARY_SRC=""
BIN_FILE=""          # the verified binary, ready to install
BIN_TAG=""           # the release it came from
BIN_SHA=""
BIN_TMP=""

MANAGED_FILES=(
  run.sh
  setup-github.sh
  .github/workflows/automerge.yml
  .agents/skills/agentloop-ci-fix/SKILL.md
  .agents/skills/agentloop-ci-proposals/SKILL.md
  .agents/skills/agentloop-dependencies/SKILL.md
  .agents/skills/agentloop-graph-navigation/SKILL.md
  .agents/skills/agentloop-merge-conflicts/SKILL.md
  .agents/skills/agentloop-plan-items/SKILL.md
  .agents/skills/agentloop-pull-request/SKILL.md
  .agents/skills/agentloop-skill-authoring/SKILL.md
  .agents/skills/agentloop-testing/SKILL.md
)
USER_FILES=(
  PLAN.md
  AGENTS.md
  opencode.json
  Dockerfile.agent
  .agents/roles/developer.md
  .agents/roles/tester.md
  .agents/roles/analyst.md
  .agents/roles/reviewer.md
  .agents/roles/security.md
  .agents/roles/debugger.md
  .agents/roles/refactorer.md
  .agents/roles/docs.md
  .agents/roles/architect.md
  .agents/roles/devops.md
  .github/workflows/release.yml
  ci-proposals/agentloop-run.yml
)
# files an earlier release installed that no longer exist: removed on --update and --uninstall
OBSOLETE_FILES=(
  run-legacy.sh
)
GITIGNORE_LINES=(
  "logs/"
  "graphify-out/"
  ".opencode/"
  "*.agentloop-new"
  ".agentloop.local"
  ".agentloop-bin/"
)

die()  { echo "error: $*" >&2; exit 1; }
note() { echo "  $*"; }
warn() { echo "  ⚠ $*"; }

# Print the header comment block (everything from line 2 up to the first
# non-comment line) — no fixed line range to fall out of sync with.
usage() {
  awk 'NR==1{next} /^#/{sub(/^# ?/,""); print; next} {exit}' "$0" 2>/dev/null \
    || echo "agentloop installer — see the repository README."
}

filehash() {
  if command -v md5sum >/dev/null 2>&1; then md5sum < "$1" | cut -d' ' -f1
  else md5 -q "$1"; fi
}

# --only support: map each template file to a group; when ONLY is empty
# everything is selected.
file_group() {
  case "$1" in
    run.sh|setup-github.sh|scripts/*)         echo scripts ;;
    .github/workflows/*|ci-proposals/*)       echo workflows ;;
    opencode.json|Dockerfile.agent|.agents/roles/*) echo config ;;
    PLAN.md|AGENTS.md)                        echo plan ;;
    CLAUDE.md|.mcp.json|.claude/settings.json) echo claude ;;
    .agents/skills/*)                         echo skills ;;
    profiles/*)                               echo config ;;
    *)                                        echo other ;;
  esac
}
selected() {
  [[ -z "$ONLY" ]] && return 0
  [[ ",$ONLY," == *",$(file_group "$1"),"* ]]
}

while (( $# )); do
  case "$1" in
    --ref)          REF="${2:?--ref needs a value}"; shift 2 ;;
    --repo)         REPO="${2:?--repo needs a URL}"; shift 2 ;;
    --update)       UPDATE=1; shift ;;
    --force)        FORCE=1; shift ;;
    --dry-run)      DRY=1; shift ;;
    --check)        CHECKMODE=1; shift ;;
    --uninstall)    UNINSTALL=1; shift ;;
    --no-binary)    BINARY_MODE="none"; shift ;;
    --binary)       BINARY_MODE="local"; BINARY_SRC="${2:?--binary needs a path}"; shift 2 ;;
    --profile)      PROFILE_NAME="${2:?--profile needs a name}"; shift 2 ;;
    --only)         ONLY="${2:?--only needs a comma-separated group list}"; shift 2 ;;
    --model)        MODEL="${2:?--model needs an id}"; shift 2 ;;
    --small-model)  SMALL_MODEL="${2:?--small-model needs an id}"; shift 2 ;;
    -h|--help)      usage; exit 0 ;;
    -*)             die "unknown option: $1 (try --help)" ;;
    *)              TARGET="$1"; shift ;;
  esac
done

if [[ -n "$ONLY" ]]; then
  for g in ${ONLY//,/ }; do
    case "$g" in scripts|workflows|config|plan|claude|skills) : ;;
      *) die "unknown --only group: '$g' (use scripts, workflows, config, plan, claude, skills)" ;;
    esac
  done
fi

TARGET="${TARGET:-$PWD}"
[[ -d "$TARGET" ]] || die "target directory not found: $TARGET"
TARGET="$(cd "$TARGET" && pwd)"
if (( UNINSTALL )) && [[ -f "$TARGET/install.sh" && -d "$TARGET/template/.agents" && -f "$TARGET/cmd/agentloop/main.go" ]]; then
  die "$TARGET is the agentloop source repository itself (it carries its own dogfood install): --uninstall would delete its run.sh and setup-github.sh. Give the project directory as the target."
fi
STAMP="$TARGET/.agentloop"
FOREIGN=""   # managed files that are someone else's here: kept, recorded in the stamp as foreign:REL
is_foreign() { [[ -f "$STAMP" ]] && grep -qxF "foreign:$1" "$STAMP"; }

# ── Lightweight modes that need no template ──────────────────────────────────
if (( CHECKMODE )); then
  [[ -f "$STAMP" ]] || die "agentloop is not installed here (no .agentloop stamp)."
  inst_ver="$({ grep '^version=' "$STAMP" 2>/dev/null || true; } | cut -d= -f2)"
  inst_ref="$({ grep '^ref='     "$STAMP" 2>/dev/null || true; } | cut -d= -f2)"
  echo "installed: ${inst_ver:-unknown} (ref: ${inst_ref:-unknown})"
  inst_bin="$({ grep '^binary=' "$STAMP" 2>/dev/null || true; } | cut -d= -f2-)"
  echo "go binary: ${inst_bin:-none (run.sh will not start: run install.sh --update, or --binary PATH)}"
  inst_binrel="$({ grep '^binary-release=' "$STAMP" 2>/dev/null || true; } | cut -d= -f2-)"
  if [[ -n "$inst_binrel" ]]; then
    echo "binary from: release $inst_binrel"
    [[ "$inst_binrel" == "v$inst_ver" || "$inst_binrel" == "$inst_ver" ]] || echo "           note: the files are at $inst_ver but the binary is from $inst_binrel — install.sh --update brings them together"
  fi
  if [[ "$REPO" == *"CHANGE""_ME"* ]]; then
    echo "latest:    cannot query — repo URL not configured"
    exit 0
  fi
  latest="$(git ls-remote --tags --refs "$REPO" 2>/dev/null             | awk -F/ '{print $NF}' | grep -E '^v?[0-9]+([.][0-9]+)*$' | sort -V | tail -1 || true)"
  if [[ -z "$latest" ]]; then
    echo "latest:    could not query $REPO (offline, or no release tags yet)"
    exit 0
  fi
  echo "latest:    $latest"
  if [[ "$latest" == "v$inst_ver" || "$latest" == "$inst_ver" ]]; then
    echo "up to date."
  else
    echo "update available:  install.sh . --update"
  fi
  exit 0
fi

if (( UNINSTALL )) && [[ -n "$ONLY" ]]; then
  die "--uninstall removes everything agentloop installed; it cannot be combined with --only"
fi
if (( UNINSTALL )); then
  [[ -f "$STAMP" ]] || die "agentloop is not installed here (no .agentloop stamp)."
  echo "> uninstalling agentloop from $TARGET"
  for f in "${MANAGED_FILES[@]}" "${OBSOLETE_FILES[@]}"; do
    if is_foreign "$f"; then note "kept      $f (it was never agentloop's)"; continue; fi
    if [[ -e "$TARGET/$f" ]]; then
      if (( DRY )); then note "[dry] remove  $f"; else rm -f "$TARGET/$f"; note "removed   $f"; fi
    fi
  done
  while IFS= read -r pf; do
    [[ -n "$pf" && -e "$TARGET/$pf" ]] || continue
    if is_foreign "$pf"; then note "kept      $pf (it was never agentloop's)"; continue; fi
    case "$pf" in /*|../*|*/../*|*/..|..) continue ;; esac   # a stamp is data: never delete outside the project
    if (( DRY )); then note "[dry] remove  $pf"; else rm -f "$TARGET/$pf"; note "removed   $pf"; fi
  done < <({ grep '^profile-file:' "$STAMP" 2>/dev/null || true; } | cut -d: -f2-)
  while IFS= read -r nf; do
    [[ -n "$nf" ]] || continue
    if (( DRY )); then note "[dry] remove  ${nf#"$TARGET"/}"; else rm -f "$nf"; note "removed   ${nf#"$TARGET"/}"; fi
  done < <(find "$TARGET" -maxdepth 5 -name '*.agentloop-new' -not -path "$TARGET/.git/*" 2>/dev/null)
  if [[ -d "$TARGET/.agentloop-bin" ]]; then
    if (( DRY )); then note "[dry] remove  .agentloop-bin/"; else rm -rf "$TARGET/.agentloop-bin"; note "removed   .agentloop-bin/"; fi
  fi
  if (( DRY )); then note "[dry] remove  .agentloop"; else rm -f "$STAMP"; note "removed   .agentloop"; fi
  # Emptied agentloop-* skill directories go too; .agents/skills and .agents
  # only when nothing of yours is left in them (rmdir refuses non-empty dirs).
  if (( ! DRY )); then
    for d in "$TARGET"/.agents/skills/agentloop-* "$TARGET/.agents/skills" "$TARGET/.agents" "$TARGET/profiles" "$TARGET/scripts"; do
      if [[ -d "$d" ]]; then rmdir "$d" 2>/dev/null || true; fi
    done
  fi
  echo
  echo "Kept (they are yours now): PLAN.md, AGENTS.md, opencode.json,"
  echo "Dockerfile.agent, ci.yml, release.yml, your own skills in .agents/skills/,"
  echo "your roles in .agents/roles/, and the merged CLAUDE.md / .mcp.json / .claude/settings.json — delete"
  echo "manually if unwanted."
  exit 0
fi

# ── Locate the template: local clone or remote fetch ─────────────────────────
SRC=""
TMP=""
REF_USED="local"
# Note: must end with status 0 — an EXIT trap's failing last command would
# override the script's own exit code under `set -e`.
cleanup() {
  if [[ -n "$TMP" ]]; then rm -rf "$TMP"; fi
  if [[ -n "$BIN_TMP" ]]; then rm -rf "$BIN_TMP"; fi
}
trap cleanup EXIT

SCRIPT_PATH="${BASH_SOURCE[0]:-}"
if [[ -n "$SCRIPT_PATH" && -f "$SCRIPT_PATH" ]]; then
  d="$(cd "$(dirname "$SCRIPT_PATH")" && pwd)"
  [[ -d "$d/template" ]] && SRC="$d"
fi

if [[ -z "$SRC" ]]; then
  # The placeholder literal is split ("CHANGE""_ME") on purpose: personalising
  # the repo URL with a global `sed s/CHANGE_ME/you/g` must fix DEFAULT_REPO
  # without being able to rewrite this guard into nonsense.
  [[ "$REPO" == *"CHANGE""_ME"* ]] && die "remote mode needs a repo URL.
Edit DEFAULT_REPO in install.sh, or pass --repo, or set AGENTLOOP_REPO."
  command -v git >/dev/null || die "git is required for remote mode"
  if [[ -z "$REF" ]]; then
    REF="$(git ls-remote --tags --refs "$REPO" 2>/dev/null \
           | awk -F/ '{print $NF}' | grep -E '^v?[0-9]+([.][0-9]+)*$' | sort -V | tail -1 || true)"
  fi
  TMP="$(mktemp -d)"
  echo "> fetching agentloop ${REF:-(default branch)} from $REPO"
  if [[ -n "$REF" ]]; then
    if ! git clone --quiet --depth 1 --branch "$REF" "$REPO" "$TMP/src" 2>/dev/null; then
      # not a branch or tag: a commit hash needs the full history
      rm -rf "$TMP/src"
      git clone --quiet "$REPO" "$TMP/src" && git -C "$TMP/src" checkout --quiet "$REF" 2>/dev/null \
        || die "could not clone ref '$REF' from $REPO"
    fi
    REF_USED="$REF"
  else
    git clone --quiet --depth 1 "$REPO" "$TMP/src" || die "could not clone $REPO"
    REF_USED="default-branch"
  fi
  SRC="$TMP/src"
fi

[[ -d "$SRC/template" ]] || die "template/ not found in source ($SRC)"
VERSION="$(cat "$SRC/version.txt" 2>/dev/null || echo unknown)"

# ── Guards ────────────────────────────────────────────────────────────────────
STAMPED=0
[[ -f "$STAMP" ]] && STAMPED=1

if (( STAMPED )) && (( ! UPDATE )) && (( ! FORCE )); then
  die "agentloop is already installed here (see .agentloop).
Re-run with --update to refresh it."
fi
if ! git -C "$TARGET" rev-parse --git-dir >/dev/null 2>&1; then
  (( FORCE )) || die "$TARGET is not a git repository.
The loop needs git + GitHub to work. Use --force to install anyway."
fi

# ── The Go binary (docs/GO-MIGRATION.md) ─────────────────────────────────────
# Fetched and verified BEFORE the project is touched: a download that does not match its
# sha256 aborts the install with nothing written. No binary for this platform or release
# is not an error for the installer, but run.sh then refuses to start until a binary is installed.
bin_os()   { uname -s | tr '[:upper:]' '[:lower:]'; }
bin_arch() { case "$(uname -m)" in x86_64|amd64) echo amd64 ;; arm64|aarch64) echo arm64 ;; *) uname -m ;; esac; }
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{ print $1 }'
  else shasum -a 256 "$1" | awk '{ print $1 }'; fi
}
fetch_binary() {
  [[ "$BINARY_MODE" != none ]] || return 0
  selected "run.sh" || return 0
  # a release whose run.sh is still the bash loop (before the first release with binaries) needs no binary
  [[ "$BINARY_MODE" == local ]] || grep -q AGENTLOOP_BIN "$SRC/template/run.sh" 2>/dev/null || return 0
  if [[ "$BINARY_MODE" == local ]]; then
    [[ -f "$BINARY_SRC" ]] || die "--binary: no such file: $BINARY_SRC"
    BIN_FILE="$BINARY_SRC"; BIN_SHA="$(sha256_of "$BIN_FILE")"
    return 0
  fi
  local tag base name expect got
  case "$REF_USED" in
    local)
      tag="v$VERSION"
      # a clone ahead of its last release has a newer template than that release's binary
      if git -C "$SRC" rev-parse --git-dir >/dev/null 2>&1 && ! git -C "$SRC" describe --tags --exact-match HEAD >/dev/null 2>&1; then
        note "Go binary: this clone is not at a release tag, so the $tag binary can be older than the template. To use this clone's own code: scripts/go.sh build, then install.sh --binary dist/agentloop"
      fi ;;
    default-branch) note "Go binary: no release tag to fetch it from — run.sh will not start until a binary is installed (install.sh --update, or --binary PATH)"; return 0 ;;
    *) tag="$REF_USED" ;;
  esac
  web="${REPO%.git}"   # an ssh clone URL has the same releases page on the web
  case "$web" in
    git@*:*) _h="${web#git@}"; web="https://${_h%%:*}/${web#*:}" ;;
    ssh://git@*) web="https://${web#ssh://git@}" ;;
  esac
  base="${AGENTLOOP_BIN_BASE_URL:-$web/releases/download/$tag}"
  name="agentloop-$(bin_os)-$(bin_arch)"
  if [[ -n "${AGENTLOOP_BIN_BASE_URL:-}" ]]; then note "Go binary: AGENTLOOP_BIN_BASE_URL is set, fetching from $base (not from the release page)"; fi
  # https only (also on a redirect); a file:// base is for tests and local mirrors
  proto="=https"; [[ "$base" == file://* ]] && proto="=file"
  if (( DRY )); then note "[dry] fetch    Go binary $name from $base"; return 0; fi
  command -v curl >/dev/null 2>&1 || { note "Go binary: curl not found — run.sh will not start until a binary is installed (install.sh --update, or --binary PATH)"; return 0; }
  BIN_TMP="$(mktemp -d)"
  if ! curl -fsSL --proto "$proto" --proto-redir "$proto" --connect-timeout 20 --max-time 300 --retry 2 "$base/sha256sums.txt" -o "$BIN_TMP/sha256sums.txt" 2>/dev/null \
     || ! curl -fsSL --proto "$proto" --proto-redir "$proto" --connect-timeout 20 --max-time 300 --retry 2 "$base/$name" -o "$BIN_TMP/$name" 2>/dev/null \
     || [[ ! -s "$BIN_TMP/sha256sums.txt" || ! -s "$BIN_TMP/$name" ]]; then
    code="$(curl -s --proto "$proto" --proto-redir "$proto" -o /dev/null -I -w '%{http_code}' --connect-timeout 20 --max-time 60 "$base/$name" 2>/dev/null || true)"
    if [[ "$base" == file://* || "$code" == 404 ]]; then
      note "Go binary: none for $(bin_os)/$(bin_arch) in release $tag (the release's assets may still be building: retry in a few minutes) — run.sh will not start until a binary is installed (install.sh --update, or --binary PATH)"
    else
      note "Go binary: could not download $name (HTTP ${code:-none}: offline?) — run.sh will not start until a binary is installed (install.sh --update, or --binary PATH)"
    fi
    return 0
  fi
  expect="$(awk -v n="$name" '$2 == n || $2 == "*" n { print $1; exit }' "$BIN_TMP/sha256sums.txt")"
  [[ -n "$expect" ]] || { note "Go binary: $name is not listed in the release's sha256sums.txt — run.sh will not start until a binary is installed (install.sh --update, or --binary PATH)"; return 0; }
  got="$(sha256_of "$BIN_TMP/$name")"
  [[ "$expect" == "$got" ]] || die "the Go binary $name does not match its sha256 (expected $expect, got $got). Nothing was installed."
  BIN_FILE="$BIN_TMP/$name"; BIN_SHA="$got"; BIN_TAG="$tag"
}
install_binary() {
  [[ -n "$BIN_FILE" ]] || return 0
  if (( DRY )); then note "[dry] install  .agentloop-bin/agentloop"; return 0; fi
  mkdir -p "$TARGET/.agentloop-bin"
  # copy beside it and rename: overwriting a running (or code-signed) binary in place can fail or get it killed
  cp "$BIN_FILE" "$TARGET/.agentloop-bin/agentloop.new"
  chmod +x "$TARGET/.agentloop-bin/agentloop.new"
  mv -f "$TARGET/.agentloop-bin/agentloop.new" "$TARGET/.agentloop-bin/agentloop"
  note "installed .agentloop-bin/agentloop (sha256 ${BIN_SHA:0:12})"
}
fetch_binary
# An older install still has the bash loop in run.sh. Replacing it with the shim while no binary is
# available would leave the project unable to run: stop before anything is touched.
if [[ "$BINARY_MODE" != none && -z "$BIN_FILE" ]] && (( ! DRY )) && (( STAMPED )) && selected "run.sh" \
   && grep -q 'AGENTLOOP_BIN' "$SRC/template/run.sh" 2>/dev/null \
   && [[ -f "$TARGET/run.sh" && ! -x "$TARGET/.agentloop-bin/agentloop" ]] \
   && ! grep -q 'AGENTLOOP_BIN' "$TARGET/run.sh" 2>/dev/null \
   && grep -qi 'agentloop' "$TARGET/run.sh" 2>/dev/null; then   # ours (the old loop), not a runner of the user
  die "no Go binary could be fetched, and $TARGET/run.sh is still the old bash loop: replacing it would leave nothing that runs. Nothing was changed. Retry when the release carries binaries, use --binary PATH, or --no-binary to replace run.sh anyway."
fi

# ── Platform profile (optional): template/profiles/NAME/ ─────────────────────
# profile.env -> profiles/NAME.env, Dockerfile.agent -> replaces the default,
# AGENTS.section.md -> appended to AGENTS.md, skills/*/SKILL.md -> managed skills,
# scripts/* -> managed scripts/ (executable bit kept).
PROFILE_DIR=""; PROFILE_MANAGED=""; PROFILE_USER=""
if [[ -z "$PROFILE_NAME" ]] && (( STAMPED )); then
  PROFILE_NAME="$({ grep '^profile=' "$STAMP" 2>/dev/null || true; } | cut -d= -f2)"
fi
if [[ -n "$PROFILE_NAME" ]]; then
  [[ "$PROFILE_NAME" =~ ^[a-z0-9][a-z0-9_-]*$ ]] || die "--profile must be a plain name like android (got '$PROFILE_NAME')"
  PROFILE_DIR="$SRC/template/profiles/$PROFILE_NAME"
  if [[ ! -d "$PROFILE_DIR" ]]; then
    _avail="$({ ls "$SRC/template/profiles" 2>/dev/null || true; } | tr '\n' ' ')"
    die "agentloop $VERSION has no profile '$PROFILE_NAME' (available: ${_avail:-none})"
  fi
  [[ -f "$PROFILE_DIR/profile.env" ]] && PROFILE_MANAGED="profiles/$PROFILE_NAME.env"
  for _sk in "$PROFILE_DIR"/skills/*/SKILL.md; do
    [[ -f "$_sk" ]] || continue
    PROFILE_MANAGED="$PROFILE_MANAGED
.agents/skills/$(basename "$(dirname "$_sk")")/SKILL.md"
  done
  for _sc in "$PROFILE_DIR"/scripts/*; do
    [[ -f "$_sc" ]] || continue
    PROFILE_MANAGED="$PROFILE_MANAGED
scripts/$(basename "$_sc")"
  done
  # ci-proposals/* are proposals for a human to apply: installed once, never overwritten
  for _cp in "$PROFILE_DIR"/ci-proposals/*; do
    [[ -f "$_cp" ]] || continue
    PROFILE_USER="$PROFILE_USER
ci-proposals/$(basename "$_cp")"
  done
fi
# where a USER file comes from: the profile's own Dockerfile.agent wins
user_src() {
  if [[ "$1" == "Dockerfile.agent" && -n "$PROFILE_DIR" && -f "$PROFILE_DIR/Dockerfile.agent" ]]; then
    echo "$PROFILE_DIR/Dockerfile.agent"
  elif [[ "$1" == ci-proposals/* && -n "$PROFILE_DIR" ]]; then
    echo "$PROFILE_DIR/$1"
  else echo "$SRC/template/$1"; fi
}
profile_src() {   # target path of a profile-managed file -> its source
  case "$1" in
    profiles/*.env) echo "$PROFILE_DIR/profile.env" ;;
    .agents/skills/*/SKILL.md) _n="${1#.agents/skills/}"; echo "$PROFILE_DIR/skills/${_n%/SKILL.md}/SKILL.md" ;;
    scripts/*) echo "$PROFILE_DIR/scripts/${1#scripts/}" ;;
  esac
}
copy_profile_agents_section() {
  local sec="$PROFILE_DIR/AGENTS.section.md" dest="$TARGET/AGENTS.md" mark="<!-- agentloop-profile:$PROFILE_NAME -->"
  [[ -f "$sec" && -f "$dest" ]] || return 0
  if grep -qF "$mark" "$dest"; then note "unchanged  AGENTS.md (profile section)"; return; fi
  (( DRY )) && { note "[dry] append    AGENTS.md (profile $PROFILE_NAME section)"; return; }
  { printf '\n%s\n' "$mark"; cat "$sec"; printf '\n<!-- /agentloop-profile:%s -->\n' "$PROFILE_NAME"; } >> "$dest"
  note "appended   AGENTS.md (profile $PROFILE_NAME section)"
}

echo "> installing agentloop $VERSION ($REF_USED) into $TARGET${PROFILE_NAME:+ [profile: $PROFILE_NAME]}"
echo

stored_hash() {
  # hash recorded at last install for a template user-file
  { grep "^hash:$1=" "$STAMP" 2>/dev/null || true; } | cut -d= -f2
}

# ── Managed files: ours to replace, but never a stranger's ──────────────────
# A file this installer knows about may be missing from the template it is
# installing — e.g. the installer from main with `--ref` pointing at an older
# release. Skip it instead of failing the whole install.
in_template() {   # REL [SRC-PATH]
  [[ -e "${2:-$SRC/template/$1}" ]] && return 0
  note "skipped    $1 (not part of agentloop $VERSION)"
  return 1
}

copy_managed() {   # REL [SRC-PATH override, used for profile files]
  local rel="$1" src="${2:-$SRC/template/$1}" dest="$TARGET/$1"
  in_template "$rel" "$src" || return 0
  if [[ ! -e "$dest" ]]; then
    (( DRY )) && { note "[dry] install   $rel"; return; }
    mkdir -p "$(dirname "$dest")"; cp "$src" "$dest"; note "installed  $rel"
  elif cmp -s "$src" "$dest"; then
    note "unchanged  $rel"
  elif (( STAMPED )) && ! is_foreign "$rel"; then
    # the stamp says this file is ours from a previous install → refresh it
    (( DRY )) && { note "[dry] update    $rel"; return; }
    cp "$src" "$dest"; note "updated    $rel"
  else
    # fresh install onto a foreign file with the same name → never clobber
    (( DRY )) && { note "[dry] conflict  $rel (would keep yours, write $rel.agentloop-new)"; return; }
    cp "$src" "$dest.agentloop-new"
    warn "conflict: $rel already exists and is not agentloop's — kept yours, ours saved as $rel.agentloop-new"
    CONFLICTS=$((CONFLICTS + 1))
    FOREIGN="$FOREIGN$rel"$'\n'
  fi
}

# ── User files: installed once, never touched again ─────────────────────────
copy_user() {   # REL [SRC-PATH override, used for a profile's Dockerfile.agent]
  local rel="$1" src="${2:-$SRC/template/$1}" dest="$TARGET/$1"
  in_template "$rel" "$src" || return 0
  # a proposal a human already applied (git mv into .github/workflows/) is done:
  # do not bring it back on every update
  if [[ "$rel" == ci-proposals/* && ! -e "$dest" && -e "$TARGET/.github/workflows/$(basename "$rel")" ]]; then
    note "applied    $rel (already in .github/workflows/)"; return
  fi
  if [[ ! -e "$dest" ]]; then
    (( DRY )) && { note "[dry] install   $rel"; return; }
    mkdir -p "$(dirname "$dest")"; cp "$src" "$dest"; note "installed  $rel"
    return
  fi
  if cmp -s "$src" "$dest"; then note "unchanged  $rel"; return; fi

  if [[ "$rel" == "PLAN.md" ]]; then
    # The installer's own skeleton, never edited since the last install, is
    # still ours: refresh it, so `run.sh --init` keeps recognising it (it
    # compares PLAN.md with the hash this stamp records). A plan anyone
    # wrote in is never touched.
    if (( STAMPED )) && [[ -n "$(stored_hash PLAN.md)" && "$(filehash "$dest")" == "$(stored_hash PLAN.md)" ]]; then
      (( DRY )) && { note "[dry] update    PLAN.md (untouched installer skeleton)"; return; }
      cp "$src" "$dest"; note "updated    PLAN.md (it was still the untouched installer skeleton)"
      return
    fi
    note "kept yours PLAN.md (your plan is authoritative — never templated over)"
    return
  fi

  # Only offer a .agentloop-new when the TEMPLATE itself changed since the
  # last install — otherwise every update would spam .new files just because
  # the user customised theirs (which is expected).
  local new_hash old_hash
  new_hash="$(filehash "$src")"
  old_hash="$(stored_hash "$rel")"
  if (( STAMPED )) && [[ "$new_hash" == "$old_hash" ]]; then
    note "kept yours $rel"
  else
    (( DRY )) && { note "[dry] keep yours $rel, write $rel.agentloop-new"; return; }
    cp "$src" "$dest.agentloop-new"
    if (( STAMPED )); then
      note "kept yours $rel  (template changed — new version saved as $rel.agentloop-new)"
    else
      warn "conflict: $rel already exists — kept yours, template saved as $rel.agentloop-new"
      CONFLICTS=$((CONFLICTS + 1))
    fi
  fi
}

# ── Merged files: yours + ours, additively, idempotently ────────────────────
merge_claude_md() {
  local src="$SRC/template/CLAUDE.md" dest="$TARGET/CLAUDE.md"
  if [[ ! -e "$dest" ]]; then
    (( DRY )) && { note "[dry] install   CLAUDE.md"; return; }
    cp "$src" "$dest"; note "installed  CLAUDE.md"
  elif grep -q '^@AGENTS.md' "$dest"; then
    note "unchanged  CLAUDE.md (already imports AGENTS.md)"
  else
    (( DRY )) && { note "[dry] merge     CLAUDE.md (append @AGENTS.md import)"; return; }
    cat >> "$dest" <<'EOF'

@AGENTS.md
<!-- agentloop: the import above pulls in the autonomous-loop workflow
     contract. Keep it; everything else in this file is yours. -->
EOF
    note "merged     CLAUDE.md (appended @AGENTS.md import below your content)"
  fi
}

merge_json() {
  # $1 = rel path, $2 = python merge program (reads DEST SRC argv)
  local rel="$1" prog="$2" src="$SRC/template/$1" dest="$TARGET/$1"
  if [[ ! -e "$dest" ]]; then
    (( DRY )) && { note "[dry] install   $rel"; return; }
    mkdir -p "$(dirname "$dest")"; cp "$src" "$dest"; note "installed  $rel"
    return
  fi
  if cmp -s "$src" "$dest"; then note "unchanged  $rel"; return; fi
  if ! command -v python3 >/dev/null 2>&1; then
    (( DRY )) && { note "[dry] would need python3 to merge $rel"; return; }
    cp "$src" "$dest.agentloop-new"
    warn "python3 not found — could not merge $rel; ours saved as $rel.agentloop-new"
    CONFLICTS=$((CONFLICTS + 1))
    return
  fi
  (( DRY )) && { note "[dry] merge     $rel"; return; }
  local out
  if ! out="$(python3 -c "$prog" "$dest" "$src" 2>/dev/null)"; then
    cp "$src" "$dest.agentloop-new"
    warn "could not merge $rel (not valid JSON?); ours saved as $rel.agentloop-new"
    CONFLICTS=$((CONFLICTS + 1))
    return
  fi
  note "$out $rel"
}

MERGE_MCP='
import json, sys
dest, src = sys.argv[1], sys.argv[2]
d = json.load(open(dest))
s = json.load(open(src))
d.setdefault("mcpServers", {})
added = False
for k, v in s.get("mcpServers", {}).items():
    if k not in d["mcpServers"]:
        d["mcpServers"][k] = v
        added = True
# earlier releases put the graphify server here; it now lives in the agent image (user scope), so a host
# Claude Code no longer tries to start a command that only exists in the container
g = d["mcpServers"].get("graphify")
if isinstance(g, dict) and g.get("command") == "/opt/graphify/bin/python":
    del d["mcpServers"]["graphify"]
    added = True
if added:
    open(dest + ".tmp", "w").write(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
    import os; os.replace(dest + ".tmp", dest)
print("merged    " if added else "unchanged ")
'

MERGE_SETTINGS='
import json, sys
dest, src = sys.argv[1], sys.argv[2]
d = json.load(open(dest))
s = json.load(open(src))
perm = d.setdefault("permissions", {})
deny = perm.setdefault("deny", [])
added = False
for rule in s.get("permissions", {}).get("deny", []):
    if rule not in deny:
        deny.append(rule)
        added = True
if added:
    open(dest + ".tmp", "w").write(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
    import os; os.replace(dest + ".tmp", dest)
print("merged    " if added else "unchanged ")
'

# CI is special: if the project already has a pipeline, that pipeline IS the
# CI this loop needs — ours is only a starter for projects without one. No
# .agentloop-new, no merging, nothing for the user to reconcile.
copy_ci() {
  local rel=".github/workflows/ci.yml" src="$SRC/template/.github/workflows/ci.yml" dest="$TARGET/.github/workflows/ci.yml"
  if [[ ! -e "$dest" ]]; then
    (( DRY )) && { note "[dry] install   $rel"; return; }
    mkdir -p "$(dirname "$dest")"; cp "$src" "$dest"; note "installed  $rel"
  elif cmp -s "$src" "$dest"; then
    note "unchanged  $rel"
  else
    note "kept yours $rel (existing CI is authoritative — --github-setup will auto-detect its check name)"
  fi
}

for f in "${MANAGED_FILES[@]}"; do if selected "$f"; then copy_managed "$f"; fi; done
# the bash loop of earlier releases is gone: the Go binary replaced it
for f in "${OBSOLETE_FILES[@]}"; do
  if [[ -e "$TARGET/$f" ]] && selected "run.sh" && grep -q AGENTLOOP_BIN "$SRC/template/run.sh" 2>/dev/null; then
    if (( DRY )); then note "[dry] remove  $f (obsolete)"; else rm -f "$TARGET/$f"; note "removed   $f (obsolete)"; fi
  fi
done
for f in "${USER_FILES[@]}";    do if selected "$f"; then copy_user "$f" "$(user_src "$f")"; fi; done
if [[ -n "$PROFILE_MANAGED" ]]; then
  while IFS= read -r f; do
    [[ -n "$f" ]] || continue
    if selected "$f"; then copy_managed "$f" "$(profile_src "$f")"; fi
  done <<<"$PROFILE_MANAGED"
  if selected "AGENTS.md"; then copy_profile_agents_section; fi
fi
if [[ -n "$PROFILE_USER" ]]; then
  while IFS= read -r f; do
    [[ -n "$f" ]] || continue
    if selected "$f"; then copy_user "$f" "$(user_src "$f")"; fi
  done <<<"$PROFILE_USER"
fi
if selected ".github/workflows/ci.yml"; then copy_ci; fi
if selected "CLAUDE.md"; then merge_claude_md; fi
if selected ".mcp.json"; then merge_json ".mcp.json" "$MERGE_MCP"; fi
if selected ".claude/settings.json"; then merge_json ".claude/settings.json" "$MERGE_SETTINGS"; fi

install_binary

# ── Housekeeping ──────────────────────────────────────────────────────────────
if (( ! DRY )); then
  chmod +x "$TARGET/run.sh" "$TARGET/setup-github.sh" 2>/dev/null || true

  touch "$TARGET/.gitignore"
  for line in "${GITIGNORE_LINES[@]}"; do
    grep -qxF "$line" "$TARGET/.gitignore" || echo "$line" >> "$TARGET/.gitignore"
  done

  OLD_STAMP=""
  [[ -f "$STAMP" ]] && OLD_STAMP="$(cat "$STAMP")"
  # --only refreshes some groups: the stamp keeps the version the rest of the project is at
  STAMP_VERSION="$VERSION"; STAMP_REF="$REF_USED"
  if [[ -n "$ONLY" ]] && grep -q '^version=' <<<"$OLD_STAMP"; then
    STAMP_VERSION="$(printf '%s\n' "$OLD_STAMP" | grep '^version=' | head -1 | cut -d= -f2-)"
    STAMP_REF="$(printf '%s\n' "$OLD_STAMP" | grep '^ref=' | head -1 | cut -d= -f2-)"
  fi
  {
    echo "version=$STAMP_VERSION"
    echo "ref=$STAMP_REF"
    echo "repo=$REPO"
    echo "installed=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    [[ -n "$ONLY" ]] && echo "only=$ONLY"
    [[ -n "$PROFILE_NAME" ]] && echo "profile=$PROFILE_NAME"
    if [[ -n "$BIN_SHA" ]]; then echo "binary=sha256:$BIN_SHA"; [[ -n "$BIN_TAG" ]] && echo "binary-release=$BIN_TAG"
    else printf '%s\n' "$OLD_STAMP" | grep '^binary' || true; fi
    while IFS= read -r f; do
      [[ -n "$f" ]] && echo "profile-file:$f"
    done <<<"$PROFILE_MANAGED"
    # files of a profile that was switched away from stay recorded, so --uninstall still removes them
    while IFS= read -r f; do
      [[ -n "$f" ]] || continue
      grep -qxF "$f" <<<"$PROFILE_MANAGED" || echo "profile-file:$f"
    done < <(printf '%s\n' "$OLD_STAMP" | grep '^profile-file:' | cut -d: -f2- || true)
    # a foreign file stays foreign until it becomes ours (identical to the template); --only leaves the rest as it was
    while IFS= read -r f; do
      [[ -n "$f" ]] || continue
      if ! selected "$f"; then echo "foreign:$f"; fi
    done < <(printf '%s\n' "$OLD_STAMP" | grep '^foreign:' | cut -d: -f2- || true)
    while IFS= read -r f; do
      [[ -n "$f" ]] && echo "foreign:$f"
    done <<<"$FOREIGN"
    for f in "${USER_FILES[@]}"; do
      if selected "$f" && [[ -e "$(user_src "$f")" ]]; then
        echo "hash:$f=$(filehash "$(user_src "$f")")"
      else # not part of this run (--only): keep what the last full run recorded
        printf '%s\n' "$OLD_STAMP" | grep -F "hash:$f=" || true
      fi
    done
    while IFS= read -r f; do
      [[ -n "$f" ]] && selected "$f" && echo "hash:$f=$(filehash "$(user_src "$f")")"
    done <<<"$PROFILE_USER"
  } > "$STAMP"

  if [[ -n "$MODEL" || -n "$SMALL_MODEL" ]]; then
    [[ -f "$TARGET/opencode.json" ]] || die "--model set but opencode.json is not installed here (check --only groups)"
    command -v python3 >/dev/null || die "--model needs python3 on PATH"
    python3 - "$TARGET/opencode.json" "$MODEL" "$SMALL_MODEL" <<'PY'
import json, sys
path, model, small = sys.argv[1], sys.argv[2], sys.argv[3]
d = json.load(open(path))
# an id whose first segment names a provider is already qualified; only a plain
# vendor/model id is an OpenRouter id and gets the prefix
known = {"openrouter", "nvidia-nim"} | set((d.get("provider") or {}).keys())
def norm(m): return m if m.split("/")[0] in known else "openrouter/" + m
if model: d["model"] = norm(model)
if small: d["small_model"] = norm(small)
open(path + ".tmp", "w").write(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
import os; os.replace(path + ".tmp", path)
PY
    [[ -n "$MODEL" ]]       && note "set model       $MODEL"
    [[ -n "$SMALL_MODEL" ]] && note "set small_model $SMALL_MODEL"
  fi
fi

# ── Summary ───────────────────────────────────────────────────────────────────
if (( ! DRY )); then
  NEWFILES="$(cd "$TARGET" && find . -name '*.agentloop-new' -not -path './.git/*' 2>/dev/null | sed 's|^\./||' | sort)"
  if [[ -n "$NEWFILES" ]]; then
    echo
    echo "Template updates waiting for your review:"
    while IFS= read -r nf; do
      echo "  diff ${nf%.agentloop-new} $nf   # adopt what you want, then: rm $nf"
    done <<<"$NEWFILES"
  fi
fi

if (( CONFLICTS )); then
  echo
  warn "$CONFLICTS conflict(s). Your files were kept; review each *.agentloop-new:"
  warn "  diff <file> <file>.agentloop-new   → merge what you want, delete the .new"
  warn "If AGENTS.md was among them, merge the workflow contract in — the loop"
  warn "depends on it."
fi

echo
echo "Done. Remaining setup (skip what you've already done on this machine):"
if [[ ! -f "$TARGET/opencode.json" ]]; then
  echo "  1. opencode.json not installed (--only subset) — add the 'config' group later if needed"
elif grep -q CHANGE_ME "$TARGET/opencode.json" 2>/dev/null; then
  echo "  1. Pick models: edit opencode.json, or re-run with"
  echo "       --model <vendor/model> --small-model <vendor/model>"
else
  echo "  1. Models configured ✓"
fi
echo "  2. Fill the 'Project reference' section at the bottom of AGENTS.md"
echo "  3. Adapt .github/workflows/ci.yml to this project's stack"
echo "  4. Build the container once per machine (shared by all projects):"
echo "       ./run.sh --build      (docker build, stamped so runs notice a stale image)"
echo "  5. Keychain (once per machine):"
echo "       security add-generic-password -s openrouter -a \"\$USER\" -w 'sk-or-...'"
echo "       security add-generic-password -s gh-agent   -a \"\$USER\" -w 'github_pat_...'"
echo "       security add-generic-password -s anthropic  -a \"\$USER\" -w 'sk-ant-...'   # only for --engine claude"
echo "       security add-generic-password -s codex      -a \"\$USER\" -w 'sk-...'       # only for --engine codex"
echo "  6. ./run.sh --github-setup   (branch protection, auto-merge, labels; needs the gh-admin keychain entry, no host gh login)"
echo "  7. ./run.sh --init \"<project description>\"   or write PLAN.md by hand"
echo "  8. ./run.sh --doctor   checks all of the above (and the model) before a run"
echo
echo "Guide: see docs/SETUP.md in the agentloop repository."

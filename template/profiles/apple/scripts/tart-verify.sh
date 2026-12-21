#!/usr/bin/env bash
# tart-verify.sh [-- COMMAND...] — build and test a project inside a throwaway macOS VM (Tart).
#
# Anything that needs Xcode (SwiftUI, UIKit, simulators, xcodebuild) cannot run
# in Docker. This script runs on the HOST, never in the container, and never as
# the model: it clones a base image, boots a fresh VM headless, copies the
# project in, runs ONE command, copies the log out and deletes the VM again.
#
#   scripts/tart-verify.sh                                  # swift test
#   scripts/tart-verify.sh -- xcodebuild -scheme App -destination 'platform=macOS' test
#
# Settings (environment; run.sh passes the TART_* settings through):
#   TART_IMAGE     image to clone as the base, default ghcr.io/cirruslabs/macos-tahoe-xcode:latest
#   TART_BASE      local name of the base VM, default agentloop-base (cloned once, then reused)
#   TART_CPUS / TART_MEMORY   VM size (memory in MB); default: the image's own
#   TART_PROJECT   directory to copy into the VM, default the current directory
#   TART_TIMEOUT_MIN   kill the command after this many minutes, default 30
#   TART_TAIL      log lines printed at the end, default 60
#
# Safety: no host folder is mounted into the VM (the project is copied in over
# `tart exec`), .git, logs/ and secret-looking files (.env*, *.p12, *.pem, *.key,
# *.mobileprovision) are left out, and no signing keys exist in the base image.
# The VM is deleted on success, on failure and on Ctrl-C (trap). The VM name is
# unique per run, and only one run happens at a time (Apple allows two macOS VMs).
# Exit code: the command's own; 124 on timeout; 125 for a problem with Tart itself.
set -uo pipefail

TART_IMAGE="${TART_IMAGE:-ghcr.io/cirruslabs/macos-tahoe-xcode:latest}"
TART_BASE="${TART_BASE:-agentloop-base}"
TART_PROJECT="${TART_PROJECT:-.}"
TART_TIMEOUT_MIN="${TART_TIMEOUT_MIN:-30}"
TART_TAIL="${TART_TAIL:-60}"
for _v in TART_TIMEOUT_MIN TART_TAIL; do
  [[ "${!_v}" =~ ^[0-9]+$ ]] && (( ${!_v} > 0 )) || { echo "tart-verify: $_v must be a positive number" >&2; exit 125; }
done
[[ "${TART_CPUS:-1}" =~ ^[0-9]+$ && "${TART_MEMORY:-1}" =~ ^[0-9]+$ ]] || { echo "tart-verify: TART_CPUS and TART_MEMORY must be numbers" >&2; exit 125; }
[[ "$TART_BASE" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "tart-verify: TART_BASE must be a plain name" >&2; exit 125; }

if [[ "${1:-}" == "--" ]]; then shift; fi
if (( $# > 0 )); then CMD="$(printf '%q ' "$@")"; else CMD="swift test"; fi

command -v tart >/dev/null 2>&1 || { echo "tart-verify: tart not found (brew install cirruslabs/cli/tart)" >&2; exit 125; }
[[ -d "$TART_PROJECT" ]] || { echo "tart-verify: TART_PROJECT '$TART_PROJECT' is not a directory" >&2; exit 125; }

mkdir -p logs
LOG=logs/tart-last.log
VM="agentloop-run-$$-$(date +%s)"
LOCK=logs/.tart-verify.lock
VM_PID=""; EXEC_PID=""; LOCKED=0; CLONED=0

cleanup() {
  trap - EXIT INT TERM HUP
  [[ -n "$EXEC_PID" ]] && kill "$EXEC_PID" 2>/dev/null
  [[ -n "${WATCH_PID:-}" ]] && { pkill -P "$WATCH_PID" 2>/dev/null; kill "$WATCH_PID" 2>/dev/null; }
  if (( CLONED )); then
    tart stop "$VM" --timeout 5 >/dev/null 2>&1
    [[ -n "$VM_PID" ]] && kill "$VM_PID" 2>/dev/null
    tart delete "$VM" >/dev/null 2>&1
  fi
  (( LOCKED )) && rm -rf "$LOCK"
}
trap 'cleanup' EXIT
trap 'echo "tart-verify: interrupted, deleting $VM" >&2; cleanup; exit 130' INT TERM HUP

# one macOS VM at a time: an atomic lock directory, with stale-lock recovery
if ! mkdir "$LOCK" 2>/dev/null; then
  old="$(cat "$LOCK/pid" 2>/dev/null || true)"
  if [[ -n "$old" ]] && kill -0 "$old" 2>/dev/null; then
    echo "tart-verify: another run is active (pid $old); only one macOS VM at a time" >&2; LOCKED=0; exit 125
  fi
  rm -rf "$LOCK"; mkdir "$LOCK" || { echo "tart-verify: cannot take the lock $LOCK" >&2; exit 125; }
fi
LOCKED=1; echo "$$" > "$LOCK/pid"

running="$(tart list --format json 2>/dev/null | grep -c '"Running" *: *true' || true)"
(( running < 2 )) || { echo "tart-verify: $running macOS VMs are already running (Apple's limit is 2); stop one first" >&2; exit 125; }

local_vms="$(tart list --source local -q 2>/dev/null || true)"
if ! grep -qx "$TART_BASE" <<< "$local_vms"; then
  echo "tart-verify: cloning the base image $TART_IMAGE as '$TART_BASE' (large download, first run only; progress below)"
  tart clone "$TART_IMAGE" "$TART_BASE" || { echo "tart-verify: cloning $TART_IMAGE failed" >&2; exit 125; }
fi

echo "tart-verify: $VM <- $TART_BASE"
tart clone "$TART_BASE" "$VM" || { echo "tart-verify: cloning the base VM failed" >&2; exit 125; }
CLONED=1
[[ -n "${TART_CPUS:-}" ]]   && tart set "$VM" --cpu "$TART_CPUS"
[[ -n "${TART_MEMORY:-}" ]] && tart set "$VM" --memory "$TART_MEMORY"

# no --dir: nothing from the host is shared with the guest
tart run --no-graphics --no-clipboard --no-audio "$VM" > logs/tart-vm.log 2>&1 &
VM_PID=$!
echo "tart-verify: booting (waiting for the guest agent)"
ready=0
for _ in $(seq 1 90); do
  kill -0 "$VM_PID" 2>/dev/null || { echo "tart-verify: the VM stopped while booting; see logs/tart-vm.log" >&2; exit 125; }
  if tart exec "$VM" true >/dev/null 2>&1; then ready=1; break; fi
  sleep 2
done
(( ready )) || { echo "tart-verify: the VM did not become ready in 3 minutes" >&2; exit 125; }

echo "tart-verify: copying $TART_PROJECT into the VM"
tar -C "$TART_PROJECT" -cf - \
    --exclude=./.git --exclude=./logs --exclude=./.build --exclude=./graphify-out --exclude=./.agentloop.local \
    --exclude='.env*' --exclude='*.p12' --exclude='*.pem' --exclude='*.key' --exclude='*.mobileprovision' . \
  | tart exec -i "$VM" bash -c 'rm -rf "$HOME/work" && mkdir -p "$HOME/work" && tar -xf - -C "$HOME/work"' \
  || { echo "tart-verify: copying the project into the VM failed" >&2; exit 125; }

echo "tart-verify: running: $CMD"
: > "$LOG"
tart exec "$VM" bash -lc "cd \"\$HOME/work\" && $CMD" >> "$LOG" 2>&1 &
EXEC_PID=$!
# the watchdog must not keep our stdout open (a caller piping us into `tail` would
# wait for its sleep), and its sleep must die with it
# (&&, not ;: a killed sleep exits non-zero, which must NOT report a timeout)
( sleep $(( TART_TIMEOUT_MIN * 60 )) && { echo "tart-verify: timed out after ${TART_TIMEOUT_MIN} min" >> "$LOG"; kill "$EXEC_PID" 2>/dev/null; } ) >/dev/null 2>&1 &
WATCH_PID=$!
wait "$EXEC_PID"; rc=$?
pkill -P "$WATCH_PID" 2>/dev/null; kill "$WATCH_PID" 2>/dev/null; wait "$WATCH_PID" 2>/dev/null
EXEC_PID=""
grep -q "^tart-verify: timed out after" "$LOG" && rc=124

first="$(grep -m1 -E ': error:|^error:|Fatal error|error: .*failed|Test Case .* failed|\*\* (BUILD|TEST) FAILED \*\*' "$LOG" | cut -c1-400 || true)"
total="$(wc -l < "$LOG" | tr -d ' ')"
if (( rc != 0 )) && [[ -n "$first" ]]; then echo "first error: $first"; fi
if (( total > TART_TAIL )); then echo "... ($((total - TART_TAIL)) earlier lines omitted; full log: $LOG)"; fi
tail -n "$TART_TAIL" "$LOG" | cut -c1-400
if (( rc == 0 )); then echo "tart-verify: OK ($CMD)"; else echo "tart-verify: FAILED with exit code $rc ($CMD)"; fi
exit "$rc"

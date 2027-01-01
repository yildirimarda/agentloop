#!/usr/bin/env bash
# Go toolchain through Docker, so nobody needs Go installed (docs/GO-MIGRATION.md, rule 6).
#   scripts/go.sh test          gofmt check, go vet, go test ./...
#   scripts/go.sh build         static binary for this machine into dist/agentloop
#   scripts/go.sh fmt           gofmt -w .
#   scripts/go.sh <go args>     any other go command, e.g. scripts/go.sh list ./...
# A go on the PATH is used when there is one (AGENTLOOP_GO=docker forces the container).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE_IMAGE="golang@sha256:d2d2bc1c84f7e60d7d2438a3836ae7d0c847f4888464e7ec9ba3a1339a1ee804"  # golang:1.24
# The tests compare the Go readers with run.sh's jq programs, so the image needs jq: built once, locally.
IMAGE="${AGENTLOOP_GO_IMAGE:-agentloop-go-dev:1.24}"
ensure_image() {
  [[ "$IMAGE" == agentloop-go-dev:* ]] || return 0
  docker image inspect "$IMAGE" >/dev/null 2>&1 && return 0
  printf 'FROM %s\nRUN apt-get update -qq && apt-get install -y -qq --no-install-recommends jq >/dev/null && rm -rf /var/lib/apt/lists/*\n' "$BASE_IMAGE" | docker build -q -t "$IMAGE" - >/dev/null
}

# On Linux the container would create dist/ as root: run it as the calling user (Docker Desktop on macOS maps ownership itself)
GO_USER_FLAG=""
if [[ "$(uname -s)" == Linux && "$(id -u)" != 0 ]]; then GO_USER_FLAG="--user $(id -u):$(id -g) -e HOME=/tmp -e GOCACHE=/tmp/gocache"; fi

inside() {   # run a shell snippet where go is available, in the repo
  # a go on the PATH is used as it is (CI runners have one); AGENTLOOP_GO=docker forces the container
  if [[ "${AGENTLOOP_GO:-}" == native ]] || { [[ "${AGENTLOOP_GO:-}" != docker ]] && command -v go >/dev/null 2>&1; }; then
    (cd "$ROOT" && bash -c "$1")
  else
    ensure_image
    docker run --rm -v "$ROOT":/src -w /src -v agentloop-gocache:/root/.cache -e CGO_ENABLED=0 -e REQUIRE_ORACLE=1 ${GO_USER_FLAG:-} "$IMAGE" bash -c "$1"
  fi
}

case "${1:-}" in
  test)  inside 'bad="$(gofmt -l .)"; [ -z "$bad" ] || { echo "gofmt needed:"; echo "$bad"; exit 1; }; go vet ./... && go test ./...' ;;
  build) # the binary must run on this machine, not in the container: default GOOS and GOARCH to the host's
         _os="$(uname -s | tr '[:upper:]' '[:lower:]')"; _arch="$(uname -m)"; [[ "$_arch" == x86_64 ]] && _arch=amd64; [[ "$_arch" == aarch64 ]] && _arch=arm64
         export GOOS="${GOOS:-$_os}" GOARCH="${GOARCH:-$_arch}"
         inside "GOOS=$GOOS GOARCH=$GOARCH VERSION=${VERSION:-dev} "'go build -trimpath -ldflags "-s -w -X main.version=${VERSION:-dev}" -o dist/agentloop ./cmd/agentloop' ;;
  fmt)   inside 'gofmt -w .' ;;
  "")    echo "usage: scripts/go.sh test|build|fmt|<go args>" >&2; exit 2 ;;
  *)     args=""; for a in "$@"; do args="$args $(printf '%q' "$a")"; done; inside "go$args" ;;
esac

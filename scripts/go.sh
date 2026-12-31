#!/usr/bin/env bash
# Go toolchain through Docker, so nobody needs Go installed (docs/GO-MIGRATION.md, rule 8).
#   scripts/go.sh test          gofmt check, go vet, go test ./...
#   scripts/go.sh build         static binary for this machine into dist/agentloop
#   scripts/go.sh fmt           gofmt -w .
#   scripts/go.sh <go args>     any other go command, e.g. scripts/go.sh list ./...
# AGENTLOOP_GO=native uses a go on the PATH instead of the container.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
IMAGE="${AGENTLOOP_GO_IMAGE:-golang@sha256:d2d2bc1c84f7e60d7d2438a3836ae7d0c847f4888464e7ec9ba3a1339a1ee804}"  # golang:1.24

inside() {   # run a shell snippet where go is available, in the repo
  if [[ "${AGENTLOOP_GO:-}" == native ]]; then
    (cd "$ROOT" && bash -c "$1")
  else
    docker run --rm -v "$ROOT":/src -w /src -v agentloop-gocache:/root/.cache -e CGO_ENABLED=0 "$IMAGE" bash -c "$1"
  fi
}

case "${1:-}" in
  test)  inside 'bad="$(gofmt -l .)"; [ -z "$bad" ] || { echo "gofmt needed:"; echo "$bad"; exit 1; }; go vet ./... && go test ./...' ;;
  build) # the binary must run on this machine, not in the container: default GOOS and GOARCH to the host's
         _os="$(uname -s | tr '[:upper:]' '[:lower:]')"; _arch="$(uname -m)"; [[ "$_arch" == x86_64 ]] && _arch=amd64; [[ "$_arch" == aarch64 ]] && _arch=arm64
         export GOOS="${GOOS:-$_os}" GOARCH="${GOARCH:-$_arch}"
         inside "GOOS=$GOOS GOARCH=$GOARCH "'go build -trimpath -ldflags "-s -w -X main.version=${VERSION:-dev}" -o dist/agentloop ./cmd/agentloop' ;;
  fmt)   inside 'gofmt -w .' ;;
  "")    echo "usage: scripts/go.sh test|build|fmt|<go args>" >&2; exit 2 ;;
  *)     args=""; for a in "$@"; do args="$args $(printf '%q' "$a")"; done; inside "go$args" ;;
esac

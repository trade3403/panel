#!/usr/bin/env bash
# Collect a read-only module/notice inventory. Never compile or run upstream code.
set -euo pipefail
test "$(id -u)" -ne 0
root="$(cd "$(dirname "$0")/../.." && pwd)"
evidence="$1"
mkdir -p "$evidence"
evidence="$(cd "$evidence" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
export GOPRIVATE= GONOPROXY= GONOSUMDB= GOINSECURE= GOVCS='*:off'
export GOPATH="$work/gopath" GOMODCACHE="$work/modcache"
export CGO_ENABLED=0
mkdir -p "$work/probe"
cd "$work/probe"
go mod init wardpanel.invalid/sqlite-evidence
go mod edit -require=github.com/ncruces/go-sqlite3@v0.38.1
go mod download -json all > "$evidence/download.json"
go mod verify | tee "$evidence/verify.log"
go list -m -json all > "$evidence/modules.json"
go mod graph > "$evidence/module-graph.txt"
cp go.mod go.sum "$evidence/"
python3 "$root/scripts/ci/sqlite-driver-inventory.py" "$evidence" "$GOMODCACHE"

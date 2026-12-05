#!/usr/bin/env bash
# Compile and test the candidate only in a disposable module, never panel-api.
set -euo pipefail
test "$(id -u)" -ne 0
root="$(cd "$(dirname "$0")/../.." && pwd)"
evidence="$1"
mkdir -p "$evidence"
evidence="$(cd "$evidence" && pwd)"
work="$(mktemp -d)"
cleanup() {
    local status=$?
    trap - EXIT
    cd "$root"
    GOMODCACHE="$work/modcache" GOWORK=off GOTOOLCHAIN=local go clean -modcache || exit 1
    rm -rf -- "$work" || exit 1
    exit "$status"
}
trap cleanup EXIT
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
export GOPRIVATE= GONOPROXY= GONOSUMDB= GOINSECURE= GOVCS='*:off'
export GOPATH="$work/gopath" GOMODCACHE="$work/modcache" GOCACHE="$work/buildcache"
export CGO_ENABLED=0
mkdir -p "$work/probe/internal"
cp -R "$root/internal/authprotocol" "$root/internal/authstore" "$work/probe/internal/"
cp "$root/scripts/ci/fixtures/sqlite-real-test.go.txt" "$work/probe/internal/authstore/real_driver_test.go"
cp "$root/scripts/ci/fixtures/sqlite-candidate.sum" "$work/probe/go.sum"
cd "$work/probe"
go mod init github.com/trade3403/panel
go mod edit -require=github.com/ncruces/go-sqlite3@v0.38.1
go mod download -json all > "$evidence/download.json"
cmp go.sum "$root/scripts/ci/fixtures/sqlite-candidate.sum"
go mod verify
# Reject any source or checksum resolution beyond the downloaded inventory.
export GOPROXY=off
go mod tidy
python3 - "$root/scripts/ci/fixtures/sqlite-candidate.sum" <<'PY'
import pathlib, sys
expected = set(pathlib.Path(sys.argv[1]).read_text().splitlines())
actual = set(pathlib.Path("go.sum").read_text().splitlines())
if not actual or not actual <= expected:
    raise SystemExit("unexpected candidate module checksum")
PY
go list -mod=readonly -m -json all > "$evidence/modules.json"
go list -mod=readonly -deps -test -f '{{if .Module}}{{.Module.Path}}@{{.Module.Version}}{{end}}' ./internal/authstore | sort -u > "$evidence/linked-test-modules.txt"
cp go.mod go.sum "$evidence/"
go test -mod=readonly -count=1 -timeout=3m -v ./internal/authstore | tee "$evidence/integration.log"
printf '%s\n' 'SQLITE_GO_INTEGRATION_PASS'

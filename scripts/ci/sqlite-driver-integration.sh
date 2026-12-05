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
# Materialize every audited module as an explicit requirement in this
# disposable module. Do not use tidy: it can resolve unrelated upstream
# test imports that were not included in the reviewed module inventory.
python3 - "$root/scripts/ci/fixtures/sqlite-candidate.sum" <<'PY'
import pathlib
import subprocess
import sys

locked = {}
for line in pathlib.Path(sys.argv[1]).read_text().splitlines():
    path, version, checksum = line.split()
    if not checksum.startswith("h1:"):
        raise SystemExit("invalid checksum")
    if not version.endswith("/go.mod"):
        if path in locked:
            raise SystemExit("duplicate module")
        locked[path] = version
if len(locked) != 15 or locked.get("github.com/ncruces/go-sqlite3") != "v0.38.1":
    raise SystemExit("unexpected locked candidate graph")
subprocess.run(["go", "mod", "edit"] +
               ["-require=" + path + "@" + version for path, version in sorted(locked.items())],
               check=True)
PY
cp go.mod "$evidence/go.mod"
go mod download -json all > "$evidence/download.json"
cmp go.sum "$root/scripts/ci/fixtures/sqlite-candidate.sum"
go mod verify
# Reject any source or checksum resolution beyond the downloaded inventory.
export GOPROXY=off
go list -mod=readonly -m -json all > "$evidence/modules.json"
go list -mod=readonly -m -f '{{if not .Main}}{{.Path}} {{.Version}}{{end}}' all > "$evidence/selected-modules.txt"
python3 - "$root/scripts/ci/fixtures/sqlite-candidate.sum" "$evidence/selected-modules.txt" <<'PY'
import pathlib
import sys

expected = {tuple(line.split()[:2]) for line in pathlib.Path(sys.argv[1]).read_text().splitlines()
            if not line.split()[1].endswith("/go.mod")}
actual = {tuple(line.split()) for line in pathlib.Path(sys.argv[2]).read_text().splitlines() if line.strip()}
if actual != expected:
    raise SystemExit("selected module graph differs from reviewed inventory")
PY
printf '%s\n' 'SQLITE_LOCKED_GRAPH_PASS'
go list -mod=readonly -deps -test -f '{{if .Module}}{{.Module.Path}}@{{.Module.Version}}{{end}}' ./internal/authstore | sort -u > "$evidence/linked-test-modules.txt"
cp go.mod go.sum "$evidence/"
go test -mod=readonly -count=1 -timeout=3m -v ./internal/authstore | tee "$evidence/integration.log"
cmp go.mod "$evidence/go.mod"
cmp go.sum "$root/scripts/ci/fixtures/sqlite-candidate.sum"
printf '%s\n' 'SQLITE_GO_INTEGRATION_PASS'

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
cp -R "$root/internal/authgate" "$root/internal/authprotocol" "$root/internal/authstate" "$root/internal/authstore" "$work/probe/internal/"
cp "$root/scripts/ci/fixtures/sqlite-real-test.go.txt" "$work/probe/internal/authstore/real_driver_test.go"
cp "$root/scripts/ci/fixtures/checkpoint-test.go.txt" "$work/probe/internal/authstore/checkpoint_fixture_test.go"
cp "$root/scripts/ci/fixtures/checkpoint-fixture.sql" "$work/probe/internal/authstore/checkpoint-fixture.sql"
cp "$root/scripts/ci/fixtures/checkpoint-integrated.sql" "$work/probe/internal/authstore/checkpoint-integrated.sql"
cp "$root/scripts/ci/fixtures/checkpoint-integrated-test.go.txt" "$work/probe/internal/authstore/checkpoint_integrated_test.go"
cp "$root/scripts/ci/fixtures/checkpoint-adapter-test.go.txt" "$work/probe/internal/authstore/checkpoint_adapter_real_test.go"
cp "$root/scripts/ci/fixtures/reservation-v2-test.go.txt" "$work/probe/internal/authstore/reservation_v2_real_test.go"
cp "$root/scripts/ci/fixtures/signed-lifecycle-test.go.txt" "$work/probe/internal/authgate/signed_lifecycle_test.go"
cp "$root/scripts/ci/fixtures/authority-fixture.sql" "$work/probe/internal/authgate/authority-fixture.sql"
cp "$root/scripts/ci/fixtures/authority-persistent-test.go.txt" "$work/probe/internal/authgate/authority_persistent_test.go"
cp "$root/scripts/ci/fixtures/checkpoint-integrated.sql" "$work/probe/internal/authgate/checkpoint-integrated.sql"
cp "$root/scripts/ci/fixtures/sqlite-expanded.sum" "$work/probe/go.sum"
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
cp go.sum "$evidence/go.sum.downloaded"
python3 "$root/scripts/ci/sqlite-expanded-lock.py" "$root/scripts/ci/fixtures/sqlite-expanded.sum" "$evidence/download.json" go.sum
go mod verify
# Reject any source or checksum resolution beyond the downloaded inventory.
export GOPROXY=off
go list -mod=readonly -m -json all > "$evidence/modules.json"
go list -mod=readonly -m -f '{{if not .Main}}{{.Path}} {{.Version}}{{end}}' all > "$evidence/selected-modules.txt"
python3 - "$root/scripts/ci/fixtures/sqlite-expanded.sum" "$evidence/selected-modules.txt" <<'PY'
import pathlib
import sys

expected = {tuple(line.split()[:2]) for line in pathlib.Path(sys.argv[1]).read_text().splitlines()
            if not line.split()[1].endswith("/go.mod")}
actual = {tuple(line.split()) for line in pathlib.Path(sys.argv[2]).read_text().splitlines() if line.strip()}
if actual != expected:
    raise SystemExit("selected module graph differs from reviewed inventory")
PY
printf '%s\n' 'SQLITE_LOCKED_GRAPH_PASS'
python3 "$root/scripts/ci/sqlite-driver-inventory.py" "$evidence" "$GOMODCACHE"
go list -mod=readonly -deps -test -f '{{if .Module}}{{.Module.Path}}@{{.Module.Version}}{{end}}' ./internal/authstore ./internal/authgate | sort -u > "$evidence/linked-test-modules.txt"
# Only original reviewed modules may contribute packages to this run.
# Additional graph-only modules are inventoried, not implicitly approved.
python3 - "$root/scripts/ci/fixtures/sqlite-candidate.sum" "$evidence/linked-test-modules.txt" <<'PY'
import pathlib
import sys
allowed = {line.split()[0] + "@" + line.split()[1]
           for line in pathlib.Path(sys.argv[1]).read_text().splitlines()
           if not line.split()[1].endswith("/go.mod")}
actual = {line.strip() for line in pathlib.Path(sys.argv[2]).read_text().splitlines()
          if line.strip() and line.strip() != "github.com/trade3403/panel@"}
extra = sorted(actual - allowed)
print("SQLITE_ACTUAL_TEST_MODULES", sorted(actual))
if extra:
    raise SystemExit("additional linked modules require review: " + ", ".join(extra))
PY
cp go.mod go.sum "$evidence/"
go test -mod=readonly -count=1 -timeout=3m -v ./internal/authstore ./internal/authgate | tee "$evidence/integration.log"
cmp go.mod "$evidence/go.mod"
python3 "$root/scripts/ci/sqlite-expanded-lock.py" "$root/scripts/ci/fixtures/sqlite-expanded.sum" "$evidence/download.json" go.sum
printf '%s\n' 'SQLITE_GO_INTEGRATION_PASS'

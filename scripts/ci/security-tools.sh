#!/usr/bin/env bash
# CI tooling only; never install scanners on a production server.
set -euo pipefail
test "$#" -eq 2
tools="$1"
evidence="$2"
test -d "$tools"
test -d "$evidence"
test "$(uname -m)" = x86_64
fetch_verified() {
  local url="$1" hash="$2" archive="$3" member="$4"
  curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --retry 2 --connect-timeout 15 --max-time 120 --output "$tools/$archive" "$url"
  printf '%s  %s\n' "$hash" "$tools/$archive" | sha256sum --check -
  # Extract only the named regular executable to a caller-controlled path,
  # never unpack arbitrary archive member paths into the filesystem.
  tar -xOzf "$tools/$archive" "$member" > "$tools/$member"
  chmod 0755 "$tools/$member"
}
fetch_verified 'https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_linux_x64.tar.gz' '551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb' 'gitleaks.tar.gz' 'gitleaks'
fetch_verified 'https://github.com/securego/gosec/releases/download/v2.30.0/gosec_2.30.0_linux_amd64.tar.gz' '3fcce2c4e802ff4169217874602a7df355e9a37bcb6ffaa34b08f3d5f336cdfb' 'gosec.tar.gz' 'gosec'
fetch_verified 'https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_amd64.tar.gz' '8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8' 'actionlint.tar.gz' 'actionlint'
GOBIN="$tools" go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
go version -m "$tools/govulncheck" > "$evidence/govulncheck-build.txt"
grep -Eq 'mod[[:space:]]+golang.org/x/vuln[[:space:]]+v1\.10\.0[[:space:]]' "$evidence/govulncheck-build.txt"
"$tools/gitleaks" version | tee "$evidence/gitleaks-version.txt"
"$tools/gosec" -version | tee "$evidence/gosec-version.txt"
"$tools/actionlint" -version | tee "$evidence/actionlint-version.txt"
sha256sum "$tools/gitleaks" "$tools/gosec" "$tools/govulncheck" "$tools/actionlint" > "$evidence/scanner-binaries.sha256"
echo SECURITY_TOOLS_VERIFIED

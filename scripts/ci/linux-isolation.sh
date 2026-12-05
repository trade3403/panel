#!/usr/bin/env bash
# Disposable GitHub-hosted VM only. This fixture is not an installer.
set -Eeuo pipefail
trap 'rc=$?; printf "ISOLATION_ERROR line=%s rc=%s\n" "$LINENO" "$rc" >&2; exit "$rc"' ERR
test "${GITHUB_ACTIONS:-}" = true
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
test "${RUNNER_OS:-}" = Linux
test "${GITHUB_REPOSITORY:-}" = trade3403/panel
test "${GITHUB_EVENT_NAME:-}" = push
test "${GITHUB_REF:-}" = refs/heads/feat/a1-secure-foundation
test "$(id -u)" -ne 0
test "$(cat /proc/1/comm)" = systemd
sudo -n true
binary="$1"
evidence="$2"
test -f "$binary"
test -d "$evidence"
unit="wardpanel-ci-${GITHUB_RUN_ID:?}-${GITHUB_RUN_ATTEMPT:?}.service"
work="$(sudo -n mktemp -d /opt/wardpanel-ci.XXXXXXXX)"
cleanup() {
  rc=$?
  trap - EXIT ERR
  if test "$rc" -ne 0; then
    sudo -n systemctl status "$unit" --no-pager > "$evidence/failure-unit-status.txt" 2>&1 || true
    sudo -n journalctl -u "$unit" --no-pager -o cat > "$evidence/failure-unit.log" 2>&1 || true
    cat "$evidence/failure-unit-status.txt" "$evidence/failure-unit.log"
  fi
  sudo -n systemctl stop "$unit" >/dev/null 2>&1 || true
  sudo -n rm -rf -- "$work"
  exit "$rc"
}
trap cleanup EXIT
echo "FIXTURE_PATH $work"
findmnt -n -o TARGET,OPTIONS --target "$work" | tee "$evidence/mount.txt"
mount_options="$(findmnt -n -o OPTIONS --target "$work")"
case ",$mount_options," in
  *,noexec,*) echo "Fixture executable filesystem required"; exit 1 ;;
esac

sudo -n chmod 0755 "$work"
sudo -n install -m 0755 "$binary" "$work/panel-api"
sudo -n install -m 0600 /dev/null "$work/root-only"
sudo -n install -d -m 0777 "$work/write-probe"
# The root-owned 0777 directory deliberately distinguishes mount isolation
# from ordinary Unix write permissions. It is empty, synthetic and temporary.
test -w "$work/write-probe"
test ! -r "$work/root-only"

root_rc=0
sudo -n timeout 5s "$work/panel-api" > "$evidence/root-refusal.txt" 2>&1 || root_rc=$?
printf 'ROOT_REFUSAL_EXIT_CODE %s\n' "$root_rc"
cat "$evidence/root-refusal.txt"
test "$root_rc" -eq 1
grep -F 'panel-api requires an ordinary, non-setuid user' "$evidence/root-refusal.txt"
echo ROOT_EXECUTION_REFUSED

cat > "$evidence/probe.sh" <<'PROBE'
#!/bin/sh
set -eu
work="$1"
test "$(id -u)" -ne 0
test ! -r "$work/root-only"
if touch "$work/write-probe/unexpected" 2>/dev/null; then
  echo WRITABLE_MOUNT_UNEXPECTED
  exit 1
fi
test ! -w /run/docker.sock
test ! -w /run/containerd/containerd.sock
echo ISOLATION_FIXTURE_PASS
exec "$work/panel-api"
PROBE
sudo -n install -m 0755 "$evidence/probe.sh" "$work/probe.sh"

sudo -n systemd-run --unit="$unit" --collect --property=Type=exec \
  --property=DynamicUser=yes --property=User=wardpanel-ci \
  --property=NoNewPrivileges=yes --property=CapabilityBoundingSet= \
  --property=AmbientCapabilities= --property=ProtectSystem=strict \
  --property=ProtectHome=yes --property=PrivateTmp=yes \
  --property=PrivateDevices=yes --property=RestrictSUIDSGID=yes \
  --property='InaccessiblePaths=-/run/docker.sock -/run/containerd/containerd.sock' \
  --property=RuntimeMaxSec=90s --property=TimeoutStopSec=8s \
  "$work/probe.sh" "$work"
curl --noproxy '*' --fail --silent --show-error --retry 10 --retry-connrefused --retry-delay 1 --max-time 3 http://127.0.0.1:17800/healthz | grep -Fx '{"status":"ok"}'
pid="$(sudo -n systemctl show "$unit" --property=MainPID --value)"
test "$pid" -gt 1
test "$(sudo -n readlink "/proc/$pid/exe")" = "$work/panel-api"
sudo -n awk '/^(Uid|Gid|Groups|CapInh|CapPrm|CapEff|CapBnd|CapAmb|NoNewPrivs|Seccomp):/ {print}' "/proc/$pid/status" > "$evidence/process-security.txt"
cat "$evidence/process-security.txt"
awk '
  $1=="Uid:" || $1=="Gid:" {
    if ($2+0 <= 0 || $2!=$3 || $2!=$4 || $2!=$5) bad=1
    ids++
  }
  $1=="Groups:" {for (i=2;i<=NF;i++) if ($i==0) bad=1}
  $1 ~ /^Cap(Inh|Prm|Eff|Bnd|Amb):$/ {if ($2 !~ /^0+$/) bad=1; caps++}
  $1=="NoNewPrivs:" {if ($2!=1) bad=1; nnp++}
  END {if (bad || ids!=2 || caps!=5 || nnp!=1) exit 1}
' "$evidence/process-security.txt"
sudo -n systemctl show "$unit" \
  --property=DynamicUser,User,NoNewPrivileges,ProtectSystem,ProtectHome,PrivateTmp,PrivateDevices,RestrictSUIDSGID,CapabilityBoundingSet,AmbientCapabilities,InaccessiblePaths \
  > "$evidence/unit-properties.txt"
grep -Fx 'DynamicUser=yes' "$evidence/unit-properties.txt"
grep -Fx 'ProtectSystem=strict' "$evidence/unit-properties.txt"
grep -Fx 'NoNewPrivileges=yes' "$evidence/unit-properties.txt"
sudo -n journalctl -u "$unit" --no-pager -o cat > "$evidence/unit.log"
grep -Fx ISOLATION_FIXTURE_PASS "$evidence/unit.log"
test ! -e "$work/write-probe/unexpected"
ss -H -ltn 'sport = :17800' > "$evidence/listeners.txt"
awk 'NF {n++; if ($4!="127.0.0.1:17800") bad=1} END {if (bad || n!=1) exit 1}' "$evidence/listeners.txt"
test "$(curl --noproxy '*' -s -o /dev/null -w '%{http_code}' -H 'Host: external.example' http://127.0.0.1:17800/healthz)" = 403
sudo -n systemctl stop "$unit"
if curl --noproxy '*' --silent --fail --max-time 2 http://127.0.0.1:17800/healthz >/dev/null; then
  echo LISTENER_STILL_ACTIVE
  exit 1
fi
printf '%s\n' 'LINUX_ISOLATION_PASS' | tee "$evidence/result.txt"

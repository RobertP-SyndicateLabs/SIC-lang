#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
cd "$repo"
rev="${1:?expected full commit SHA required}"
tree="${2:?expected tree SHA required}"
mode="${3:-fold}"
[[ "$rev" =~ ^[[:xdigit:]]{40}$ && "$tree" =~ ^[[:xdigit:]]{40}$ ]]
[[ "$(git rev-parse HEAD)" == "$rev" && "$(git rev-parse 'HEAD^{tree}')" == "$tree" ]]
test -z "$(git status --porcelain --untracked-files=all)"
test "$(go env GOVERSION)" = go1.26.4
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
case "$mode" in
 fold)
  [[ "$host" == android/arm64 && "$target" == android/arm64 && "$(uname -m)" == aarch64 ]]
  ;;
 linux-rehearsal)
  [[ "$host" == linux/amd64 && "$target" == linux/amd64 ]]
  ;;
 *) exit 2 ;;
esac
export TMPDIR="$(mktemp -d "${TMPDIR:-$HOME}/sic-h8g-final.XXXXXXXX")"
report="$TMPDIR/report.log"
echo "REPORT: $report"
{
 date -u
 go version
 printf 'MODE: %s HOST: %s TARGET: %s CGO: %s\n' "$mode" "$host" "$target" "$(go env CGO_ENABLED)"
 printf 'REVISION: %s\nTREE: %s\n' "$rev" "$tree"
 python3 --version
 bash "$d/qualify-maintained.sh" | tee "$TMPDIR/cli.log"
 w="$(sed -n 's/^WORK: //p' "$TMPDIR/cli.log")"
 (
  cd "$w/checkout"
  go test -count=1 ./...
  go vet ./...
  python3 -B -O tools/h71_differential.py "$w/candidate-cli"
  python3 -B -O tools/h7_signal.py "$w/candidate-cli"
 )
 bash "$d/time-maintained.sh" "$w"
 test -z "$(git status --porcelain --untracked-files=all)"
 echo "RAW: $w/maintained-timing.csv"
 if [[ "$mode" == fold ]]; then
  echo "DOT_H8G_ANDROID_ARM64_MAINTAINED_PASS $rev (race not run)"
 else
  echo "DOT_H8G_LINUX_REHEARSAL_PASS $rev (not native Fold evidence)"
 fi
 echo "REPORT: $report"
} 2>&1 | tee "$report"

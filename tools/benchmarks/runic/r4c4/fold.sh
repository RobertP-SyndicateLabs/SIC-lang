#!/usr/bin/env bash
# Physical Termux Android ARM64 qualification candidate. No physical results
# are claimed by the Linux report. Run only on the actual intended device.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
out="$2"
mode="${3:-qualify}"
test "$(uname -m)" = aarch64
test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
test "$(go env GOVERSION)" = go1.26.4
(cd "$here";sha256sum -c SHA256SUMS)
command -v git >/dev/null; command -v python3 >/dev/null; command -v taskset >/dev/null
printf 'PHYSICAL_FOLD_HOST\n';date -u;uname -a;go version
case "$mode" in
 qualify|measure|all) bash "$here/reproduce.sh" "$repo" "$out" "$mode" ;;
 *) echo 'use qualify, measure or all' >&2;exit 1;;
esac
echo "PHYSICAL_ARM64_${mode^^}_COMPLETE: $out"

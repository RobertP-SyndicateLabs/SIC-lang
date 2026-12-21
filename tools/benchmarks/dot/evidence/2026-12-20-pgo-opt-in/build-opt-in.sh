#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd -P)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
bench="$d/../2026-12-20-pgo-replication"
rev="${1:?Usage: bash build-opt-in.sh COMMIT TREE NEW_OUTPUT_DIR [LINUX_CPU]}"
tree="${2:?expected full tree hash}"
target="${3:?expected new output directory outside the checkout}"
[[ "$rev" =~ ^[a-f0-9]{40}$ && "$tree" =~ ^[a-f0-9]{40}$ ]]
test "$(git -C "$repo" rev-parse HEAD)" = "$rev"
test "$(git -C "$repo" rev-parse 'HEAD^{tree}')" = "$tree"
test -z "$(git -C "$repo" status --porcelain --untracked-files=all)"
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
test "$host" = "$(go env GOOS)/$(go env GOARCH)"
test "$(go env GOVERSION)" = go1.26.4
case "$host" in
 linux/amd64)
  cpu="${4:-$(python3 -c 'import os; print(min(os.sched_getaffinity(0)))')}"
  taskset -c "$cpu" true
  ;;
 android/arm64)
  test "$(uname -m)" = aarch64
  test "$#" = 3
  cpu=android-managed
  ;;
 *) echo "Unsupported native host: $host" >&2; exit 2 ;;
esac
parent="$(cd "$(dirname "$target")" && pwd -P)"
leaf="$(basename "$target")"
test "$leaf" != . && test "$leaf" != ..
dest="$parent/$leaf"
case "$dest/" in "$repo/"*) echo 'Output must be outside the checkout' >&2; exit 2 ;; esac
if [[ -e "$dest" || -L "$dest" ]]; then
  echo "Will not overwrite existing output: $dest" >&2
  exit 2
fi
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-pgo-review.XXXXXXXX")"
echo "WORK: $w"
{
  bash "$bench/build.sh" "$w" "$cpu"
  bash "$bench/qualify.sh" "$w"
  export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" GOMAXPROCS=1
  for bin in base pgo; do
    "$w/$bin.test" -test.v -test.run '^TestH8GSourceFingerprints$' >"$w/$bin.fingerprint.full"
    grep '^SOURCE_PARITY ' "$w/$bin.fingerprint.full" >"$w/$bin.fingerprint"
    test "$(wc -l < "$w/$bin.fingerprint")" -eq 36
  done
  cmp "$w/base.fingerprint" "$w/pgo.fingerprint"
  echo '36 source execution fingerprints match'
  test -z "$(git -C "$repo" status --porcelain --untracked-files=all)"
} 2>&1 | tee "$w/qualification.log"
# mkdir is exclusive: never replace a directory or symlink created while building.
mkdir "$dest"
cp "$w/pgo-cli" "$dest/sic-pgo"
cp "$w/base-cli" "$dest/sic-baseline"
cp "$w/mixed.pprof" "$dest/training.pprof"
cp "$w/qualification.log" "$dest/qualification.log"
{
  printf 'mode=review-only-opt-in\nbuilder_revision=%s\nbuilder_tree=%s\n' "$rev" "$tree"
  printf 'source_revision=ef70e8da56827e913befd8228362f090f64dc88d\n'
  printf 'source_tree=b212c327553c8b877734de411fd02b5c46175e29\n'
  printf 'host=%s\naffinity=%s\n' "$host" "$cpu"
  go version
} >"$dest/BUILD.txt"
(
  cd "$dest"
  sha256sum sic-pgo sic-baseline training.pprof qualification.log BUILD.txt > SHA256SUMS
  sha256sum -c SHA256SUMS
)
echo "DOT_PGO_OPT_IN_READY: $dest"

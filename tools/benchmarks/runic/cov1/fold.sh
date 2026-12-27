#!/usr/bin/env bash
# Run only on the physical Android ARM64 device; no timings or Android race claim.
set -euo pipefail
test "$#" = 3 || { echo 'Usage: bash fold.sh PUBLIC_REPO PUBLICATION_COMMIT NEW_OUTPUT_DIR' >&2; exit 2; }
repo="$(cd "$1" && pwd)"
pin="$2"
[[ "$pin" =~ ^[0-9a-f]{40}$ ]]
test "$(git -C "$repo" rev-parse HEAD)" = "$pin"
name=tools/benchmarks/runic/cov1
a="$(cd "$(dirname "$0")" && pwd)"
test "$a" = "$repo/$name"
git -C "$repo" diff --exit-code "$pin" -- "$name" >/dev/null
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
(cd "$a"; sha256sum -c SHA256SUMS)
umask 077
mkdir "$3"
out="$(cd "$3" && pwd)"
printf 'publication=%s\n' "$pin" | tee "$out/report.txt"
bash "$a/reproduce.sh" "$repo" "$out/qualification" fold 2>&1 | tee -a "$out/report.txt"
echo COV1_FOLD_PROCEDURE_COMPLETE | tee -a "$out/report.txt"
printf 'PRIVATE_EVIDENCE_DIRECTORY: %s\n' "$out"

#!/usr/bin/env bash
# Physical Android ARM64 correctness only. No Android race or performance claim.
set -Eeuo pipefail
test "$#" -eq 3 || { echo 'usage: fold.sh SOURCE_REPO EXACT_REVIEW_PIN NEW_OUTPUT_DIR' >&2; exit 64; }
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
test "$(uname -m)" = aarch64
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
SIC_RACE=0 bash "$here/reproduce.sh" "$@"
grep -Fxq 'FR1_INTEGRATION_REPRODUCTION_PASS platform=android/arm64 race=0' "$3/report.txt"
echo 'FR1_INTEGRATION_ANDROID_ARM64_CORRECTNESS_PASS (race not run; no performance qualification)'

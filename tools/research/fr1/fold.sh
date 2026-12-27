#!/usr/bin/env bash
# Physical Android-only entry point. No installation, remote writes or merge.
set -Eeuo pipefail
test "$#" -eq 3 || { echo "usage: fold.sh SOURCE_REPO EXACT_OVERLAY_COMMIT NEW_OUTPUT_DIR" >&2; exit 64; }
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
test "$(uname -m)" = aarch64
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
SIC_RACE=0 bash "$here/reproduce.sh" "$@"
grep -Fxq 'FR1_PUBLIC_REPRODUCTION_PASS platform=android/arm64 race=0' "$3/report.txt"
echo 'FR1_ANDROID_ARM64_CORRECTNESS_PASS (race not run; no performance qualification)'

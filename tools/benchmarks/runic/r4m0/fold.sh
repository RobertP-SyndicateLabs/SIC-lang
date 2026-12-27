#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
test "$(uname -m)" = aarch64;test "$(go env GOOS)/$(go env GOARCH)" = android/arm64;test "$(go env GOVERSION)" = go1.26.4
command -v python3 >/dev/null;command -v git >/dev/null
(cd "$here";sha256sum -c SHA256SUMS >/dev/null)
export R4M0_HOST_LABEL=fold-owner-android-arm64
bash "$here/reproduce.sh" "$1" "$2" "$3" "${4:-all}"

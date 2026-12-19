#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=82bfbc35bb832db4b4f3c8656a0f46a2b45c6639
tree=f47d3cd653355e813d8c81ccaf50da8efcb77f3f
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
work="$(mktemp -d)"
printf 'RESULTS: %s\n' "$work"
git clone -q --no-checkout --no-hardlinks "$repo" "$work/source"
git -C "$work/source" checkout -q --detach "$ref"
test "$(git -C "$work/source" rev-parse 'HEAD^{tree}')" = "$tree"
python3 -B -O "$here/build.py" "$work/source" "$work"
cd "$work"
python3 -B -O "$here/run.py" ./contract-probe "$@" | tee result.txt

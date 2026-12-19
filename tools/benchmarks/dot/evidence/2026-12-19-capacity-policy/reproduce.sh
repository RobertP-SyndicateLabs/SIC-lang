#!/usr/bin/env bash
# Read-only to the original checkout; build in an isolated temporary directory.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref='c35cbacd599181dbf5321a8f655c08a84ddc2f55'
expected_tree='028c98904d7de133dfa5070ac3a539b5461334e7'
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$expected_tree"
work="$(mktemp -d "${TMPDIR:-/tmp}/sic-capacity.XXXXXX")"
printf 'Capacity evidence retained in %s\n' "$work"
exec > >(tee "$work/run.log") 2>&1
date -u
go version
go env GOOS GOARCH CGO_ENABLED
python3 --version
printf 'Pinned runtime: %s %s\n' "$ref" "$expected_tree"
mkdir -p "$work/source"
git -C "$repo" archive "$ref" | tar -x -C "$work/source"
python3 "$here/build_probe.py" "$work/source" "$work"
cd "$work"
python3 "$here/run_capacity.py" --exe "$work/probe" "$@"
printf 'Capacity evidence retained in %s\n' "$work"

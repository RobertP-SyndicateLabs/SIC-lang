#!/usr/bin/env bash
# Reproduce the pinned R.4c.4 candidate on physical Android/ARM64.
# Only the nonsemantic symbol inspection step differs from R.4c.4.
set -euo pipefail
fix="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
out="$2"
mode="${3:-qualify}"
pin=5f8ac0350dc000e0e49c982abc4118a8469951d2
case "$mode" in qualify|measure|all) ;; *) echo 'use qualify, measure or all' >&2; exit 1;; esac
test "$(uname -m)" = aarch64
test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
test "$(go env GOVERSION)" = go1.26.4
command -v git >/dev/null; command -v python3 >/dev/null; command -v taskset >/dev/null
(cd "$fix"; sha256sum -c SHA256SUMS)
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
git -C "$repo" archive "$pin" tools/benchmarks/runic/r4c4 | tar -xf - -C "$scratch"
here="$scratch/tools/benchmarks/runic/r4c4"
(cd "$here"; sha256sum -c SHA256SUMS)
cp "$fix/inspect_symbols.go.txt" "$here/inspect_symbols.go"
python3 - "$here/reproduce.sh" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
lines = [line for line in s.splitlines() if line.startswith(' go tool nm -size ')]
assert len(lines) == 1 and 'machine-size.txt' in lines[0]
p.write_text(s.replace(lines[0], ' go run "$here/inspect_symbols.go" "$w/bench" > "$w/results/machine-size.txt"'))
PY
printf 'PHYSICAL_FOLD_HOST\n'; date -u; uname -a; go version
bash "$here/reproduce.sh" "$repo" "$out" "$mode"
echo "PHYSICAL_ARM64_${mode^^}_COMPLETE: $out"

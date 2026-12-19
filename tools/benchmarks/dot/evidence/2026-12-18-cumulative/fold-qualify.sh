#!/usr/bin/env bash
# Native qualification helper for the frozen Gate H and Dot candidate.
# Run from Termux on the physical device. Nothing here changes or pushes a branch.
set -euo pipefail
repo='https://github.com/RobertP-SyndicateLabs/SIC-lang.git'
h='391e294fb69601335d55c3451f3d49e74247a17c'
h_tree='650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3'
dot='8b0c5d4820b9d528aa39f4357f6bc6eea2fc5922'
dot_tree='9934fe2ddbad9ea4ab69e03699107336c52c33ad'
for tool in git go python3; do command -v "$tool" >/dev/null; done
here="$(cd "$(dirname "$0")" && pwd)"
temp_root="${TMPDIR:-/tmp}"
if [[ ! -d "$temp_root" && -n "${PREFIX:-}" && -d "$PREFIX/tmp" ]]; then
    temp_root="$PREFIX/tmp"
fi
work="$(mktemp -d "$temp_root/sic-native.XXXXXX")"
printf 'SIC qualification workspace: %s\n' "$work"
exec > >(tee "$work/qualification.log") 2>&1
date -u
go version
go env GOOS GOARCH CGO_ENABLED
git clone -q --no-checkout "$repo" "$work/repo"
git -C "$work/repo" worktree add --detach "$work/h" "$h"
git -C "$work/repo" worktree add --detach "$work/dot" "$dot"
test "$(git -C "$work/h" rev-parse 'HEAD^{tree}')" = "$h_tree"
test "$(git -C "$work/dot" rev-parse 'HEAD^{tree}')" = "$dot_tree"
git -C "$work/h" rev-parse HEAD 'HEAD^{tree}'
git -C "$work/dot" rev-parse HEAD 'HEAD^{tree}'
( cd "$work/h" && go build -buildvcs=false -o "$work/sic-h" ./cli )
( cd "$work/dot" && go build -buildvcs=false -o "$work/sic-dot" ./cli )
( cd "$work/dot" && go test -count=1 ./... && go vet ./... )
( cd "$work/dot" && python3 tools/h71_differential.py "$work/sic-dot" && python3 tools/h7_signal.py "$work/sic-dot" )
python3 - "$here" "$work" <<'PY'
import pathlib,subprocess,sys
source=pathlib.Path(sys.argv[1]); w=pathlib.Path(sys.argv[2])
cases=sorted((source/'fixtures').glob('*.sic'))+sorted((source/'sentinels'/'cases').glob('*.sic'))+sorted((source/'combined').glob('wide-*.sic'))
assert len(cases)==56, f"expected 56 fixture files, found {len(cases)}"
for case in cases:
    def evaluate(exe):
        p=subprocess.run([str(w/exe),'run',str(case)],capture_output=True,timeout=90)
        return p.returncode,p.stdout,p.stderr
    if evaluate('sic-h') != evaluate('sic-dot'):
        raise SystemExit('CLI parity mismatch: '+str(case.relative_to(source)))
print(f'CLI exit/status/diagnostic parity: {len(cases)} cases')
PY
printf 'Checks complete. Logs and native binaries retained in %s\n' "$work"

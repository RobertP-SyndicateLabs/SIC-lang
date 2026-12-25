#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=eb063eb4979d9ceffe436aae1c96a290987dae57
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 64982a353776e52122385111d40027fcacb6788b
# Prior setup script verified against pinned reviewed object; do not modify it.
git -C "$repo" show "$ref:tools/benchmarks/runic/r3b1/setup.sh" | cmp - "$d/../r3b1/setup.sh"
w="$1"; mode="$2"
bash "$d/../r3b1/setup.sh" "$w" "$mode"
for f in evaluate differential invoke; do cp "$d/$f.go.txt" "$w/compiler/r3b1a_${f}_test.go"; done
if [[ "$mode" == trace ]]; then
 cp "$d/replay.go.txt" "$w/compiler/r3b1a_replay_test.go"
 python3 - "$w/compiler" <<'PY'
import pathlib,sys
d=pathlib.Path(sys.argv[1])
p=d/'r3b1_differential_test.go';s=p.read_text();a='func r3b1RunSlots('
assert s.count(a)==1
p.write_text(s.replace(a,'func r3b1RunSlotsOriginal('))
p=d/'r3b1a_evaluate_test.go';s=p.read_text();a='op := p.stream.Code[pc]'
assert s.count(a)==1
p.write_text(s.replace(a,a+'\n r3b1aMarkKind(op.Kind)'))
PY
else
 cp "$d/timing.go.txt" "$w/compiler/r3b1a_timing_test.go"
fi

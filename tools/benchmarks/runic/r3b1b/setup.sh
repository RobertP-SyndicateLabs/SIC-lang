#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
git -C "$repo" show "$ref:tools/benchmarks/runic/r3b1a/setup.sh" | cmp - "$d/../r3b1a/setup.sh"
w="$1"; mode="$2"
bash "$d/../r3b1a/setup.sh" "$w" "$mode"
for f in evaluate differential invoke; do cp "$d/$f.go.txt" "$w/compiler/r3b1b_${f}_test.go"; done
if [[ "$mode" == trace ]]; then
 cp "$d/replay.go.txt" "$w/compiler/r3b1b_replay_test.go"
 python3 - "$w/compiler" <<'PY'
import pathlib,sys
d=pathlib.Path(sys.argv[1])
p=d/'r3b1a_differential_test.go';s=p.read_text();a='func r3b1aRunSlots('
assert s.count(a)==1
p.write_text(s.replace(a,'func r3b1aRunSlotsOriginal('))
p=d/'r3b1b_evaluate_test.go';s=p.read_text();a='op := p.stream.Code[pc]'
assert s.count(a)==1
p.write_text(s.replace(a,a+'\n r3b1bMarkKind(op.Kind)').replace('p.stream.Spans[pc]','r3b1bSpan(p,pc)'))
PY
else
 cp "$d/timing.go.txt" "$w/compiler/r3b1b_timing_test.go"
fi

#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
base=ef70e8da56827e913befd8228362f090f64dc88d
ref=1a4ed00170bd39e31318bbae315ce1b9cc082498
prior=bc077cdb9839a5d424e90dcef1e07fd6ae37162d
test "$(git -C "$repo" rev-parse "$base^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = bd518ff87f62232975a50a1593622884d09b4983
test "$(git -C "$repo" rev-parse "$prior^{tree}")" = 082174fb2b06217063833e2578f9c6115d2bbc93
test "$(go env GOVERSION)" = go1.26.4
w="$1"; mode="$2"; mkdir -p "$w"
git -C "$repo" archive "$base" | tar -x -C "$w"
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test mutation iteration; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/$f.go.txt" > "$w/compiler/r1_${f}_test.go"
done
git -C "$repo" show "ee68a41bb007e922f5c8f948d5e27cdf640271e4:tools/benchmarks/runic/r2c/matrix.go.txt" > "$w/compiler/r2c_matrix_test.go"
for f in codec qualification timing extra; do
 git -C "$repo" show "$prior:tools/benchmarks/runic/r3b0/$f.go.txt" > "$w/compiler/r3b_${f}_test.go"
done
for f in evaluate differential invoke; do cp "$d/$f.go.txt" "$w/compiler/r3b1_${f}_test.go"; done
if [[ "$mode" == trace ]]; then
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/phases.go.txt" > "$w/compiler/r1_phases_test.go"
 cp "$d/replay.go.txt" "$w/compiler/r3b1_replay_test.go"
 cp "$d/qualification.go.txt" "$w/compiler/r3b1_qualification_test.go"
 bash "$d/trace-overlay.sh" "$w"
else
 python3 - "$w/compiler/canonical_bridge.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a="type canonicalExecutor struct {"
assert s.count(a)==1
s=s.replace(a,a+"\n r1Body func(*canonicalExecutor,*canonical.Undertaking,*canonicalFrame) canonicalResult\n r1Trace func(string,canonical.Span)\n r2SlotTrace func(string,int,bool,string)")
a="result := e.passage(work.Body, frame)"
assert s.count(a)==1
p.write_text(s.replace(a,"var result canonicalResult\n if e.r1Body != nil {result=e.r1Body(e,work,frame)} else {result=e.passage(work.Body,frame)}"))
PY
 python3 - "$w/compiler/r2c_matrix_test.go" <<'PY3'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a="[]int{0, 1, 10, 100, 512, 1000, 10000}"
assert s.count(a)==1
p.write_text(s.replace(a,"[]int{0, 1, 10, 25, 100, 200, 300, 512, 1000, 10000}"))
PY3
 cp "$d/timing.go.txt" "$w/compiler/r3b1_timing_test.go"
fi

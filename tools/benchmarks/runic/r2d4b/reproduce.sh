#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
base=ef70e8da56827e913befd8228362f090f64dc88d
ref=1a4ed00170bd39e31318bbae315ce1b9cc082498
test "$(git -C "$repo" rev-parse "$base^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = bd518ff87f62232975a50a1593622884d09b4983
test "$(go env GOVERSION)" = go1.26.4
w="$(mktemp -d)"
echo "R.2d4b scratch: $w"
git -C "$repo" archive "$base" | tar -x -C "$w"
# Exact pinned R.2b evaluator and verifiers; no source edits to them.
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test mutation iteration; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/$f.go.txt" > "$w/compiler/r1_${f}_test.go"
done
git -C "$repo" show "ee68a41bb007e922f5c8f948d5e27cdf640271e4:tools/benchmarks/runic/r2c/matrix.go.txt" > "$w/compiler/r2c_matrix_test.go"
prior=84ddcbd79328b132952226c24b5099883e17945c
test "$(git -C "$repo" rev-parse "$prior^{tree}")" = 1509827e555d591ce745961c578102e78a711eb5
for f in arithmetic evaluate differential qualification invoke matrix; do
 git -C "$repo" show "$prior:tools/benchmarks/runic/r2d4/$f.go.txt" > "$w/compiler/r2d4_${f}_test.go"
done
for f in evaluate differential qualification invoke timing; do cp "$d/$f.go.txt" "$w/compiler/r2d4b_${f}_test.go"; done
python3 - "$w/compiler/canonical_bridge.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old="type canonicalExecutor struct {"
assert s.count(old)==1
s=s.replace(old,old+"\n r1Body func(*canonicalExecutor,*canonical.Undertaking,*canonicalFrame) canonicalResult\n r1Trace func(string,canonical.Span)\n r2SlotTrace func(string,int,bool,string)")
old="result := e.passage(work.Body, frame)"
assert s.count(old)==1
s=s.replace(old,"var result canonicalResult\n if e.r1Body != nil {result=e.r1Body(e,work,frame)} else {result=e.passage(work.Body,frame)}")
p.write_text(s)
m=p.parent/"r2c_matrix_test.go"
s=m.read_text()
a="[]int{0, 1, 10, 100, 512, 1000, 10000}"
assert s.count(a)==1
m.write_text(s.replace(a,"[]int{0, 10, 25, 50, 100, 200, 300, 512, 10000}"))
PY
# Only the selected R2c matrix test is run in this trace-free overlay. The
# existing R2b differential suites require their separate trace-enabled overlay.
cd "$w"
go test -pgo=off -count=1 -v -run '^TestR2D4B(Arithmetic|Differential|Concurrent|LiteralAndAliasing|Alternating)$' ./compiler
go vet ./compiler
go test -pgo=off -c -o "$w/r2d4b.test" ./compiler
echo "BINARY: $w/r2d4b.test"
go tool objdump -s 'compiler\.\(\*r1Prepared\)\.executeR2d4b$' "$w/r2d4b.test" | grep -E 'CALL.*(sicInteger.add|r2d4Scratch)' || true
python3 -B "$d/measure.py" "$w/r2d4b.test" "${1:-$w/results}" "${2:-auto}"
cp "$d/crossover.go.txt" "$w/compiler/r2d4b_crossover_test.go"
go test -pgo=off -c -o "$w/r2d4b-cross.test" ./compiler
python3 -B "$d/crossover.py" "$w/r2d4b-cross.test" "${1:-$w/results}" "${2:-auto}"
go test -pgo=off -race -count=1 -v -run '^TestR2D4B(Concurrent|LiteralAndAliasing|Alternating)$' ./compiler

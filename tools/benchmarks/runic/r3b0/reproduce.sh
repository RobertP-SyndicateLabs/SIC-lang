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
test "$(git -C "$repo" rev-parse '2de79db5c459f41c1fd326faed99543d72ba48a7^{tree}')" = 3a6ac2044c2a2c347c751526adc35ae273e71710
test "$(git -C "$repo" rev-parse 'ee68a41bb007e922f5c8f948d5e27cdf640271e4^{tree}')" = 90b0d7305bdf4391a861ce5d09ce6c128f5bf87d
test "$(go env GOVERSION)" = go1.26.4
w="$(mktemp -d)"
echo "R.3b0 scratch: $w"
git -C "$repo" archive "$base" | tar -x -C "$w"
# Exact pinned R.2b evaluator and verifiers; no source edits to them.
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test mutation iteration; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/$f.go.txt" > "$w/compiler/r1_${f}_test.go"
done
git -C "$repo" show "ee68a41bb007e922f5c8f948d5e27cdf640271e4:tools/benchmarks/runic/r2c/matrix.go.txt" > "$w/compiler/r2c_matrix_test.go"
for f in codec qualification timing; do cp "$d/$f.go.txt" "$w/compiler/r3b_${f}_test.go"; done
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
m.write_text(s.replace(a,"[]int{0, 10, 25, 50, 75, 100, 200, 300, 512, 10000}"))
PY
cd "$w"
go test -pgo=off -count=1 -v -run '^TestR3B(Qualification|Bounds|Ownership|Unsupported)$' ./compiler
go vet ./compiler
go test -pgo=off -c -o "$w/r3b.test" ./compiler
echo "BINARY: $w/r3b.test"
python3 -B "$d/measure.py" "$w/r3b.test" "${1:-$w/results}" "${2:-auto}"
cp "$d/extra.go.txt" "$w/compiler/r3b_extra_test.go"
go test -pgo=off -count=1 -v -run '^TestR3BExtra$' ./compiler
go test -pgo=off -race -count=1 -v -run '^TestR3B(Ownership|Qualification)$' ./compiler
clean="$(mktemp -d)"
git -C "$repo" archive "$base" | tar -x -C "$clean"
cd "$clean"
go test -pgo=off -count=1 ./...
go vet ./...

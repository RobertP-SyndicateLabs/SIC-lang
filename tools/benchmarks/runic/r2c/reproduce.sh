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
echo "R.2c scratch: $w"
git -C "$repo" archive "$base" | tar -x -C "$w"
# Exact pinned R.2b evaluator and verifiers; no source edits to them.
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test mutation iteration; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/$f.go.txt" > "$w/compiler/r1_${f}_test.go"
done
cp "$d/matrix.go.txt" "$w/compiler/r2c_matrix_test.go"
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
PY
# Only the selected R2c matrix test is run in this trace-free overlay. The
# existing R2b differential suites require their separate trace-enabled overlay.
cd "$w"
go test -pgo=off -c -o "$w/r2c.test" ./compiler
echo "BINARY: $w/r2c.test"
python3 -B "$d/measure.py" "$w/r2c.test" "${1:-$w/results}" "${2:-auto}" "${3:-4}" "${4:-30ms}"

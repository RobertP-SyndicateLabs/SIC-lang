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
echo "R.2d1 scratch: $w"
git -C "$repo" archive "$base" | tar -x -C "$w"
# Exact pinned R.2b evaluator and verifiers; no source edits to them.
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test mutation iteration; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r2b/$f.go.txt" > "$w/compiler/r1_${f}_test.go"
done
git -C "$repo" show "ee68a41bb007e922f5c8f948d5e27cdf640271e4:tools/benchmarks/runic/r2c/matrix.go.txt" > "$w/compiler/r2c_matrix_test.go"
cp "$d/profile.go.txt" "$w/compiler/r2d_profile_test.go"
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
q=p.parent.parent/"canonical/validate.go"
s=q.read_text()
start=s.index("\tvalidator := &semanticValidator{\n\t\tsource: name,")
end=s.index("\n}\n\nfunc (v *semanticValidator) fail(",start)
# Duplicate only the existing validator body for phase attribution;
# original CHECK implementation is unchanged.
q.write_text(s+"\nfunc R2DValidateParsed(manuscript *Manuscript,name string)(result *Manuscript,err error){\n"+s[start:end]+"\n}\n")
m=p.parent/"r2c_matrix_test.go"
s=m.read_text()
a="[]int{0, 1, 10, 100, 512, 1000, 10000}"
assert s.count(a)==1
s=s.replace(a,"[]int{0, 10, 25, 50, 75, 100, 200, 300, 512, 10000}")
a="cells := r2cCells()"
assert s.count(a)==1
s=s.replace(a,"cells := r2cCells(); filtered:=cells[:0]; for _,c:=range cells {if (c.name==\"counter\"||c.name==\"nested\") && c.n!=10000 {filtered=append(filtered,c)}}; cells=filtered")
m.write_text(s)
PY
# Only the selected R2c matrix test is run in this trace-free overlay. The
# existing R2b differential suites require their separate trace-enabled overlay.
cd "$w"
go test -pgo=off -c -o "$w/r2c.test" ./compiler
echo "BINARY: $w/r2c.test"
python3 -B "$d/measure.py" "$w/r2c.test" "${1:-$w/results}" "${2:-auto}"

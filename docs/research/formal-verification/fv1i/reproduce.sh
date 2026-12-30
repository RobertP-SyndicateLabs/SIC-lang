#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 4
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
leanbin=$(cd "$2" && pwd);gobin=$(cd "$3" && pwd)
test ! -e "$4"; mkdir "$4"; out=$(cd "$4" && pwd)
case "$out/" in "$repo/"*) exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
base=540cd017fc7090c27f6e1944537b5027230982f7
tree=706d4c36c212d0002a614fd42e2e71036c7d95f9
prior=ac435f097ed3a7ac944feeb68dc56a94844aa925
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
for f in FV1f FV1h; do git -C "$repo" show "$prior:docs/research/formal-verification/fv1h/$f.lean" | cmp - "$here/$f.lean"; done
mkdir "$out/src" "$out/model" "$out/evidence" "$out/trace-src"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
(cd "$out/src";git init -q;git add -f .;test "$(git write-tree)" = "$tree")
cp "$here/fv1i_test.go.in" "$out/src/compiler/fv1i_test.go"
cp "$here/FV1f.lean" "$here/FV1h.lean" "$here/FV1i.lean" "$here/Bridge.lean" "$out/model/"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 LEAN_NUM_THREADS=1 GOCACHE="$out/cache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
e="$out/evidence";export FV1I_RECORDS="$e/records.jsonl" FV1I_OUTCOMES="$e/outcomes.jsonl"
(cd "$out/src";go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1iWitness$' -v ./compiler | tee "$e/go.log")
python3 "$here/check.py" "$e" | tee "$e/python.log"
cp "$e/Specs.lean" "$out/model/"
(
 cd "$out/model";export LEAN_PATH=.
 lean -o FV1f.olean FV1f.lean
 lean -o FV1h.olean FV1h.lean
 lean -o FV1i.olean FV1i.lean
 leanchecker -v FV1i
 leanexport FV1i -- SIC.FV1i.statement_correspondence SIC.FV1i.program_correspondence SIC.FV1i.failed_statement_no_continuation SIC.FV1i.bounded_cutoff_no_continuation > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean -o Specs.olean Specs.lean
 leanchecker -v Specs
 leanexport Specs -- cert0_0 cert0_1 cert0_2 cert0_3 cert1_0 cert1_1 cert1_2 cert1_3 > "$e/certificates.ndjson"
 lean4lean --import "$e/certificates.ndjson"
 lean --run Bridge.lean "$e/model-input.tsv" "$e/lean-output.tsv"
 cmp "$e/model-input.tsv" "$e/lean-output.tsv"
 python3 "$here/negative.py" lean "$out/model" "$e"
)
(
 cd "$out/src"
 export FV1I_RECORDS="$e/records-regression.jsonl" FV1I_OUTCOMES="$e/outcomes-regression.jsonl"
 go test -buildvcs=false -pgo=off -count=1 ./...
 cmp "$e/records.jsonl" "$FV1I_RECORDS";cmp "$e/outcomes.jsonl" "$FV1I_OUTCOMES"
 export FV1I_RECORDS="$e/records-race.jsonl" FV1I_OUTCOMES="$e/outcomes-race.jsonl"
 go test -race -buildvcs=false -pgo=off -count=1 -run '^TestFV1iWitness$' -v ./compiler
 cmp "$e/records.jsonl" "$FV1I_RECORDS";cmp "$e/outcomes.jsonl" "$FV1I_OUTCOMES"
 go vet ./...
 go build -buildvcs=false -pgo=off -o "$e/sic" ./cli
 python3 "$here/cli.py" "$e/sic" "$e"
)
git -C "$repo" archive "$base" | tar xf - -C "$out/trace-src"
cp "$here/fv1i_test.go.in" "$out/trace-src/compiler/fv1i_test.go"
cp "$here/trace/cov2c_trace.go.in" "$out/trace-src/compiler/cov2c_trace.go"
cp "$here/trace/fv1i_trace_test.go.in" "$out/trace-src/compiler/fv1i_trace_test.go"
(cd "$out/trace-src";python3 "$here/trace/instrument.py"; SIC_COV2_EVIDENCE="$e" go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1iTrace$' -v ./compiler)
for f in compiler/canonical_bridge.go compiler/canonical_accounting.go compiler/cov2c_evaluator.go; do git -C "$repo" show "$base:$f" > "$out/trace-src/$f"; done
rm "$out/trace-src/compiler/cov2c_trace.go" "$out/trace-src/compiler/fv1i_trace_test.go"
python3 "$here/negative.py" go "$out/trace-src" "$e"
for f in compiler/canonical_bridge.go compiler/canonical_accounting.go compiler/cov2c_evaluator.go; do git -C "$repo" show "$base:$f" | cmp - "$out/trace-src/$f"; done
(cd "$out/src";git diff --exit-code;test "$(git write-tree)" = "$tree")
(cd "$e";sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1I_REPRODUCTION_PASS

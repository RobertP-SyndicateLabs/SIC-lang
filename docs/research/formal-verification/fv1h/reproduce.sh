#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 4
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
leanbin=$(cd "$2" && pwd)
gobin=$(cd "$3" && pwd)
test ! -e "$4"; mkdir "$4"; out=$(cd "$4" && pwd)
case "$out/" in "$repo/"*) exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
base=f9963d434850457e7fa5917676a0bee28cb27471
prior=5e1a218d30a11e050ced266ddc5cd22f56305eec
tree=061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
git -C "$repo" show "$prior:docs/research/formal-verification/fv1g/FV1f.lean" | cmp - "$here/FV1f.lean"
mkdir "$out/src" "$out/model" "$out/evidence"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
(cd "$out/src";git init -q;git add -f .;test "$(git write-tree)" = "$tree")
cp "$here/fv1h_test.go.in" "$out/src/compiler/fv1h_test.go"
cp "$here/FV1f.lean" "$here/FV1h.lean" "$here/Bridge.lean" "$out/model/"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 LEAN_NUM_THREADS=1 GOCACHE="$out/cache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
e="$out/evidence";export FV1H_RECORDS="$e/records.jsonl" FV1H_OUTCOMES="$e/outcomes.jsonl"
(cd "$out/src";go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1hWitness$' -v ./compiler)
python3 "$here/check.py" "$e"
cp "$e/Specs.lean" "$out/model/"
(
 cd "$out/model"; export LEAN_PATH=.
 lean -o FV1f.olean FV1f.lean
 lean -o FV1h.olean FV1h.lean
 leanchecker -v FV1h
 leanexport FV1h -- SIC.FV1h.guard_correspondence SIC.FV1h.statement_correspondence SIC.FV1h.program_correspondence SIC.FV1h.failed_statement_no_continuation SIC.FV1h.bounded_cutoff_no_continuation > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean -o Specs.olean Specs.lean
 leanchecker -v Specs
 leanexport Specs -- spec0_certificate spec1_certificate spec2_certificate spec3_certificate spec4_certificate > "$e/certificates-export.ndjson"
 lean4lean --import "$e/certificates-export.ndjson"
 lean --run Bridge.lean "$e/model-input.tsv" "$e/lean-output.tsv"
 cmp "$e/model-input.tsv" "$e/lean-output.tsv"
 python3 "$here/negative.py" lean "$out/model" "$e" | tee "$e/negative-lean.log"
)
(
 cd "$out/src"
 export FV1H_RECORDS="$e/records-regression.jsonl" FV1H_OUTCOMES="$e/outcomes-regression.jsonl"
 go test -buildvcs=false -pgo=off -count=1 ./...
 cmp "$e/records.jsonl" "$FV1H_RECORDS";cmp "$e/outcomes.jsonl" "$FV1H_OUTCOMES"
 go vet ./...
 go build -buildvcs=false -pgo=off -o "$e/sic" ./cli
 python3 "$here/cli.py" "$e/sic" "$e"
)
python3 "$here/negative.py" go "$out/src" "$e" | tee "$e/negative-go.log"
(cd "$out/src";git diff --exit-code;test "$(git write-tree)" = "$tree")
(cd "$e";sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1H_REPRODUCTION_PASS

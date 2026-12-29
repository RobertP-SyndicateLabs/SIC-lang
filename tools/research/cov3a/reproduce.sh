#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
root=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
base=4d7748b59a3b36973155a69b9e769979c104ae1c
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
(cd "$root"; sha256sum -c SHA256SUMS)
mkdir "$out/work" "$out/trace" "$out/rows"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
(cd "$out/work"
git init -q
git add -f .
test "$(git write-tree)" = 081c3091acdfac0df599c51605bf41e133902e7b
git apply --index "$root/COV3A.patch"
test "$(git write-tree)" = "$(cat "$root/candidate-tree.txt")"
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3A' -count=1 -v
go test ./... -count=1
go vet ./...
if test "$(go env GOOS)" = linux; then go test -race ./compiler -run '^TestCOV3A|^TestCOV2' -count=1; else echo RACE_NOT_RUN; fi
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
)
(cd "$root"; python3 cli.py "$out/sic" nested.sic)
cp -a "$out/work/." "$out/trace/"
(cd "$out/trace"
cp "$root/trace/cov2c_trace.go.in" compiler/cov2c_trace.go
cp "$root/trace/cov3a_trace_test.go.in" compiler/cov3a_trace_test.go
python3 "$root/trace/instrument.py"
gofmt -w compiler/canonical_bridge.go compiler/canonical_accounting.go compiler/cov2c_evaluator.go compiler/cov2c_trace.go compiler/cov3a_trace_test.go
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3AValues$' -count=1 -v
cp compiler/cov2c_evaluator.go "$out/good.go"
for fault in swapped-quotient wrong-remainder omit-post corrupt-capture; do
 cp "$out/good.go" compiler/cov2c_evaluator.go
 python3 "$root/negative.py" "$fault"
 gofmt -w compiler/cov2c_evaluator.go
 if go test ./compiler -run '^TestCOV3A(Oracle|Values)$' -count=1 > "$out/negative-$fault.log" 2>&1; then echo NEGATIVE_SURVIVED "$fault"; exit 1; fi
 grep -q -- '--- FAIL: TestCOV3A' "$out/negative-$fault.log"
 echo NEGATIVE_CAUGHT "$fault"
done
cp "$out/good.go" compiler/cov2c_evaluator.go
go test ./compiler -run '^TestCOV3AValues$' -count=1
)
(cd "$out/rows";sha256sum -c "$root/decoded-rows.sha256")
echo COV3A_RESEARCH_QUALIFICATION_PASS

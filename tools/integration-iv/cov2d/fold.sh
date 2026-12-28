#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$1
out=$2
mode=${3:-qualify}
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
base=5799f03faa4d7e4491b0a76b1af3b824d3070f25
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = a8d0c3141fdcef23e1568e30e0c44c27472c588a
(cd "$here"; sha256sum -c SHA256SUMS)
if [ "$mode" = measure ]; then
 test -f "$out/QUALIFIED"
 out=$(cd "$out" && pwd)
 (cd "$out/work"; go test -c -pgo=off -o "$out/bench.test" ./compiler)
 for seed in 527 528 529; do python3 "$here/perf.py" "$out/bench.test" "$seed" | tee "$out/paired-$seed.jsonl"; done
 echo COV2D_MEASURE_COMPLETE
 exit
fi
test "$mode" = qualify
mkdir -p "$out";out=$(cd "$out" && pwd)
mkdir "$out/work" "$out/trace" "$out/rows"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
(cd "$out/work"; git init -q; git add -f .; test "$(git write-tree)" = a8d0c3141fdcef23e1568e30e0c44c27472c588a; git apply --index "$here/COV2D.patch"; test "$(git write-tree)" = "$(cat "$here/evidence/candidate-tree.txt")"; SIC_COV2_EVIDENCE="$out/rows" go test -pgo=off ./compiler -run '^TestCOV2' -count=1 -v; go test -pgo=off ./... -count=1; go vet ./...; if [ "$(go env GOOS)" = linux ];then go test -race ./compiler -run '^TestCOV2' -count=1;else echo ANDROID_RACE_NOT_RUN;fi; go build -o "$out/sic" ./cli)
test "$("$out/sic" run "$here/nested.sic")" = 11
test "$("$out/sic" runic-nested "$here/nested.sic" Parent 5)" = 11
if "$out/sic" runic "$here/nested.sic" Parent 5 >"$out/old.stdout" 2>"$out/old.stderr"; then exit 1; fi
test ! -s "$out/old.stdout"
cp -a "$out/work/." "$out/trace/"
(cd "$out/trace"; for f in "$here"/trace/*.go.in; do cp "$f" "compiler/$(basename "$f" .in)";done; python3 "$here/trace/instrument.py"; gofmt -w compiler/cov2c_trace*.go compiler/cov2d_trace_test.go compiler/cov2c_evaluator.go compiler/canonical_bridge.go compiler/canonical_accounting.go; SIC_COV2_EVIDENCE="$out/rows" go test -pgo=off ./compiler -run '^TestCOV2(COrderedTrace|DValueTrace)$' -count=1 -v)
(cd "$out/rows"; sha256sum -c "$here/evidence/decoded-rows.sha256")
(cd "$out/trace"; cp compiler/cov2c_evaluator.go "$out/guarded.go";for fault in omit-post premature-capture swapped-args capture-value;do
 cp "$out/guarded.go" compiler/cov2c_evaluator.go
 python3 "$here/trace/negative.py" "$fault"
 gofmt -w compiler/cov2c_evaluator.go
 if go test ./compiler -run '^TestCOV2(COrderedTrace|CShapes|DValueTrace)$' -count=1 >"$out/negative-$fault.log" 2>&1;then echo FAULT_SURVIVED; exit 1;fi
 grep -q 'FAIL: TestCOV2' "$out/negative-$fault.log"
done
cp "$out/guarded.go" compiler/cov2c_evaluator.go
go test ./compiler -run '^TestCOV2DValueTrace' -count=1)
touch "$out/QUALIFIED"
echo COV2D_CORRECTNESS_COMPLETE

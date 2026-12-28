#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$1; out=$2; mkdir -p "$out"; out=$(cd "$out" && pwd)
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
test "$(go env GOVERSION)" = go1.26.4
base=5799f03faa4d7e4491b0a76b1af3b824d3070f25
test "$(git -C "$repo" rev-parse "$base^{tree}")" = a8d0c3141fdcef23e1568e30e0c44c27472c588a
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out/work" "$out/trace" "$out/rows"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
for f in "$here"/overlay/*.in; do cp "$f" "$out/work/compiler/$(basename "$f" .in)";done
(cd "$out/work"; SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV2' -count=1 -v; go test -pgo=off ./... -count=1; go vet ./...; go test -race ./compiler -run '^TestCOV2' -count=1; go build -o "$out/sic" ./cli)
cp -a "$out/work/." "$out/trace/"
(cd "$out/trace"; for f in "$here"/trace/*.go.in; do cp "$f" "compiler/$(basename "$f" .in)";done; python3 "$here/trace/instrument.py"; gofmt -w compiler/cov2c_trace*.go compiler/cov2c_evaluator_test.go compiler/canonical_bridge.go compiler/canonical_accounting.go; SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV2COrderedTrace$' -count=1 -v)
for f in "$out"/rows/*.jsonl; do gzip -dc "$here/evidence/$(basename "$f").gz" | cmp - "$f";done
echo COV2C_REPRODUCTION_PASS
(cd "$out/trace"; cp compiler/cov2c_evaluator_test.go "$out/guarded.go"
for fault in omit-post premature-capture swapped-args; do
 cp "$out/guarded.go" compiler/cov2c_evaluator_test.go
 python3 "$here/trace/negative.py" "$fault"
 gofmt -w compiler/cov2c_evaluator_test.go
 if go test ./compiler -run '^TestCOV2C(OrderedTrace|Shapes)$' -count=1 > "$out/negative-$fault.txt" 2>&1;then echo "FAULT_SURVIVED $fault"; exit 1;fi
 grep -q 'FAIL: TestCOV2C' "$out/negative-$fault.txt"
done
cp "$out/guarded.go" compiler/cov2c_evaluator_test.go
go test ./compiler -run '^TestCOV2COrderedTrace$' -count=1)
echo COV2C_NEGATIVE_REPLAY_PASS

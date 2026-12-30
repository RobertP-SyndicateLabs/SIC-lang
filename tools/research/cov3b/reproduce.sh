#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
root=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
mode=${3:-full}
test "$mode" = full || test "$mode" = replay
base=f9963d434850457e7fa5917676a0bee28cb27471
base_tree=061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$base_tree"
(cd "$root"; sha256sum -c SHA256SUMS)
mkdir "$out/work" "$out/trace" "$out/rows"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
(cd "$out/work"
git init -q
git add -f .
test "$(git write-tree)" = "$base_tree"
git apply --index "$root/COV3B.patch"
test "$(git write-tree)" = "$(cat "$root/candidate-tree.txt")"
git -c user.name='SIC local candidate replay' -c user.email='qualification@example.invalid' commit -q -m 'COV.3b isolated replay'
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3B' -count=1 -v
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
if test "$mode" = full; then
  if test "$(go env GOOS)" = linux; then
    SIC_RACE=1 bash tools/qualify-h7.sh
  else
    SIC_RACE=0 bash tools/qualify-h7.sh
    echo NON_LINUX_RACE_NOT_RUN
  fi
fi
git diff --quiet
test "$(git write-tree)" = "$(cat "$root/candidate-tree.txt")"
)
python3 "$root/cli.py" "$out/sic" "$out/work" | tee "$out/cli.jsonl"
cmp "$out/cli.jsonl" "$root/evidence/cli.jsonl"
git -C "$out/work" archive HEAD | tar -xf - -C "$out/trace"
(cd "$out/trace"
cp "$root/trace/cov2c_trace.go.in" compiler/cov2c_trace.go
cp "$root/trace/cov3b_trace_test.go.in" compiler/cov3b_trace_test.go
python3 "$root/trace/instrument.py"
gofmt -w compiler/canonical_bridge.go compiler/canonical_accounting.go compiler/cov2c_evaluator.go compiler/cov2c_trace.go compiler/cov3b_trace_test.go
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3BValues$' -count=1 -v
cp compiler/cov2c_evaluator.go "$out/good.go"
if test "$mode" = full; then
 for fault in eager-and eager-or omit-not false-literal omit-rhs-charge; do
  cp "$out/good.go" compiler/cov2c_evaluator.go
  python3 "$root/negative.py" "$fault"
  gofmt -w compiler/cov2c_evaluator.go
  if go test ./compiler -run '^TestCOV3B(Oracle|Values)$' -count=1 > "$out/negative-$fault.log" 2>&1; then echo NEGATIVE_SURVIVED "$fault"; exit 1; fi
  grep -q -- '--- FAIL: TestCOV3B' "$out/negative-$fault.log"
  echo NEGATIVE_CAUGHT "$fault"
 done | tee "$out/negative-summary.txt"
 cmp "$out/negative-summary.txt" "$root/evidence/negative-summary.txt"
 cp "$out/good.go" compiler/cov2c_evaluator.go
 go test ./compiler -run '^TestCOV3BValues$' -count=1
fi
)
(cd "$out/rows";sha256sum -c "$root/decoded-rows.sha256")
python3 "$root/recount.py" "$out/rows" | tee "$out/recount.txt"
cmp "$out/recount.txt" "$root/evidence/recount.txt"
if test "$mode" = full; then
 echo COV3B_RESEARCH_QUALIFICATION_PASS
else
 echo COV3B_DETERMINISTIC_REPLAY_PASS
fi

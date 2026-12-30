#!/usr/bin/env bash
# Exact combined correctness qualification on Linux or Android ARM64.
# Usage: fold.sh RESEARCH_CLONE NEW_RESULTS [APP_DIR COV_DIR AIC_DIR COV3A_PREFIX_GZ]
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONOPTIMIZE=0
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
out="$2"
test "$#" = 2 || test "$#" = 6
app=$(cd "${3:-$repo/tools/research/app3}" && pwd)
cov=$(cd "${4:-$repo/tools/research/cov3b}" && pwd)
aic=$(cd "${5:-$repo/tools/research/aic1c}" && pwd)
historical=$(realpath "${6:-$repo/tools/research/cov3a/evidence/cov3a-prefix.jsonl.gz}")
base=f9963d434850457e7fa5917676a0bee28cb27471
base_tree=061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
tree=754e0a54c82943287dc7c3504373f48e0d8f220a
test "$(go env GOVERSION)" = go1.26.4
host=$(go env GOHOSTOS)
focused=${SIC_VII_FOCUSED_ONLY:-0}
if test "$host" = android; then
 test "$(go env GOHOSTARCH)" = arm64
 test "$focused" = 0
fi
test "$focused" = 0 || { test "$focused" = 1 && test "$host" = linux; }
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$base_tree"
test "$(cat "$here/candidate-tree.txt")" = "$tree"
(cd "$here";sha256sum -c SHA256SUMS)
mkdir "$out";out=$(cd "$out" && pwd)
mkdir "$out/rows" "$out/trace" "$out/aic"
export GOPATH="${GOPATH:-$out/gopath}" GOCACHE="${GOCACHE:-$out/gocache}"
git clone --quiet --no-hardlinks --no-checkout "$repo" "$out/work"
git -C "$out/work" config core.autocrlf false
git -C "$out/work" checkout --detach "$base"
cd "$out/work"
GIT_INDEX_FILE="$out/patch.index" git read-tree "$base_tree"
GIT_INDEX_FILE="$out/patch.index" git apply --cached "$here/INTEGRATION_VII.patch"
test "$(GIT_INDEX_FILE="$out/patch.index" git write-tree)" = "$tree"
python3 "$here/reconcile.py" "$PWD" "$app" "$cov" "$aic" | tee "$out/reconciliation.txt"
cmp "$here/evidence/reconciliation.txt" "$out/reconciliation.txt"
python3 "$here/adapt_aic.py" "$PWD" "$aic" | tee "$out/aic-rebind.txt"
cmp "$here/evidence/aic-rebind.txt" "$out/aic-rebind.txt"
git add internal/aic docs/aic
test "$(git write-tree)" = "$tree"
git diff --name-only acd8e01cc8e6d5e899bba60bad55f0badb9684f5 "$tree" | diff - <(printf '%s\n' docs/aic/schemas/check-request.schema.json docs/aic/schemas/check-response.schema.json internal/aic/aic.go internal/aic/capabilities.json)
git diff --cached --name-only | diff - "$here/CHANGED_PATHS"
git -c user.name='SIC qualification reproduction' -c user.email=qualification@example.invalid commit --quiet -m 'Integration VII exact combined correctness reproduction'
test "$(git rev-parse HEAD^{tree})" = "$tree"
test -z "$(git status --porcelain)"
echo INTEGRATION_VII_EXACT_TREE_AND_STRUCTURED_UNION_PASS
go version;go env GOHOSTOS GOHOSTARCH CGO_ENABLED;python3 --version
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
python3 "$app/normalize.py" "$app/catalog.csv" > "$out/catalog.jsonl"
cmp "$out/catalog.jsonl" "$app/catalog.jsonl"
go test -count=1 -v -run '^(TestAPP3|TestMetadataResourceContinuationSuccess)' ./compiler | tee "$out/app-focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_COUNT charges=2 polls=4' "$out/app-focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_KEYS charges=2 polls=7' "$out/app-focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_MERGE charges=3 polls=10' "$out/app-focused.log"
python3 "$app/qualify.py" "$out/sic" "$out/work" "$app" > "$out/app-cli.jsonl"
cmp "$out/app-cli.jsonl" "$app/evidence/cli.jsonl"
cp "$app/stats.go.in" "$out/stats.go"
go run "$out/stats.go" examples/seismic_catalog_audit.sic "$out/catalog.jsonl" > "$out/app-api.txt"
cmp "$out/app-api.txt" "$app/evidence/api.txt"
python3 "$app/negative.py" "$out/work" > "$out/app-negative.log"
cmp "$out/app-negative.log" "$app/evidence/negative.log"
python3 "$app/poll_negative.py" "$out/work" > "$out/app-poll-negative.log"
cmp "$out/app-poll-negative.log" "$app/evidence/poll-negative.log"
"$out/sic" run "$app/uppercase.sic" > "$out/app-uppercase.txt"
cmp "$out/app-uppercase.txt" "$app/evidence/uppercase.txt"
echo APP3_EXACT_COMBINED_EVIDENCE_PASS
test "$(sha256sum "$historical"|cut -d' ' -f1)" = ac389e9ca368ce2edcf6075c7d67d16af5864019fee37f9b30cbfc7d37b1648a
gzip -dc "$historical" > "$out/historical-prefix.jsonl"
test "$(sha256sum "$out/historical-prefix.jsonl"|cut -d' ' -f1)" = 2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8
test "$(wc -l < "$out/historical-prefix.jsonl")" = 32276
test "$(wc -c < "$out/historical-prefix.jsonl")" = 18109432
"$out/sic" stream examples/evidence_audit_stream.sic "$out/historical-prefix.jsonl" > "$out/historical-file.txt"
"$out/sic" stream examples/evidence_audit_stream.sic < "$out/historical-prefix.jsonl" > "$out/historical-stdin.txt"
cmp "$out/historical-file.txt" "$out/historical-stdin.txt"
printf 'EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32\n' | cmp - "$out/historical-file.txt"
echo INTEGRATION_VI_HISTORICAL_STREAM_EXACT_PASS
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3B' -count=1 -v | tee "$out/cov-focused.log"
python3 "$cov/cli.py" "$out/sic" "$out/work" > "$out/cov-cli.jsonl"
cmp "$out/cov-cli.jsonl" "$cov/evidence/cli.jsonl"
git archive HEAD | tar -xf - -C "$out/trace"
(
cd "$out/trace"
cp "$cov/trace/cov2c_trace.go.in" compiler/cov2c_trace.go
cp "$cov/trace/cov3b_trace_test.go.in" compiler/cov3b_trace_test.go
python3 "$cov/trace/instrument.py"
gofmt -w compiler/canonical_bridge.go compiler/canonical_accounting.go compiler/cov2c_evaluator.go compiler/cov2c_trace.go compiler/cov3b_trace_test.go
SIC_COV2_EVIDENCE="$out/rows" go test ./compiler -run '^TestCOV3BValues$' -count=1 -v | tee "$out/cov-trace.log"
cp compiler/cov2c_evaluator.go "$out/good.go"
for fault in eager-and eager-or omit-not false-literal omit-rhs-charge; do
 cp "$out/good.go" compiler/cov2c_evaluator.go
 python3 "$cov/negative.py" "$fault"
 gofmt -w compiler/cov2c_evaluator.go
 if go test ./compiler -run '^TestCOV3B(Oracle|Values)$' -count=1 > "$out/cov-negative-$fault.log" 2>&1; then echo NEGATIVE_SURVIVED "$fault"; exit 1; fi
 grep -q -- '--- FAIL: TestCOV3B' "$out/cov-negative-$fault.log"
 echo NEGATIVE_CAUGHT "$fault"
done | tee "$out/cov-negative-summary.txt"
cmp "$out/cov-negative-summary.txt" "$cov/evidence/negative-summary.txt"
cp "$out/good.go" compiler/cov2c_evaluator.go
go test ./compiler -run '^TestCOV3BValues$' -count=1
)
(cd "$out/rows";sha256sum -c "$cov/decoded-rows.sha256")
python3 "$cov/recount.py" "$out/rows" | tee "$out/cov-recount.txt"
cmp "$out/cov-recount.txt" "$cov/evidence/recount.txt"
echo COV3B_EXACT_COMBINED_EVIDENCE_PASS
python3 "$aic/refresh_manifest.py" "$PWD" > "$out/aic-manifest.txt"
go test -count=1 -v ./internal/aic | tee "$out/aic-direct.log"
go list -deps ./internal/aic > "$out/aic-dependencies.log"
! grep -Fx 'github.com/RobertP-SyndicateLabs/SIC-lang/compiler' "$out/aic-dependencies.log"
python3 "$here/qualify-aic.py" "$out/sic" "$PWD" "$out/aic" | tee "$out/aic-process.log"
gzip -dc "$here/evidence/aic-process-rows.jsonl.gz" | cmp - "$out/aic/process-rows.jsonl"
python3 "$aic/replay_prior.py" "$aic/evidence/process-rows.jsonl.gz" "$out/aic/process-rows.jsonl" | tee "$out/aic-prior.log"
python3 "$aic/replay_prior.py" "$aic/evidence/historical-process-rows.jsonl.gz" "$out/aic/process-rows.jsonl" | tee "$out/aic-historical.log"
if test "$host" = linux || python3 -c 'import jsonschema' >/dev/null 2>&1; then
 python3 "$aic/validate-schemas.py" "$out/aic/process-rows.jsonl" "$PWD" | tee "$out/aic-schema.log"
else
 echo AIC_SCHEMA_DIRECT_NOT_RUN_NON_LINUX_EXACT_LINUX_VALIDATED_REPLAY
fi
python3 "$aic/negative.py" "$PWD" "$out/aic" | tee "$out/aic-negative.log"
cmp "$out/aic-negative.log" "$aic/evidence/negative.log"
python3 "$aic/route-smoke.py" "$out/sic" "$PWD" > "$out/aic-route-smoke.log"
cmp "$out/aic-route-smoke.log" "$aic/evidence/route-smoke.log"
python3 "$here/coexistence.py" "$out/sic" "$here/coexistence.sic" > "$out/coexistence.jsonl"
cmp "$here/evidence/coexistence.jsonl" "$out/coexistence.jsonl"
echo AIC1C_REBOUND_COMBINED_EVIDENCE_PASS
if test "$focused" = 1; then
 test "$(git rev-parse HEAD^{tree})" = "$tree"
 test -z "$(git status --porcelain)"
 echo INTEGRATION_VII_FOCUSED_REPLAY_COMPLETE_H7_SEPARATELY_REQUIRED
 exit 0
fi
if test "$host" = linux; then
 SIC_RACE=1 bash tools/qualify-h7.sh | tee "$out/h7.log"
 grep -q 'H7_AUTOMATED_PASS.*race=1' "$out/h7.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh | tee "$out/h7.log"
 grep -q 'H7_AUTOMATED_PASS.*race=0' "$out/h7.log"
 echo NON_LINUX_RACE_NOT_RUN
fi
test "$(git rev-parse HEAD^{tree})" = "$tree"
test -z "$(git status --porcelain)"
echo INTEGRATION_VII_COMBINED_CORRECTNESS_COMPLETE
if test "$host" = android; then echo SIC_VII_FOLD_CORRECTNESS_PASS; fi

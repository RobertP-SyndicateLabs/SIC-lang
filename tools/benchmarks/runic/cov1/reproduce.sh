#!/usr/bin/env bash
# Correctness only, disposable Linux reproduction or Android via fold.sh.
set -euo pipefail
test "$#" -ge 2 && test "$#" -le 3 || { echo "Usage: bash reproduce.sh SOURCE_REPO NEW_OUTPUT [linux|fold]" >&2; exit 2; }
a="$(cd "$(dirname "$0")" && pwd)"
source_repo="$(cd "$1" && pwd)"
mode="${3:-linux}"
case "$mode" in
 linux) platform=linux/amd64 ;;
 fold) platform=android/arm64 ;;
 *) echo "Unsupported reproduction mode: $mode" >&2; exit 2 ;;
esac
pin=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
hist=ef70e8da56827e913befd8228362f090f64dc88d
test "$(git -C "$source_repo" rev-parse "$pin^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$source_repo" rev-parse "$hist^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = "$platform"
test "$(go env GOOS)/$(go env GOARCH)" = "$platform"
python3 -c 'import sys; assert sys.version_info >= (3,11)'
(cd "$a"; sha256sum -c SHA256SUMS)
mkdir "$2"; w="$(cd "$2" && pwd)"
# This directory stays local; the caller controls any future sharing.
mkdir -p "$w/repo" "$w/cli-baseline" "$w/evidence" "$w/trace" "$w/negative" "$w/cli-oracle" "$w/tmp"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2 GOCACHE="$w/cache" GOPATH="$w/gopath" TMPDIR="$w/tmp"
unset GOFLAGS
{
 date -u
 go version
 go env GOHOSTOS GOHOSTARCH GOOS GOARCH CGO_ENABLED
 python3 --version
 printf 'baseline=%s historical_cli_oracle=%s mode=%s\n' "$pin" "$hist" "$mode"
} > "$w/evidence/host.txt"
git -C "$source_repo" archive "$pin" | tar -xf - -C "$w/repo"
git -C "$source_repo" archive "$pin" | tar -xf - -C "$w/cli-baseline"
cp -a "$a/additions/." "$w/repo/"
(
 cd "$w/repo"
 git apply --check "$a/COV1.patch"
 git apply "$a/COV1.patch"
 sha256sum -c "$a/CANDIDATE_CHANGED_FILES.sha256"
 (cd compiler/testdata/cov1; sha256sum -c "$a/evidence/FROZEN_FIXTURES.sha256")
)
(
 cd "$w/repo"
 SIC_COV1_EVIDENCE="$w/evidence" go test -p=1 -pgo=off ./compiler -run '^TestCOV1' -count=1 -v | tee "$w/evidence/focused.log"
 go test -p=1 -pgo=off ./... -count=1 | tee "$w/evidence/full.log"
 go vet -p=1 ./... 2>&1 | tee "$w/evidence/vet.log"
 go build -p=1 -pgo=off -buildvcs=false -o "$w/candidate-cli" ./cli
 for n in 1 2; do
  GOMAXPROCS="$n" go test -p=1 -pgo=off ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$w/evidence/handshake-$n.log"
 done
 if test "$mode" = linux; then
  go test -race -p=1 -pgo=off ./... -count=1 | tee "$w/evidence/race.log"
  for n in 1 2; do
   GOMAXPROCS="$n" go test -p=1 -pgo=off -race ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$w/evidence/handshake-race-$n.log"
  done
 else
  echo 'Android race detection not run' | tee "$w/evidence/race-not-run.txt"
 fi
)
(cd "$w/cli-baseline"; go build -p=1 -pgo=off -buildvcs=false -o "$w/baseline-cli" ./cli)
(cd "$w"; sha256sum candidate-cli baseline-cli > evidence/binary-hashes.txt)
python3 "$a/evidence/cli.py" "$w" | tee "$w/evidence/new-cli.log"
git -C "$source_repo" archive "$hist" tools/benchmarks/dot/evidence | tar -x -C "$w/cli-oracle"
python3 -B -O "$w/cli-oracle/tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py" "$w/evidence/policy-fixtures.json"
cmp "$a/evidence/policy-fixtures.json" "$w/evidence/policy-fixtures.json"
python3 "$a/evidence/policy.py" "$w" "$w/evidence/policy-fixtures.json" | tee "$w/evidence/policy-parity.log"
python3 -B -O "$w/cli-oracle/tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/baseline-cli" --candidate "$w/candidate-cli" --qualify-only | tee "$w/evidence/cli-parity.log"
(
 cd "$w/repo"
 python3 -B -O tools/h71_differential.py "$w/candidate-cli" | tee "$w/evidence/h71.log"
 python3 -B -O tools/h7_signal.py "$w/candidate-cli" | tee "$w/evidence/h7.log"
 python3 -B -O tools/integration-i/reproduce/live-preview.py "$w/candidate-cli" | tee "$w/evidence/live-preview.log"
)
# Frozen comparison rows are losslessly compressed in the repository.
mkdir "$w/archived-jsonl"
for f in oracle prefix ordered-traces clq-oracle; do
 gzip -dc "$a/evidence/$f.jsonl.gz" > "$w/archived-jsonl/$f.jsonl"
done
(cd "$w/archived-jsonl"; sha256sum -c "$a/evidence/DECODED_JSONL.sha256")
cp -a "$w/repo/." "$w/trace/"
cp -a "$w/repo/." "$w/negative/"
python3 "$a/evidence/instrument.py" "$w/trace"
python3 "$a/evidence/adapt_clq.py" "$a/evidence/historical-clq-trace-source.txt" "$w/trace/compiler/cov1_clq_trace_test.go"
(
 cd "$w/trace"
 gofmt -w compiler/{canonical_bridge,canonical_accounting,observation_scope,runic_preview_evaluator,cov1_trace_test,cov1_clq_trace_test}.go
 cmp compiler/cov1_trace_test.go "$a/trace-sources/cov1_trace_test.go"
 cmp compiler/cov1_clq_trace_test.go "$a/trace-sources/cov1_clq_trace_test.go"
 SIC_COV1_EVIDENCE="$w/evidence" R4C1_CLQ_ORACLE="$w/archived-jsonl/clq-oracle.jsonl" go test -p=1 -pgo=off ./compiler -run '^TestCOV1(OrderedTrace|CLQ)$' -count=1 -v | tee "$w/evidence/trace.log"
)
# Verifiers already compare actual canonical and Runic event sequences; insist
# the recorded deterministic witnesses also match the original archived bytes.
for f in oracle prefix ordered-traces; do
 cmp "$w/evidence/$f.jsonl" "$w/archived-jsonl/$f.jsonl"
done
echo COV1_DETERMINISTIC_EVIDENCE_MATCH
python3 "$a/evidence/negative.py" "$w/negative" "$w/evidence" "$(command -v go)" | tee "$w/evidence/negatives.log"
diff -qr "$w/negative" "$w/repo"
(cd "$w/repo"; sha256sum -c "$a/CANDIDATE_CHANGED_FILES.sha256")
(cd "$w"; sha256sum -c evidence/binary-hashes.txt)
if test "$mode" = fold; then
 echo "COV1_FOLD_CORRECTNESS_PASS baseline=$pin (Android race not run)"
else
 echo "COV1_LINUX_CORRECTNESS_PASS baseline=$pin (Linux race passed)"
fi

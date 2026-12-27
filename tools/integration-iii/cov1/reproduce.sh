#!/usr/bin/env bash
# Exact isolated opt-in candidate reconstruction and correctness qualification.
# No remote writes, installations, pushes, source checkout mutations or timings.
set -Eeuo pipefail
test "$#" -eq 4 || { echo "Usage: reproduce.sh SOURCE_REPO EXACT_PUBLICATION_SHA NEW_OUTPUT linux|fold" >&2; exit 2; }
a="$(cd "$(dirname "$0")" && pwd)"
source_repo="$(git -C "$1" rev-parse --show-toplevel)"
publication="$2"
[[ "$publication" =~ ^[0-9a-f]{40}$ ]]
test "$(git -C "$source_repo" rev-parse HEAD)" = "$publication"
test "$a" = "$source_repo/tools/integration-iii/cov1"
test -z "$(git -C "$source_repo" status --porcelain -- tools/integration-iii/cov1)"
base=30230221b2756b8c6f06f5acd48bf062596802d5
base_tree=2f9f266fabee4aeafc204e3889376724c6423269
candidate_tree=4553684569eef609f65f02329392fa81b768e3e7
hist=ef70e8da56827e913befd8228362f090f64dc88d
test "$(git -C "$source_repo" rev-parse "$base^{tree}")" = "$base_tree"
test "$(git -C "$source_repo" rev-parse "$hist^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
mode="$4"
case "$mode" in
 linux) platform=linux/amd64; export SIC_RACE=1 ;;
 fold) platform=android/arm64; export SIC_RACE=0 ;;
 *) exit 2 ;;
esac
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2
unset GOFLAGS
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = "$platform"
test "$(go env GOOS)/$(go env GOARCH)" = "$platform"
if test "$mode" = fold; then test "$(uname -m)" = aarch64; test "$(go env CGO_ENABLED)" = 1; fi
python3 -c 'import sys; assert sys.version_info >= (3,11)'
(cd "$a"; sha256sum -c SHA256SUMS)
w="$(python3 - "$3" "$source_repo" <<'PY'
import pathlib,sys
q=pathlib.Path(sys.argv[1]).resolve()
r=pathlib.Path(sys.argv[2]).resolve()
assert not q.exists() and q!=r and r not in q.parents, "output must be new and outside the source checkout"
print(q)
PY
)"
umask 077
mkdir "$w"
mkdir -p "$w/cli-baseline" "$w/evidence" "$w/trace" "$w/negative" "$w/cli-oracle" "$w/tmp" "$w/comparison"
export GOCACHE="$w/cache" GOPATH="$w/gopath" TMPDIR="$w/tmp"
qualify() {
 printf 'PUBLICATION=%s\nBASE=%s\nBASE_TREE=%s\nCANDIDATE_TREE=%s\nMODE=%s\n' "$publication" "$base" "$base_tree" "$candidate_tree" "$mode"
 go version
 go env GOHOSTOS GOHOSTARCH GOOS GOARCH CGO_ENABLED
 python3 --version
 git clone --no-hardlinks --no-checkout --local "$source_repo" "$w/repo"
 git -C "$w/repo" checkout --detach "$base"
 git -C "$w/repo" apply --index "$a/COV1-INTEGRATION.patch"
 cp -a "$a/additions/." "$w/repo/"
 (
  cd "$w/repo"
  git add -f compiler/runic_preview_cov1_test.go compiler/testdata/cov1
  test "$(git write-tree)" = "$candidate_tree"
  git -c user.name='COV.1 local reproduction' -c user.email='research@local.invalid' -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -m 'COV.1 local candidate reconstruction'
  test "$(git rev-parse HEAD^)" = "$base"
  test "$(git rev-parse HEAD^{tree})" = "$candidate_tree"
  test -z "$(git status --porcelain)"
  sha256sum -c "$a/CANDIDATE_CHANGED_FILES.sha256"
  (cd compiler/testdata/cov1; sha256sum -c "$a/evidence/FROZEN_FIXTURES.sha256")
  SIC_COV1_EVIDENCE="$w/evidence" go test -p=1 -pgo=off ./compiler -run '^TestCOV1' -count=1 -v | tee "$w/evidence/focused.log"
  # Ordinary and race full suites, vet, build, historical corpus and signal checks.
  bash tools/qualify-h7.sh | tee "$w/evidence/h7-h6.log"
  test "$(git rev-parse HEAD^{tree})" = "$candidate_tree"
  SIC_RUNIC_GENERATED_START=0 SIC_RUNIC_GENERATED_COUNT=256 go test -p=1 -pgo=off -count=1 -v ./compiler -run '^TestRunicGeneratedDifferential$' > "$w/evidence/generated-0-255.txt"
  SIC_RUNIC_GENERATED_START=256 SIC_RUNIC_GENERATED_COUNT=4096 go test -p=1 -pgo=off -count=1 -v ./compiler -run '^TestRunicGeneratedDifferential$' > "$w/evidence/generated-256-4351.txt"
  python3 "$a/evidence/verify_generated.py" "$w/evidence" | tee "$w/evidence/generated-summary.txt"
  go build -p=1 -pgo=off -buildvcs=false -o "$w/candidate-cli" ./cli
  for n in 1 2; do
   GOMAXPROCS="$n" go test -p=1 -pgo=off ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$w/evidence/handshake-$n.log"
   if test "$mode" = linux; then
    GOMAXPROCS="$n" go test -p=1 -pgo=off -race ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$w/evidence/handshake-race-$n.log"
   fi
  done
 )
 git -C "$source_repo" archive "$base" | tar -xf - -C "$w/cli-baseline"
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
  python3 -B "$a/evidence/process_parity.py" "$w/baseline-cli" "$w/candidate-cli" "$w/evidence/processes.jsonl" | tee "$w/evidence/process-summary.txt"
  python3 -B -O tools/integration-i/reproduce/live-preview.py "$w/candidate-cli" | tee "$w/evidence/live-preview.log"
 )
 mkdir "$w/archived-jsonl"
 for f in oracle prefix ordered-traces clq-oracle; do
  gzip -dc "$a/evidence/$f.jsonl.gz" > "$w/archived-jsonl/$f.jsonl"
 done
 (cd "$w/archived-jsonl"; sha256sum -c "$a/evidence/DECODED_JSONL.sha256")
 for d in trace negative comparison; do
  git -C "$w/repo" archive HEAD | tar -xf - -C "$w/$d"
 done
 python3 "$a/evidence/instrument.py" "$w/trace"
 python3 "$a/evidence/adapt_clq.py" "$a/evidence/historical-clq-trace-source.txt" "$w/trace/compiler/cov1_clq_trace_test.go"
 (
  cd "$w/trace"
  gofmt -w compiler/{canonical_bridge,canonical_accounting,observation_scope,runic_preview_evaluator,cov1_trace_test,cov1_clq_trace_test}.go
  cmp compiler/cov1_trace_test.go "$a/trace-sources/cov1_trace_test.go"
  cmp compiler/cov1_clq_trace_test.go "$a/trace-sources/cov1_clq_trace_test.go"
  SIC_COV1_EVIDENCE="$w/evidence" R4C1_CLQ_ORACLE="$w/archived-jsonl/clq-oracle.jsonl" go test -p=1 -pgo=off ./compiler -run '^TestCOV1(OrderedTrace|CLQ)$' -count=1 -v | tee "$w/evidence/trace.log"
 )
 for f in oracle prefix ordered-traces; do
  cmp "$w/evidence/$f.jsonl" "$w/archived-jsonl/$f.jsonl"
 done
 echo COV1_DETERMINISTIC_EVIDENCE_MATCH
 python3 "$a/evidence/negative.py" "$w/negative" "$w/evidence" "$(command -v go)" | tee "$w/evidence/negatives.log"
 diff -qr "$w/negative" "$w/comparison"
 (cd "$w/repo"; sha256sum -c "$a/CANDIDATE_CHANGED_FILES.sha256"; test "$(git rev-parse HEAD^{tree})" = "$candidate_tree"; test -z "$(git status --porcelain)")
 (cd "$w"; sha256sum -c evidence/binary-hashes.txt)
 test "$(git -C "$source_repo" rev-parse HEAD)" = "$publication"
 test -z "$(git -C "$source_repo" status --porcelain -- tools/integration-iii/cov1)"
 if test "$mode" = fold; then
  echo "COV1_INTEGRATION_ANDROID_ARM64_CORRECTNESS_PASS tree=$candidate_tree (race not run)"
 else
  echo "COV1_INTEGRATION_LINUX_CORRECTNESS_PASS tree=$candidate_tree (race passed)"
 fi
}
qualify 2>&1 | tee "$w/report.txt"
(cd "$w"; find evidence -type f -print0 | sort -z | xargs -0 sha256sum > EVIDENCE_SHA256SUMS)
printf 'PRIVATE_EVIDENCE_DIRECTORY: %s\n' "$w"

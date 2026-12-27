#!/usr/bin/env bash
# Exact FR.1 + COV.1 common-parent candidate, correctness reproduction only.
# No remote writes, installation, timing measurements or maintained checkout modifications.
set -Eeuo pipefail
test "$#" = 4 || { echo 'usage: reproduce.sh FULL_REPO EXACT_REVIEW_PIN NEW_OUTPUT linux|fold' >&2; exit 64; }
here="$(cd "$(dirname "$0")" && pwd -P)"
source="$(git -C "$1" rev-parse --show-toplevel)"
pin="$2"
[[ "$pin" =~ ^[0-9a-f]{40}$ ]]
test "$(git -C "$source" rev-parse HEAD)" = "$pin"
base=30230221b2756b8c6f06f5acd48bf062596802d5
bt=2f9f266fabee4aeafc204e3889376724c6423269
candidate=a8d0c3141fdcef23e1568e30e0c44c27472c588a
hist=ef70e8da56827e913befd8228362f090f64dc88d
test "$(git -C "$source" rev-parse "$base^{tree}")" = "$bt"
test "$(git -C "$source" rev-parse "$hist^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
fr="$source/tools/integration-iii/fr1"
cov="$source/tools/integration-iii/cov1"
test -z "$(git -C "$source" status --porcelain -- tools/integration-iii/{fr1,cov1})"
if [[ "$here/" == "$source/"* ]]; then
    rel=${here#"$source/"}
    test -z "$(git -C "$source" status --porcelain -- "$rel")"
fi
mode="$4"
case "$mode" in
    linux) platform=linux/amd64; export SIC_RACE=1;;
    fold) platform=android/arm64; export SIC_RACE=0;;
    *) exit 64;;
esac
export GOENV=off GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 GOSUMDB=off GOPROXY=off
unset GOFLAGS GOEXPERIMENT SIC_RUNIC_GENERATED_START SIC_RUNIC_GENERATED_COUNT SIC_COV1_EVIDENCE
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = "$platform"
test "$(go env GOOS)/$(go env GOARCH)" = "$platform"
if test "$mode" = fold; then test "$(uname -m)" = aarch64; test "$(go env CGO_ENABLED)" = 1; fi
python3 -c 'import sys; assert sys.version_info >= (3,11)'
(cd "$here"; sha256sum -c SHA256SUMS)
(cd "$fr"; sha256sum -c SHA256SUMS >/dev/null)
(cd "$cov"; sha256sum -c SHA256SUMS >/dev/null)
w="$(python3 - "$3" "$source" "$here" <<'PY'
import pathlib,sys
p,r,h=(pathlib.Path(s).resolve() for s in sys.argv[1:])
if p.exists() or p == r or r in p.parents or p == h or h in p.parents:
    raise SystemExit("output must be new and outside input directories")
print(p)
PY
)"
umask 077
mkdir "$w"
mkdir -p "$w/cli-baseline" "$w/evidence" "$w/trace" "$w/negative" "$w/comparison" "$w/cli-oracle" "$w/tmp"
export GOCACHE="$w/cache" GOPATH="$w/gopath" TMPDIR="$w/tmp"
e="$w/evidence"
qualify() {
    printf 'PUBLICATION=%s\nBASE=%s\nBASE_TREE=%s\nCOMBINED_TREE=%s\nMODE=%s\n' "$pin" "$base" "$bt" "$candidate" "$mode"
    go version
    go env GOHOSTOS GOHOSTARCH GOOS GOARCH CGO_ENABLED
    python3 --version
    git init -q "$w/repo"
    git -C "$w/repo" fetch --quiet --no-tags --no-recurse-submodules "$source" "$base"
    git -C "$w/repo" checkout --quiet --detach "$base"
    bash "$here/reconstruct.sh" "$w/repo" "$fr" "$cov" | tee "$e/union.txt"
    (
      cd "$w/repo"
      test "$(git write-tree)" = "$candidate"
      sha256sum -c "$here/CANDIDATE_CHANGED_PATHS.sha256"
      git -c user.name='Integration III reproduction' -c user.email='research@local.invalid' -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -m 'Integration III common-parent candidate reproduction'
      test "$(git rev-parse HEAD^)" = "$base"
      test "$(git rev-parse HEAD^{tree})" = "$candidate"
      test -z "$(git status --porcelain)"
      (cd compiler/testdata/cov1; sha256sum -c "$cov/evidence/FROZEN_FIXTURES.sha256")
      python3 "$cov/evidence/verify_frozen.py" compiler/testdata/cov1/pairs.jsonl.gz | tee "$e/frozen-oracle.txt"
      go test -p=1 -pgo=off ./compiler -run '^TestFR1' -count=1 -v | tee "$e/fr1-focused.txt"
      grep -q 'FR1_EXACT_ORACLE cases=1308 inline=1117 expanded=191 max39460=2' "$e/fr1-focused.txt"
      SIC_COV1_EVIDENCE="$e" go test -p=1 -pgo=off ./compiler -run '^TestCOV1' -count=1 -v | tee "$e/cov1-focused.txt"
      go build -p=1 -pgo=off -buildvcs=false -o "$w/candidate-cli" ./cli
    )
    git -C "$source" archive "$base" | tar -xf - -C "$w/cli-baseline"
    (cd "$w/cli-baseline"; go build -p=1 -pgo=off -buildvcs=false -o "$w/baseline-cli" ./cli)
    (cd "$w"; sha256sum candidate-cli baseline-cli > evidence/binary-hashes.txt)
    (
      cd "$w/repo"
      python3 "$here/fr1-combined-cli.py" "$fr" > "$e/fr1-expected.jsonl"
      cmp "$e/fr1-expected.jsonl" "$here/fr1-combined-expected.jsonl"
      python3 "$here/fr1-combined-cli.py" "$fr" "$w/baseline-cli" "$w/candidate-cli" docs/language-design/H62_DOMAIN_CONTRACT.json > "$e/fr1-combined-cli.jsonl"
      cmp "$e/fr1-combined-cli.jsonl" "$e/fr1-expected.jsonl"
      tail -1 "$e/fr1-combined-cli.jsonl"
      "$w/candidate-cli" run "$fr/example.sic" > "$e/fr1-example.txt"
      cmp "$e/fr1-example.txt" "$fr/example-output.txt"
    )
    python3 "$cov/evidence/cli.py" "$w" | tee "$e/cov1-new-cli.log"
    git -C "$source" archive "$hist" tools/benchmarks/dot/evidence | tar -x -C "$w/cli-oracle"
    python3 -B -O "$w/cli-oracle/tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py" "$e/policy-fixtures.json"
    cmp "$cov/evidence/policy-fixtures.json" "$e/policy-fixtures.json"
    python3 "$cov/evidence/policy.py" "$w" "$e/policy-fixtures.json" | tee "$e/policy-parity.log"
    python3 -B -O "$w/cli-oracle/tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/baseline-cli" --candidate "$w/candidate-cli" --qualify-only | tee "$e/cli-parity.log"
    (
      cd "$w/repo"
      python3 -B "$cov/evidence/process_parity.py" "$w/baseline-cli" "$w/candidate-cli" "$e/processes.jsonl" | tee "$e/process-summary.txt"
      python3 -B -O tools/integration-i/reproduce/live-preview.py "$w/candidate-cli" | tee "$e/live-preview.log"
      grep -Fx 'RUNIC_CLI_LIVE_BUDGET_REFUSAL_PASS' "$e/live-preview.log"
      grep -q '^RUNIC_CLI_LIVE_CANCEL_PASS 130 ' "$e/live-preview.log"
      go test -p=1 -pgo=off -run '^TestRunicWorkSelection' -count=1 -v ./compiler ./cli | tee "$e/pr3-selection.txt"
      SIC_RUNIC_GENERATED_START=0 SIC_RUNIC_GENERATED_COUNT=256 go test -p=1 -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$e/generated-0-255.txt"
      SIC_RUNIC_GENERATED_START=256 SIC_RUNIC_GENERATED_COUNT=4096 go test -p=1 -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$e/generated-256-4351.txt"
      python3 "$cov/evidence/verify_generated.py" "$e" | tee "$e/generated-summary.txt"
      for n in 1 2; do
        GOMAXPROCS="$n" go test -p=1 -pgo=off ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$e/handshake-$n.log"
        if test "$mode" = linux; then
          GOMAXPROCS="$n" go test -p=1 -pgo=off -race ./compiler -run '^TestCOV1LiveCancellation$' -count=10 -v | tee "$e/handshake-race-$n.log"
        fi
      done
      bash tools/qualify-h7.sh | tee "$e/h7-h6.log"
      grep -Fx "H68_QUALIFICATION_PASS commit=$(git rev-parse HEAD) race=$SIC_RACE" "$e/h7-h6.log"
      grep -Fx "H7_AUTOMATED_PASS revision=$(git rev-parse HEAD) race=$SIC_RACE review=pending" "$e/h7-h6.log"
    )
    mkdir "$w/archived-jsonl"
    for f in oracle prefix ordered-traces clq-oracle; do
      gzip -dc "$cov/evidence/$f.jsonl.gz" > "$w/archived-jsonl/$f.jsonl"
    done
    (cd "$w/archived-jsonl"; sha256sum -c "$cov/evidence/DECODED_JSONL.sha256")
    for d in trace negative comparison; do
      git -C "$w/repo" archive HEAD | tar -xf - -C "$w/$d"
    done
    python3 "$cov/evidence/instrument.py" "$w/trace"
    python3 "$cov/evidence/adapt_clq.py" "$cov/evidence/historical-clq-trace-source.txt" "$w/trace/compiler/cov1_clq_trace_test.go"
    (
      cd "$w/trace"
      gofmt -w compiler/{canonical_bridge,canonical_accounting,observation_scope,runic_preview_evaluator,cov1_trace_test,cov1_clq_trace_test}.go
      cmp compiler/cov1_trace_test.go "$cov/trace-sources/cov1_trace_test.go"
      cmp compiler/cov1_clq_trace_test.go "$cov/trace-sources/cov1_clq_trace_test.go"
      SIC_COV1_EVIDENCE="$e" R4C1_CLQ_ORACLE="$w/archived-jsonl/clq-oracle.jsonl" go test -p=1 -pgo=off ./compiler -run '^TestCOV1(OrderedTrace|CLQ)$' -count=1 -v | tee "$e/trace.log"
    )
    for f in oracle prefix ordered-traces; do
      cmp "$e/$f.jsonl" "$w/archived-jsonl/$f.jsonl"
    done
    echo COV1_DETERMINISTIC_EVIDENCE_MATCH
    python3 "$cov/evidence/negative.py" "$w/negative" "$e" "$(command -v go)" | tee "$e/negatives.log"
    diff -qr "$w/negative" "$w/comparison"
    (
      cd "$w/repo"
      sha256sum -c "$here/CANDIDATE_CHANGED_PATHS.sha256"
      test "$(git rev-parse HEAD^{tree})" = "$candidate"
      test -z "$(git status --porcelain)"
      # Rollback rehearsal in this disposable checkout, not a remote ref.
      local_rev="$(git rev-parse HEAD)"
      git checkout --quiet --detach "$base"
      test "$(git rev-parse HEAD^{tree})" = "$bt"
      test -z "$(git status --porcelain)"
      git checkout --quiet --detach "$local_rev"
      test "$(git rev-parse HEAD^{tree})" = "$candidate"
      test -z "$(git status --porcelain)"
      echo "DISPOSABLE_ROLLBACK_RESTORE_PASS base=$bt candidate=$candidate"
    )
    (cd "$w"; sha256sum -c evidence/binary-hashes.txt)
    test "$(git -C "$source" rev-parse HEAD)" = "$pin"
    test -z "$(git -C "$source" status --porcelain -- tools/integration-iii/{fr1,cov1})"
    (cd "$here"; sha256sum -c SHA256SUMS >/dev/null)
    if test "$mode" = fold; then
      echo "INTEGRATION_III_COMBINED_ANDROID_ARM64_CORRECTNESS_PASS tree=$candidate (race not run)"
    else
      echo "INTEGRATION_III_COMBINED_LINUX_CORRECTNESS_PASS tree=$candidate (race passed)"
    fi
}
qualify 2>&1 | tee "$w/report.txt"
(cd "$w"; find evidence -type f -print0 | sort -z | xargs -0 sha256sum > EVIDENCE_SHA256SUMS)
printf 'PRIVATE_EVIDENCE_DIRECTORY: %s\n' "$w"

#!/usr/bin/env bash
# Reproduce Integration II PR #3 correctness on native Android ARM64.
# Usage: bash fold.sh FULL_SOURCE_REPO [EMPTY_OUTPUT_DIR] [fold|linux]
# Only disposable local output is modified. No device installation, push,
# checkout mutation, race on Android, or performance measurements.
set -Eeuo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "${1:?supply a full SIC-lang checkout containing the pins}" && pwd)"
mode="${3:-fold}"
[[ "$mode" == fold || "$mode" == linux ]] || { echo "mode must be fold or linux" >&2; exit 2; }
w="${2:-$(mktemp -d "$HOME/sic-integration-ii.XXXXXXXX")}"
mkdir -p -- "$w"
w="$(cd "$w" && pwd)"
[[ -z "$(ls -A "$w")" ]] || { echo "output must be empty" >&2; exit 2; }
case "$w/" in "$repo/"*) echo "output must be outside source checkout" >&2; exit 2;; esac
mkdir "$w/evidence" "$w/work"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
bt=f78f1296a194f6fb205e61b4d47adcc7d8680825
candidate=ebbba06b334db4eb73450c41c98d80c839313693
ct=2f9f266fabee4aeafc204e3889376724c6423269
e="$w/evidence"
# Preserve success/failure evidence even when an earlier gate exits nonzero.
finish() {
  local status=$?
  trap - EXIT
  printf 'exit_status=%s\nmode=%s\n' "$status" "$mode" > "$e/status.txt"
  (cd "$e"; find . -type f ! -path './SHA256SUMS' -print0 | LC_ALL=C sort -z | xargs -0 sha256sum > SHA256SUMS)
  echo "Local evidence (review before sharing): $e"
  exit "$status"
}
trap finish EXIT
echo "REPORT: $e/report.txt"
{
  (cd "$d"; sha256sum -c SHA256SUMS)
  command -v go gofmt python3 git sha256sum >/dev/null
  export GOTOOLCHAIN=local GOENV=off GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
  export GOFLAGS='' GOPROXY=off GOSUMDB=off SIC_RACE=0
  unset GOEXPERIMENT SIC_OBSERVATION_LIVE SIC_INTEGRATION_MEASURE
  unset SIC_RUNIC_GENERATED_START SIC_RUNIC_GENERATED_COUNT
  unset SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
  [[ "$(go env GOVERSION)" == go1.26.4 ]]
  host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
  target="$(go env GOOS)/$(go env GOARCH)"
  if [[ "$mode" == fold ]]; then
    [[ "$host" == android/arm64 && "$target" == android/arm64 && "$(uname -m)" == aarch64 ]]
  else
    [[ "$host" == linux/amd64 && "$target" == linux/amd64 ]]
  fi
  printf 'host=%s target=%s CGO=%s mode=%s\n' "$host" "$target" "$(go env CGO_ENABLED)" "$mode"
  go version; python3 --version
  [[ "$(git -C "$repo" rev-parse "$base^{commit}")" == "$base" ]]
  [[ "$(git -C "$repo" rev-parse "$candidate^{commit}")" == "$candidate" ]]
  [[ "$(git -C "$repo" rev-parse "$base^{tree}")" == "$bt" ]]
  [[ "$(git -C "$repo" rev-parse "$candidate^{tree}")" == "$ct" ]]
  [[ "$(git -C "$repo" show -s --format=%P "$candidate")" == "$base" ]]
  printf 'base=%s tree=%s\ncandidate=%s tree=%s\n' "$base" "$bt" "$candidate" "$ct"
  # Local fetches from the supplied full checkout; Git writes only in work/.
  # Exact commit fetch includes the parent tree; no external remote is configured.
  git init -q "$w/work/repo"
  git -C "$w/work/repo" fetch --quiet --no-tags --no-recurse-submodules "$repo" "$candidate"
  git -C "$w/work/repo" checkout --quiet --detach "$base"
  (
    cd "$w/work/repo"
    [[ "$(git rev-parse HEAD^{tree})" == "$bt" && -z "$(git status --porcelain)" ]]
    go build -pgo=off -o "$w/work/base-sic" ./cli
    [[ -z "$(git status --porcelain)" ]]
  )
  git -C "$w/work/repo" checkout --quiet --detach "$candidate"
  (
    cd "$w/work/repo"
    [[ "$(git rev-parse HEAD^{tree})" == "$ct" && -z "$(git status --porcelain)" ]]
    # The H7/H6 scripts choose their own clean GOFLAGS. The pinned tree has
    # no default.pgo, so no implicit PGO profile is selected.
    [[ -z "$(git ls-files -- '*default.pgo')" ]]
    bash tools/qualify-h7.sh 2>&1 | tee "$e/h7-h6.txt"
    grep -Fx "H7_AUTOMATED_PASS revision=$candidate race=0 review=pending" "$e/h7-h6.txt"
    grep -Fx "H68_QUALIFICATION_PASS commit=$candidate race=0" "$e/h7-h6.txt"
    go build -pgo=off -o "$w/work/candidate-sic" ./cli
    (cd "$w/work"; sha256sum base-sic candidate-sic) > "$e/executable-sha256.txt"
    # New bounded deterministic replay: explicit disjoint seed intervals.
    SIC_RUNIC_GENERATED_START=0 SIC_RUNIC_GENERATED_COUNT=256 \
      go test -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$e/generated-0-255.txt" 2>&1 || { tail -100 "$e/generated-0-255.txt"; exit 1; }
    SIC_RUNIC_GENERATED_START=256 SIC_RUNIC_GENERATED_COUNT=4096 \
      go test -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$e/generated-256-4351.txt" 2>&1 || { tail -100 "$e/generated-256-4351.txt"; exit 1; }
    python3 -B "$d/verify_generated.py" "$e"
    python3 -B "$d/process_parity.py" "$w/work/base-sic" "$w/work/candidate-sic" "$e/processes.jsonl"
    python3 -B tools/integration-i/reproduce/live-preview.py "$w/work/candidate-sic" | tee "$e/live-runic.txt"
    grep -Fx 'RUNIC_CLI_LIVE_BUDGET_REFUSAL_PASS' "$e/live-runic.txt"
    grep -q '^RUNIC_CLI_LIVE_CANCEL_PASS 130 ' "$e/live-runic.txt"
    [[ "$(git rev-parse HEAD)" == "$candidate" && "$(git rev-parse HEAD^{tree})" == "$ct" && -z "$(git status --porcelain)" ]]
    (cd "$w/work"; sha256sum -c "$e/executable-sha256.txt")
  )
  if [[ "$mode" == fold ]]; then
    echo "SIC_INTEGRATION_II_ANDROID_ARM64_CORRECTNESS_PASS $base $candidate (race not run)"
  else
    echo "SIC_INTEGRATION_II_LINUX_PROCEDURE_PASS $base $candidate (not physical Fold evidence; race not run)"
  fi
} 2>&1 | tee "$e/report.txt"

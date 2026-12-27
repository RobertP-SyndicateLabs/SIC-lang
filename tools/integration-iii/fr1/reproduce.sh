#!/usr/bin/env bash
# FR.1 isolated Integration II candidate reproduction. No remote writes.
# Usage: reproduce.sh FULL_SOURCE_REPO EXACT_REVIEW_COMMIT NEW_OUTPUT_DIR
set -Eeuo pipefail
test "$#" -eq 3 || { echo 'usage: reproduce.sh SOURCE_REPO REVIEW_PIN NEW_OUTPUT_DIR' >&2; exit 64; }
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
source_repo=$(git -C "$1" rev-parse --show-toplevel)
pin=$2
[[ "$pin" =~ ^[0-9a-f]{40}$ ]]
test "$(git -C "$source_repo" rev-parse HEAD)" = "$pin"
base=30230221b2756b8c6f06f5acd48bf062596802d5
basetree=2f9f266fabee4aeafc204e3889376724c6423269
candidate=1fa68decff73cd8cb98781de52943d3103348fb7
test "$(git -C "$source_repo" rev-parse "$base^{tree}")" = "$basetree"
if [[ "$here/" == "$source_repo/"* ]]; then
    rel=${here#"$source_repo/"}
    git -C "$source_repo" diff --quiet HEAD -- "$rel"
    test -z "$(git -C "$source_repo" status --porcelain -- "$rel")"
fi
(cd "$here"; sha256sum -c SHA256SUMS)
# The caller must choose a fresh destination outside the review checkout.
out=$(python3 - "$3" "$source_repo" "$here" <<'PY'
import pathlib,sys
p,r,h=(pathlib.Path(s).resolve() for s in sys.argv[1:])
if p.exists() or p == r or r in p.parents or p == h or h in p.parents:
    raise SystemExit("output must be new and outside input directories")
print(p)
PY
)
export GOENV=off GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
export GOPROXY=off GOSUMDB=off GOFLAGS=-p=1
unset SIC_RUNIC_GENERATED_START SIC_RUNIC_GENERATED_COUNT GOEXPERIMENT
test "$(go env GOVERSION)" = go1.26.4
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
case "$host:$target" in
    android/arm64:android/arm64) export SIC_RACE=0;;
    linux/amd64:linux/amd64) export SIC_RACE="${SIC_RACE:-1}";;
    *) echo 'Unsupported host/target' >&2; exit 65;;
esac
mkdir "$out"
export GOCACHE=${GOCACHE:-"$out/cache"}
qualify() {
    printf 'FR1_REVIEW_PIN=%s\nFR1_BASE_COMMIT=%s\nFR1_BASE_TREE=%s\nFR1_CANDIDATE_TREE=%s\n' "$pin" "$base" "$basetree" "$candidate"
    go version
    go env GOHOSTOS GOHOSTARCH GOOS GOARCH CGO_ENABLED
    python3 --version
    git init -q "$out/repo"
    # Local fetch only (including the exact Integration II parent).
    git -C "$out/repo" fetch --quiet --no-tags --no-recurse-submodules "$source_repo" "$base"
    git -C "$out/repo" checkout --quiet --detach "$base"
    cd "$out/repo"
    test -z "$(git status --porcelain)"
    test "$(git rev-parse HEAD^{tree})" = "$basetree"
    test -z "$(git ls-files -- '*default.pgo')"
    go build -pgo=off -o "$out/sic-base" ./cli
    git apply --index "$here/FR1-INTEGRATION.patch"
    test "$(git write-tree)" = "$candidate"
    sha256sum -c "$here/CANDIDATE_CHANGED_PATHS.sha256"
    sha256sum -c "$here/PR3_UNCHANGED_PATHS.sha256"
    git -c user.name='FR.1 integration reproduction' -c user.email='research@local.invalid' -c core.hooksPath=/dev/null -c commit.gpgsign=false commit -m 'FR.1 integration reproduction'
    test "$(git rev-parse HEAD^)" = "$base"
    test "$(git rev-parse HEAD^{tree})" = "$candidate"
    python3 - <<'PY'
import json,subprocess
p="docs/language-design/H60_DIAGNOSTIC_REGISTRY.json"
def ids(ref):return {x["code"] for x in json.loads(subprocess.check_output(["git","show",f"{ref}:{p}"]))["identities"]}
assert ids("HEAD^")==ids("HEAD") and len(ids("HEAD"))==53
print("FR1_REGISTRY_IDENTITY_PARITY 53")
PY
    go test -pgo=off -run '^TestFR1' -count=1 -v ./compiler | tee "$out/focused.txt"
    grep -q 'FR1_EXACT_ORACLE cases=1308 inline=1117 expanded=191 max39460=2' "$out/focused.txt"
    go build -pgo=off -o "$out/sic-candidate" ./cli
    python3 "$here/adapt-cli-expectations.py" > "$out/new-cli-expected.jsonl"
    cmp "$here/new-cli-expected.jsonl" "$out/new-cli-expected.jsonl"
    python3 "$here/cli-differential.py" "$out/sic-base" "$out/sic-candidate" docs/language-design/H62_DOMAIN_CONTRACT.json > "$out/cli-differential.jsonl"
    tail -1 "$out/cli-differential.jsonl"
    cmp "$here/new-cli-expected.jsonl" "$out/cli-differential.jsonl"
    "$out/sic-candidate" run "$here/example.sic" > "$out/example-output.txt"
    cmp "$here/example-output.txt" "$out/example-output.txt"
    go test -pgo=off -run '^TestRunicWorkSelection' -count=1 -v ./compiler ./cli | tee "$out/pr3-selection.txt"
    SIC_RUNIC_GENERATED_START=0 SIC_RUNIC_GENERATED_COUNT=256 go test -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$out/generated-0-255.txt"
    SIC_RUNIC_GENERATED_START=256 SIC_RUNIC_GENERATED_COUNT=4096 go test -pgo=off -count=1 -timeout=25m -run '^TestRunicGeneratedDifferential$' -v ./compiler > "$out/generated-256-4351.txt"
    python3 -B "$here/verify_generated.py" "$out"
    python3 -B tools/integration-i/reproduce/live-preview.py "$out/sic-candidate" | tee "$out/live-runic.txt"
    grep -Fx 'RUNIC_CLI_LIVE_BUDGET_REFUSAL_PASS' "$out/live-runic.txt"
    grep -q '^RUNIC_CLI_LIVE_CANCEL_PASS 130 ' "$out/live-runic.txt"
    echo "Qualification race=$SIC_RACE"
    bash tools/qualify-h7.sh | tee "$out/h7-qualification.txt"
    grep -Fx "H68_QUALIFICATION_PASS commit=$(git rev-parse HEAD) race=$SIC_RACE" "$out/h7-qualification.txt"
    grep -Fx "H7_AUTOMATED_PASS revision=$(git rev-parse HEAD) race=$SIC_RACE review=pending" "$out/h7-qualification.txt"
    (cd "$out"; sha256sum sic-base sic-candidate > binary-sha256.txt; sha256sum -c binary-sha256.txt)
    test -z "$(git status --porcelain)"
    test "$(git rev-parse HEAD^{tree})" = "$candidate"
    test "$(git -C "$source_repo" rev-parse HEAD)" = "$pin"
    (cd "$here"; sha256sum -c SHA256SUMS >/dev/null)
    echo "FR1_INTEGRATION_REPRODUCTION_PASS platform=$target race=$SIC_RACE"
}
qualify 2>&1 | tee "$out/report.txt"

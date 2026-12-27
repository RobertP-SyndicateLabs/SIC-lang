#!/usr/bin/env bash
# FR.1 bounded public reproduction. Never changes the source or remote.
# Usage: bash reproduce.sh /path/to/checkout EXACT_OVERLAY_COMMIT /new/output/dir
set -Eeuo pipefail
test "$#" -eq 3 || { echo "usage: reproduce.sh SOURCE_REPO EXACT_OVERLAY_COMMIT NEW_OUTPUT_DIR" >&2; exit 64; }
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
source_repo=$(git -C "$1" rev-parse --show-toplevel)
pin=$2
[[ "$pin" =~ ^[0-9a-f]{40}$ ]]
test "$(git -C "$source_repo" rev-parse HEAD)" = "$pin"
test "$here" = "$source_repo/tools/research/fr1"
# Only a manifest-authenticated, tracked, clean copy of this overlay is used.
git -C "$source_repo" diff --quiet HEAD -- tools/research/fr1
(cd "$here"; sha256sum -c SHA256SUMS)
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
basetree=f78f1296a194f6fb205e61b4d47adcc7d8680825
expectedtree=a66025898d1e195da421942d13ba2e3e8a475441
test "$(git -C "$source_repo" rev-parse "$base^{tree}")" = "$basetree"
# Reject ambiguous or existing destinations, including paths inside source.
out=$(python3 - "$3" "$source_repo" <<'PY'
import pathlib, sys
p=pathlib.Path(sys.argv[1]).resolve()
r=pathlib.Path(sys.argv[2]).resolve()
if p.exists() or p == r or r in p.parents:
    raise SystemExit("output must be a new directory outside the source checkout")
print(p)
PY
)
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
test "$(go env GOVERSION)" = go1.26.4
export GOMAXPROCS=2
# Explicit build parallelism avoids competition in Termux.
export GOFLAGS=-p=1
mkdir -p "$out"
qualify() {
printf 'FR1_OVERLAY_COMMIT=%s\nFR1_BASE_COMMIT=%s\nFR1_BASE_TREE=%s\nFR1_CANDIDATE_TREE=%s\n' "$pin" "$base" "$basetree" "$expectedtree"
go version
go env GOOS GOARCH CGO_ENABLED
python3 --version
git clone --no-hardlinks --no-checkout --local "$source_repo" "$out/repo"
git -C "$out/repo" checkout --detach "$base"
cd "$out/repo"
test -z "$(git status --porcelain)"
go build -pgo=off -o "$out/sic-base" ./cli
git apply --index "$here/FR1.patch"
test "$(git write-tree)" = "$expectedtree"
git -c user.name='FR.1 local reproduction' -c user.email='research@local.invalid' -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -m 'FR.1 isolated candidate reproduction'
test "$(git rev-parse HEAD^)" = "$base"
test "$(git rev-parse HEAD^{tree})" = "$expectedtree"
go test -pgo=off ./compiler -run '^TestFR1' -count=1 -v | tee "$out/focused.txt"
go build -pgo=off -o "$out/sic-candidate" ./cli
python3 "$here/cli-differential.py" "$out/sic-base" "$out/sic-candidate" docs/language-design/H62_DOMAIN_CONTRACT.json > "$out/cli-differential.jsonl"
tail -1 "$out/cli-differential.jsonl"
cmp "$out/cli-differential.jsonl" "$here/evidence/linux-original/cli-differential.jsonl"
"$out/sic-candidate" run "$here/example.sic" > "$out/example-output.txt"
cmp "$out/example-output.txt" "$here/example-output.txt"
# H7 invokes maintained H6 qualification; Android race is not run.
if test "$(go env GOOS)" = android; then
    export SIC_RACE=0
    echo "Android race detection not run"
elif test "$(go env GOOS)" = linux; then
    export SIC_RACE="${SIC_RACE:-1}"
else
    echo "unsupported reproduction platform" >&2; exit 65
fi
bash tools/qualify-h7.sh | tee "$out/h7-qualification.txt"
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$expectedtree"
sha256sum "$out/sic-base" "$out/sic-candidate" > "$out/binary-sha256.txt"
test "$(git -C "$source_repo" rev-parse HEAD)" = "$pin"
git -C "$source_repo" diff --quiet HEAD -- tools/research/fr1
# Previously qualified deliberate source-mutation controls remain private;
# this public procedure does not reproduce weakened safeguards.
echo "FR1_PUBLIC_REPRODUCTION_PASS platform=$(go env GOOS)/$(go env GOARCH) race=$SIC_RACE"
}
qualify 2>&1 | tee "$out/report.txt"

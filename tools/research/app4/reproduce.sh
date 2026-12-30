#!/usr/bin/env bash
# APP.4 reproduction against exact supplied FRESH.7 patch; never writes main.
set -euo pipefail
umask 077
P=$(cd "$(dirname "$0")"; pwd)
R=$(cd "$1"; pwd)
PATCH=$(realpath "$2")
O=$(realpath -m "$3")
test ! -e "$O"
mkdir -p "$O"
BASE=540cd017fc7090c27f6e1944537b5027230982f7
BASE_TREE=706d4c36c212d0002a614fd42e2e71036c7d95f9
TREE=$(cat "$P/candidate-tree.txt")
PATCH_SHA=$(cat "$P/fresh7-patch-sha256.txt")
(cd "$P"; sha256sum -c SHA256SUMS)
printf '%s  %s\n' "$PATCH_SHA" "$PATCH" | sha256sum -c -
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
export GOMAXPROCS="${GOMAXPROCS:-2}"
test "$(go env GOVERSION)" = go1.26.4
go version
go env GOHOSTOS GOHOSTARCH CGO_ENABLED
python3 --version
git -C "$R" cat-file -e "$BASE^{commit}"
git clone --shared --no-checkout "$R" "$O/work"
git -C "$O/work" checkout --detach "$BASE"
test "$(git -C "$O/work" rev-parse HEAD^{tree})" = "$BASE_TREE"
test -z "$(git -C "$O/work" status --porcelain)"
python3 "$P/create-specimens.py" "$O/specimens"
cd "$O/work"
go build -p=2 -buildvcs=false -pgo=off -o "$O/base-sic" ./cli
python3 "$P/qualify-base.py" "$O/base-sic" "$O/specimens" "$O/base.json"
git apply --index "$PATCH"
test "$(git write-tree)" = "$TREE"
git diff --quiet
go build -p=2 -buildvcs=false -pgo=off -o "$O/sic" ./cli
cp "$P/app4_monitor_test.go.in" compiler/app4_monitor_test.go
export SIC_APP4_SPECIMENS="$O/specimens"
go test -p=2 -count=1 -v -run '^TestAPP4Monitor' ./compiler 2>&1 | tee "$O/focused.log"
python3 "$P/extract-fixtures.py" "$O/focused.log" "$O/fixtures.json"
python3 "$P/oracle.py" "$O/fixtures.json"
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1; then
    go test -p=2 -race -count=1 -v -run '^TestAPP4Monitor' ./compiler 2>&1 | tee "$O/race.log"
    python3 "$P/extract-fixtures.py" "$O/race.log" "$O/race-fixtures.json"
    python3 "$P/oracle.py" "$O/race-fixtures.json"
else
    echo APP4_RACE_NOT_RUN
fi
python3 "$P/oracle-selfcheck.py"
python3 "$P/qualify-cli.py" "$O/sic" "$O/specimens" "$O/cli" | tee "$O/cli.log"
python3 "$P/oracle.py" "$O/cli/real-normalized.json"
rm compiler/app4_monitor_test.go
test "$(git write-tree)" = "$TREE"
git diff --quiet
sha256sum "$O/sic"
echo APP4_REPRODUCTION_PASS

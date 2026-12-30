#!/usr/bin/env bash
set -euo pipefail
umask 077
test "$#" -eq 2
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
test ! -e "$2";mkdir "$2";out=$(cd "$2" && pwd)
case "$out/" in "$repo/"*) exit 2;; esac
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1 PYTHONOPTIMIZE=0
export GOCACHE="$out/cache" GOPATH="$out/gopath"
base=540cd017fc7090c27f6e1944537b5027230982f7
research=ac435f097ed3a7ac944feeb68dc56a94844aa925
tree=706d4c36c212d0002a614fd42e2e71036c7d95f9
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
test "$(git -C "$repo" rev-parse "$research^{tree}")" = b9a7cf68abceab5433ea7375be27a2551e00648b
test "$(go env GOVERSION)" = go1.26.4
go version
python3 --version
(cd "$here";sha256sum -c SHA256SUMS)
mkdir "$out/src" "$out/old"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
for f in bundles.jsonl.gz rows.jsonl.gz;do
 git -C "$repo" show "$research:docs/research/interoperability/interop1/evidence/$f" > "$out/old/$f"
done
cp "$here/witness_test.go.in" "$out/src/compiler/interop2_witness_test.go"
python3 "$here/fixtures.py" > "$out/specs.jsonl"
export INTEROP2_SPECS="$out/specs.jsonl" INTEROP2_BUNDLES="$out/bundles.jsonl" INTEROP2_ROWS="$out/rows.jsonl"
(cd "$out/src";go test -p 2 -pgo=off ./compiler -run '^TestInterop2$' -count=1 -v)
gzip -dc "$here/evidence/bundles.jsonl.gz" | cmp - "$INTEROP2_BUNDLES"
gzip -dc "$here/evidence/rows.jsonl.gz" | cmp - "$INTEROP2_ROWS"
python3 "$here/prior.py" "$out/old" "$INTEROP2_BUNDLES" "$INTEROP2_ROWS" | tee "$out/prior.log"
cmp "$out/prior.log" "$here/evidence/prior.log"
python3 "$here/oracle.py" "$INTEROP2_ROWS" | tee "$out/oracle.log"
cmp "$out/oracle.log" "$here/evidence/oracle.log"
python3 "$here/qualify.py" "$INTEROP2_BUNDLES" "$INTEROP2_ROWS" "$out/qualification" | tee "$out/qualification.log"
cmp "$out/qualification.log" "$here/evidence/qualification.log"
for f in bindings.jsonl target-outcome-hashes.txt;do cmp "$out/qualification/$f" "$here/evidence/$f";done
mkdir "$out/published-artifacts";tar xzf "$here/evidence/artifacts.tar.gz" -C "$out/published-artifacts"
diff -r "$out/published-artifacts" "$out/qualification/artifacts"
python3 "$here/supplemental.py" "$INTEROP2_BUNDLES" "$INTEROP2_ROWS" "$out/qualification/artifacts" "$out/supplemental" | tee "$out/supplemental.log"
cmp "$out/supplemental.log" "$here/evidence/supplemental.log"
(cd "$out/src";go build -buildvcs=false -pgo=off -o "$out/sic" ./cli;go vet ./...)
python3 "$here/cli.py" "$out/sic" "$out/cli-specimens" > "$out/cli.jsonl"
cmp "$out/cli.jsonl" "$here/evidence/cli.jsonl"
unset INTEROP2_SPECS INTEROP2_ROWS INTEROP2_BUNDLES
(cd "$out/src";go test -p 2 -pgo=off -count=1 ./...)
if test "$(go env GOHOSTOS)" = linux; then
 export INTEROP2_SPECS="$out/specs.jsonl" INTEROP2_BUNDLES="$out/race-bundles.jsonl" INTEROP2_ROWS="$out/race-rows.jsonl"
 (cd "$out/src";go test -race -p 1 -pgo=off ./compiler -run '^TestInterop2$' -count=1 -v)
 cmp "$out/bundles.jsonl" "$INTEROP2_BUNDLES";cmp "$out/rows.jsonl" "$INTEROP2_ROWS"
 echo INTEROP2_RACE_DETERMINISTIC_PASS
else
 echo NON_LINUX_RACE_NOT_RUN
fi
python3 "$here/preservation.py" "$repo" "$out/src" | tee "$out/preservation.log"
cmp "$out/preservation.log" "$here/evidence/preservation.log"
echo INTEROP2_REPRODUCTION_PASS

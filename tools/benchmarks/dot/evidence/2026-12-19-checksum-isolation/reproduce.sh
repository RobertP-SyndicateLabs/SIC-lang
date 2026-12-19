#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=2343f6f5f06fe4dc057156127eac1d3057c8a00e
tree=d704760b3ce2d5994f6e4e23ea1b1b07bac6918d
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
mkdir "$w/diagnosis"
printf 'RESULTS: %s\n' "$w"
for lane in clean slots; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane-source"
    git -C "$w/$lane-source" checkout -q --detach "$ref"
done
evidence="$w/clean-source/tools/benchmarks/dot/evidence"
python3 -B -O "$evidence/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
python3 -B -O "$evidence/2026-12-19-packed-slot-pairs/prepare.py" "$w/clean-source" "$w/slots-source"
for lane in clean slots; do
    (cd "$w/$lane-source"; gofmt -w compiler/dot*test.go)
done
gofmt -w "$w/slots-source"/compiler/storage{,_compact,_compact_test}.go "$w/slots-source/compiler/dot_slots.go"
cp -a "$w/slots-source" "$w/split-source"
cp -a "$w/slots-source" "$w/count-source"
python3 -B -O "$here/split.py" "$w/split-source"
python3 -B -O "$here/count.py" "$w/count-source"
gofmt -w "$w/split-source/compiler/storage_compact.go" "$w/count-source"/compiler/{storage_compact,dot_count_test}.go
export SIC_CAPACITY_PROFILE_ROOT="$w/clean-source" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
for lane in clean slots split; do
    (
        cd "$w/$lane-source"
        for seed in 0 7 23; do
            name="$lane"
            if [ "$seed" != 0 ]; then name="$lane-$seed"; fi
            if [ "$seed" = 0 ]; then
                go test -c -buildvcs=false -o "$w/$name" ./compiler
            else
                go test -c -buildvcs=false -ldflags="-randlayout=$seed" -o "$w/$name" ./compiler
            fi
        done
    )
done
(
    cd "$w/count-source"
    go test -run '^TestDotChecksumBackingUse$' -v ./compiler
) | tee "$w/diagnosis/count.txt"
(
    cd "$w/split-source"
    go test -race -run 'TestDot(PackedPairs|Slot)|TestCompactSigilStorage' -v ./compiler
) | tee "$w/diagnosis/split-race.txt"
cd "$w"
SIC_SLOT_MODE=base SIC_SLOT_FINGERPRINT="$w/diagnosis/clean.json" ./clean -test.run '^TestDotCleanFingerprint$'
for mode in base fast; do
    SIC_SLOT_MODE="$mode" SIC_SLOT_FINGERPRINT="$w/diagnosis/split-$mode.json" ./split -test.run '^TestDotCleanFingerprint$' -test.v
    cmp "diagnosis/clean.json" "diagnosis/split-$mode.json"
done | tee diagnosis/split-parity.txt
for lane in clean slots; do
    SIC_SLOT_MODE=base SIC_SMALL_SENTINEL=checksum-25000 ./"$lane" -test.run='^$' -test.bench='^BenchmarkDotSmallIntSentinel$' -test.benchtime=3s -test.cpuprofile="diagnosis/$lane.cpu" | tee "diagnosis/$lane-profile-bench.txt"
    go tool pprof -top -nodecount=28 ./"$lane" "diagnosis/$lane.cpu" > "diagnosis/$lane-top.txt"
done
python3 -B -O "$here/run.py" "$w" | tee diagnosis/layout.txt

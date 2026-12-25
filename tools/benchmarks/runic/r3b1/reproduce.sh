#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(mktemp -d)"
out="${1:-$w/results}"
cpu="${2:-auto}"
mkdir -p "$out"
bash "$d/setup.sh" "$w/trace" trace
cd "$w/trace"
go test -pgo=off -count=1 -v -run '^(TestRunicR1|TestR3B1|TestR3B(Qualification|Bounds|Ownership|Unsupported|Extra))' ./compiler | tee "$out/qualification.txt"
bash "$d/setup.sh" "$w/timing" timing
cd "$w/timing"
go vet ./compiler
go test -pgo=off -c -o "$w/r3b1.test" ./compiler
python3 -B "$d/measure.py" "$w/r3b1.test" "$out/execution" "$cpu"
python3 -B "$d/preparation.py" "$w/r3b1.test" "$out/preparation" "$cpu"
bash "$d/inspect.sh" "$w/r3b1.test" "$out/inspection"
cd "$w/trace"
go test -pgo=off -race -count=1 -v -run '^Test(RunicR1(IndependentPreparedInvocations|R2aConcurrentIsolation|R2bConcurrentLoops)|R3B1PrivateConcurrent|R3BOwnership)$' ./compiler | tee "$out/race.txt"
bash "$d/coverage-overlay.sh" "$w/trace"
go test -pgo=off -count=1 -v -run '^TestR3B1Coverage$' ./compiler | tee "$out/coverage.txt"
clean="$(mktemp -d)"
git -C "$repo" archive ef70e8da56827e913befd8228362f090f64dc88d | tar -x -C "$clean"
cd "$clean"
go test -pgo=off -count=1 ./... | tee "$out/clean-reference.txt"
go vet ./...
echo CLEAN_VET_PASS | tee -a "$out/clean-reference.txt"

#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
cpu="${2:-auto}"
test "$(go version | awk '{print $3}')" = go1.26.4
bash "$d/setup.sh" "$w/trace" trace
bash "$d/setup.sh" "$w/timing" timing
(cd "$w/trace"; go test -pgo=off -count=1 -v -run '^(TestRunicR1|TestR3B1|TestR3B(Qualification|Bounds|Ownership|Unsupported|Extra))' ./compiler | tee "$out/qualification.txt")
(cd "$w/trace"; go test -pgo=off -race -count=1 -v -run '^Test(RunicR1(IndependentPreparedInvocations|R2aConcurrentIsolation|R2bConcurrentLoops)|R3B1PrivateConcurrent|R3BOwnership)$' ./compiler | tee "$out/race.txt")
(cd "$w/timing"; go vet ./compiler; go test -pgo=off -c -o "$w/r3b1b.test" ./compiler)
python3 -B "$d/measure.py" "$w/r3b1b.test" "$out/execution" "$cpu"
python3 -B "$d/cross.py" "$w/r3b1b.test" "$out/execution" "$cpu"
bash "$d/inspect.sh" "$w/r3b1b.test" "$out/inspection"
mkdir "$w/clean"
git -C "$repo" archive ef70e8da56827e913befd8228362f090f64dc88d | tar -x -C "$w/clean"
(cd "$w/clean";go test -pgo=off -count=1 ./...;go vet ./...;echo CLEAN_VET_PASS) | tee "$out/clean-reference.txt"
python3 "$d/summarize.py" "$out/execution" > "$out/SUMMARY.md"

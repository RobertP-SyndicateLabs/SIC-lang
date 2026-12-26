#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
run="$1";out="$2";cpu1="${3:-4}";cpu2="${4:-5}"
mkdir -p "$run" "$out"; run="$(cd "$run" && pwd)";out="$(cd "$out" && pwd)"
if [[ "${R3C0A_PHASE:-all}" != timing ]]; then
 bash "$d/setup.sh" "$run/trace" trace
 (cd "$run/trace";go test -pgo=off -count=1 -v -run '^(TestRunicR1|TestR3B1|TestR3C0|TestR3B(Qualification|Bounds|Ownership|Unsupported|Extra))' ./compiler) | tee "$out/qualification.txt"
 (cd "$run/trace";go test -pgo=off -race -count=1 -v -run '^Test(RunicR1(IndependentPreparedInvocations|R2aConcurrentIsolation|R2bConcurrentLoops)|R3B1PrivateConcurrent|R3BOwnership|R3C0)' ./compiler) | tee "$out/race.txt"
 (cd "$run/trace";R3C0A_MODE=shared go test -pgo=off -count=1 -v -run '^TestR3C0(Reject|Concrete|TransitionClaims|NumericalBoundaries|Coverage)$' ./compiler) | tee "$out/shared-qualification.txt"
 (cd "$run/trace";R3C0A_MODE=shared go test -pgo=off -race -count=1 -v -run '^TestR3C0(Reject|Concrete|TransitionClaims|NumericalBoundaries|Coverage)$' ./compiler) | tee "$out/shared-race.txt"
 bash "$d/setup.sh" "$run/timing" timing
 (cd "$run/timing";go vet ./...;go test -pgo=off -count=1 -run '^TestR3C0' ./compiler;go test -pgo=off -c -o "$run/research.test" ./compiler) | tee "$out/timing-build.txt"
 repo="$(git -C "$d" rev-parse --show-toplevel)"
 mkdir -p "$run/clean"
 git -C "$repo" archive ef70e8da56827e913befd8228362f090f64dc88d | tar -x -C "$run/clean"
 (cd "$run/clean";go test -pgo=off -count=1 ./...;go vet ./...) | tee "$out/clean-suite.txt"
fi
if [[ "${R3C0A_PHASE:-all}" != correctness ]]; then
 { uname -sm;go version;grep -m1 'model name' /proc/cpuinfo; printf 'CPU=%s,%s GOMAXPROCS=1 benchtime=15ms; block zero warmup; 8 position-balanced blocks\n' "$cpu1" "$cpu2"; } > "$out/host.txt"
 for session in 1 2; do
  cpu="$cpu1";test "$session" != 2 || cpu="$cpu2"
  GOMAXPROCS=1 R3C0A_SESSION="$session" taskset -c "$cpu" "$run/research.test" -test.run '^TestR3C0aMeasure$' -test.v -test.benchtime=15ms -test.timeout=10m > "$out/session-$session.txt"
 done
 python3 -B "$d/summarize.py" "$out"
fi

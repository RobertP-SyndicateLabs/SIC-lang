#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";repo="$(cd "$1" && pwd)";mkdir -p "$2" "$3";w="$(cd "$2" && pwd)";out="$(cd "$3" && pwd)";mode="${4:-build}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
unset GOFLAGS SIC_R4M0_MEMORY SIC_R4M0_NEGATIVE SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R4C6_SESSION SIC_R4C6_FOCUS SIC_R4C6_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION
export GOFLAGS=-p=1 GOMAXPROCS="${R4M0_BUILD_PROCS:-2}"
test "$(go env GOVERSION)" = go1.26.4
case "$mode" in build|cancel|measure|all) ;;*) exit 1;;esac
if [[ "$mode" == build || "$mode" == all ]];then
 bash "$here/setup.sh" "$repo" "$w"
 bash "$here/source-manifest.sh" "$w/work" > "$out/memory-source-manifest.txt"
 cd "$w/work";go test -pgo=off -c -o "$w/memory-bench" ./compiler
 sha256sum "$w/memory-bench" | awk '{print $1 "  memory-bench"}' > "$out/memory-benchmark.sha256"
 cp "$w/pinned-r4c6/initial-singleproc-live-failure.txt" "$out/historical-singleproc-live-failure.txt"
 echo MEMORY_BUILD_COMPLETE
fi
if [[ "$mode" == cancel || "$mode" == all ]];then
 (cd "$w";sha256sum -c "$out/memory-benchmark.sha256")
 printf 'gomaxprocs,repeat,exit_status\n' > "$out/original-live-status.csv"
 for g in 1 2;do for rep in 1 2;do
  if GOMAXPROCS="$g" "$w/memory-bench" -test.run '^TestR4C(4|6)Live$' -test.count=1 -test.v > "$out/original-live-procs$g-repeat$rep.txt" 2>&1;then rc=0;else rc=$?;fi
  printf '%s,%s,%s\n' "$g" "$rep" "$rc" >> "$out/original-live-status.csv"
 done;done
 mkdir "$w/cancel";cp -a "$w/work/." "$w/cancel/"
 python3 "$w/pinned-r4c6/trace.py" "$w/cancel";python3 "$here/instrument.py" "$w/cancel";cd "$w/cancel"
 gofmt -w compiler/r4c*.go compiler/r4m0*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go compiler/execution_lifetime.go
 bash "$here/source-manifest.sh" "$w/cancel" > "$out/cancel-source-manifest.txt"
 go test -pgo=off -c -o "$w/cancel-bench" ./compiler
 sha256sum "$w/cancel-bench" | awk '{print $1 "  cancel-bench"}' > "$out/cancel-benchmark.sha256"
 for g in 1 2;do GOMAXPROCS="$g" "$w/cancel-bench" -test.run '^TestR4M0Handshake' -test.count=1 -test.v | tee "$out/handshake-procs$g.txt";done
 if SIC_R4M0_NEGATIVE=omit-cancel GOMAXPROCS=1 "$w/cancel-bench" -test.run '^TestR4M0HandshakeSingle$' -test.count=1 -test.v > "$out/negative-ack-without-cancel.txt" 2>&1;then echo 'negative omitted cancellation escaped' >&2;exit 1;fi
 grep -q R4M0_HANDSHAKE_MISMATCH "$out/negative-ack-without-cancel.txt"
 if [[ "$(go env GOOS)" == android ]];then echo 'Android race not qualified; not run' > "$out/handshake-race.txt"
 else GOMAXPROCS=2 go test -pgo=off -race ./compiler -run '^TestR4M0Handshake' -count=1 -v | tee "$out/handshake-race.txt";fi
 echo CANCELLATION_QUALIFICATION_COMPLETE
fi
if [[ "$mode" == measure || "$mode" == all ]];then
 (cd "$w";sha256sum -c "$out/memory-benchmark.sha256")
 for g in 1 2;do grep -q '^--- PASS: TestR4M0Handshake ' "$out/handshake-procs$g.txt";grep -q '^--- PASS: TestR4M0HandshakeTrace ' "$out/handshake-procs$g.txt";done
 grep -q R4M0_HANDSHAKE_MISMATCH "$out/negative-ack-without-cancel.txt"
 args=();if [[ -n "${R4M0_SEED:-}" ]];then args+=(--seed "$R4M0_SEED");fi;if [[ "${R4M0_RESUME:-0}" == 1 ]];then args+=(--resume);fi
 python3 "$here/memory-run.py" "$w/memory-bench" "$out/memory-source-manifest.txt" "$out/memory" --host-label "${R4M0_HOST_LABEL:?set nonpersonal host label}" "${args[@]}"
 python3 "$here/summarize.py" "$out/memory"
 python3 "$here/audit.py" "$repo" "$out/memory" | tee "$out/historical-audit.txt"
 python3 "$here/split-raw.py" "$out/memory";echo ALL_MEMORY_OBSERVATIONS_PRESERVED
fi

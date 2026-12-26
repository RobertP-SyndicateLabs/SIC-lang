#!/usr/bin/env bash
# Native physical qualification for exact reviewed source commits; no existing
# checkout modifications, no installation, no remote writes and no Android race claim.
# Usage: bash fold.sh /path/to/full/repository [empty output directory] [fold|linux]
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mode="${3:-fold}"
w="${2:-$(mktemp -d "$HOME/sic-integration-i.XXXXXXXX")}"
mkdir -p "$w"; w="$(cd "$w" && pwd)"; test -z "$(ls -A "$w")"
base=258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e
a=dfb99ecd3c046931f5083b6b81a838176f290dc0
b=87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd
at=042c67b335d4dc34191307c89abf3ef74e55f604
bt=a961b886dc2d92a2423ec2953eeb43634daeb371
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
[[ "$(go env GOVERSION)" = go1.26.4 ]]
case "$mode" in
 fold) [[ "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64 && "$(go env GOOS)/$(go env GOARCH)" = android/arm64 && "$(uname -m)" = aarch64 ]];;
 linux) [[ "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64 && "$(go env GOOS)/$(go env GOARCH)" = linux/amd64 ]];;
 *) exit 2;;
esac
[[ "$(git -C "$repo" rev-parse "$a^{tree}")" = "$at" && "$(git -C "$repo" rev-parse "$b^{tree}")" = "$bt" ]]
[[ "$(git -C "$repo" rev-parse "$a^")" = "$base" && "$(git -C "$repo" rev-parse "$b^")" = "$a" ]]
echo "REPORT: $w/report.txt"
{
 date -u; uname -a; go version; python3 --version; echo "I-A $a $at; I-B $b $bt; PGO off"
 bash "$d/qualify-a.sh" "$repo" "$w/a" "$mode"
 mkdir -p "$w/b/repo" "$w/b/evidence"
 git -C "$repo" archive "$b" | tar -x -C "$w/b/repo"
 (
  cd "$w/b/repo"
  go test -pgo=off -count=1 ./...
  go vet ./...
  if [[ "$mode" = linux ]]; then go test -pgo=off -race -count=1 ./...; fi
  go build -pgo=off -buildvcs=false -o "$w/b/sic" ./cli
  go test -pgo=off -c -buildvcs=false -o "$w/b/preview.test" ./compiler
  go test -pgo=off -c -buildvcs=false -o "$w/b/canonical.test" ./canonical
  python3 -B -O tools/h71_differential.py "$w/b/sic"
  python3 -B -O tools/h7_signal.py "$w/b/sic"
  [[ "$("$w/b/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85)" = 35 ]]
  if "$w/b/sic" runic conformance/canonical/valid/FirstLight.sic MAIN >"$w/b/refused.stdout" 2>"$w/b/refused.stderr"; then exit 1; fi
  test ! -s "$w/b/refused.stdout"
 )
 python3 -B "$d/live-preview.py" "$w/b/sic"
 # Supplemental pinned negative controls in a disposable test-only copy;
 # no production source is overlaid and timing binaries were built first.
 mkdir "$w/b/extra"
 git -C "$repo" archive "$b" | tar -x -C "$w/b/extra"
 cp "$d/extra.go.txt" "$w/b/extra/compiler/integration_extra_test.go"
 (cd "$w/b/extra"; go test -pgo=off -count=1 -v ./compiler -run '^TestIntegrationIExtra$')
 o="$w/a/oracle/tools/benchmarks/dot/evidence"
 python3 -B -O "$o/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/a/candidate-cli" --candidate "$w/b/sic" --qualify-only
 python3 - "$w" <<'PY'
import json,pathlib,sys,subprocess
w=pathlib.Path(sys.argv[1])
for f in json.loads((w/'a/fixtures.json').read_text()):
 path=w/'a/policies'/f"{f['Limit']}.sic"
 a=subprocess.run([str(w/'a/candidate-cli'),'run',str(path)],capture_output=True)
 b=subprocess.run([str(w/'b/sic'),'run',str(path)],capture_output=True)
 assert (a.returncode,a.stdout,a.stderr)==(b.returncode,b.stdout,b.stderr)
 assert b.stdout==f['Output'].encode()
 print('INTEGRATED_POLICY_PARITY',f['Limit'],f['Status'])
PY
 if [[ "$mode" = fold ]]; then echo "SIC_INTEGRATION_I_ANDROID_ARM64_CORRECTNESS_PASS $a $b (race not run)"; else echo "SIC_INTEGRATION_I_LINUX_CORRECTNESS_PASS $a $b (not native Fold evidence)"; fi
 # Two sequential pinned sessions. If the OS exposes only one CPU, use it twice.
 read -r cpu1 cpu2 < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[min(1,len(a)-1)])')
 echo "CPUs: $cpu1 $cpu2"
 bash "$d/time.sh" "$w/a" "$cpu1" "$cpu2"
 bash "$d/focus.sh" "$w/a" "$cpu1" "$cpu2"
 for s in 1 2; do cpu="$cpu1"; [[ "$s" = 1 ]] || cpu="$cpu2"
  SIC_INTEGRATION_MEASURE=$s GOMAXPROCS=1 taskset -c "$cpu" "$w/b/preview.test" -test.run '^TestRunicPreviewMeasurement$' -test.benchtime=20ms -test.v > "$w/b/evidence/preview-session-$s.txt"
 done
 python3 "$d/summarize-preview.py" "$w/b/evidence" | tee "$w/b/evidence/preview-summary.txt"
 bash "$d/default-control.sh" "$w/a" "$w/b" "$w/default"
 bash "$d/time.sh" "$w/default" "$cpu1" "$cpu2"
 bash "$d/focus.sh" "$w/default" "$cpu1" "$cpu2"
 echo "SIC_INTEGRATION_I_${mode}_MEASUREMENTS_COMPLETE (review noninferiority separately)"
 echo "REPORT: $w/report.txt"
} 2>&1 | tee "$w/report.txt"

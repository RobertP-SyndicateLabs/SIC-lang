#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=ef70e8da56827e913befd8228362f090f64dc88d
tree=b212c327553c8b877734de411fd02b5c46175e29
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-warm-tail.XXXXXXXX")"
echo "RESULTS: $w"
export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$SIC_ROW_PROFILE_FIXTURES"
for lane in base candidate private; do
 root="$w/$lane"
 mkdir "$root"
 git -C "$repo" archive "$rev" | tar -x -C "$root"
 cp "$d/../2026-12-19-policy-row-profile/row_profile_test.go.txt" "$root/compiler/dot_row_profile_test.go"
 sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' \
   "$d/../2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" > "$root/compiler/dot_capacity_profile_test.go"
 cp "$d/../2026-12-20-config-qualification/source-fingerprint.go.txt" "$root/compiler/h8g_source_fingerprint_test.go"
 cp "$d/sentinel.go.txt" "$root/compiler/dot_metadata_sentinel_test.go"
 if [[ "$lane" == candidate ]]; then
  python3 -B -O "$d/prepare.py" "$root"
  gofmt -w "$root/compiler/canonical_bridge.go"
  cp "$d/metadata_test.go.txt" "$root/compiler/dot_metadata_tail_test.go"
  python3 -B -O "$d/reconcile.py" "$root"
 elif [[ "$lane" == private ]]; then
  python3 -B -O "$d/prepare-private.py" "$root"
  gofmt -w "$root/compiler/canonical_control_admission.go"
  cp "$d/private_test.go.txt" "$root/compiler/dot_private_dependency_test.go"
  python3 -B -O "$d/reconcile.py" "$root" compiler/canonical_control_admission.go
 fi
 (
  cd "$root"
  go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
  if [[ "$lane" != base ]]; then
   go test -count=1 ./...
   go vet ./...
   go test -race -count=1 -run '^Test(Metadata|CanonicalPreparedGuard|CanonicalPrivateIteration|Dot(RowProfileParity|MetadataTail|PrivateDependency))' ./compiler
   go build -buildvcs=false -o "$w/$lane-cli" ./cli
   python3 -B -O tools/h71_differential.py "$w/$lane-cli"
   python3 -B -O tools/h7_signal.py "$w/$lane-cli"
  fi
 )
done
cd "$w"
export GOMAXPROCS=1 SIC_ROW_PROFILE_LIMIT=512 SIC_ROW_PROFILE_PHASE=prepared
cpu="${SIC_BENCH_CPU:-4}"
for i in 1 2; do
 taskset -c "$cpu" ./base.test -test.run=^$ -test.bench=^BenchmarkDotRowProfile$ -test.benchtime=3s -test.cpuprofile="cpu-$i.pprof" -test.memprofile="mem-$i.pprof"
 go tool pprof -top -nodecount=30 ./base.test "cpu-$i.pprof" > "cpu-$i.txt"
 go tool pprof -top -cum -nodecount=26 ./base.test "cpu-$i.pprof" > "cum-$i.txt"
 go tool pprof -top -alloc_space -nodecount=20 ./base.test "mem-$i.pprof" > "mem-$i.txt"
done
taskset -c "$cpu" python3 -B -O "$d/time.py" "$w" | tee "$w/confirmed.txt"

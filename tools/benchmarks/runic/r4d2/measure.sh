#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"; workroot="$(cd "$1" && pwd)"
r="$here/results"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=1
export SIC_R4D2_CORPUS="$here/corpus.json"
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION
test -x "$workroot/bench"
grep -q 'QUALIFICATION_COMPLETE' "$r/order.log"
(cd "$here"; sha256sum -c FREEZE_SHA256SUMS)
(cd "$workroot"; sha256sum -c "$r/bench.sha256")
# Separate session files are persisted immediately; no measurement is
# discarded on economic grounds or replaced. No selector in the benchmark.
python3 - "$r/cpus.txt" <<'PY'
import os,sys,pathlib
p=pathlib.Path(sys.argv[1]); cpus=sorted(os.sched_getaffinity(0)); s=f"{cpus[0]} {cpus[min(1,len(cpus)-1)]}\n"
if p.exists(): assert p.read_text()==s
else:p.write_text(s)
PY
read -r cpu1 cpu2 < "$r/cpus.txt"
for s in 1 2;do
 cpu="$cpu1"; [[ "$s" == 1 ]] || cpu="$cpu2"
 f="$r/session-$s.txt"
 gz="$f.gz"
 if [[ -f "$gz" ]] && grep -q "TIMING_SESSION_${s}_COMPLETE" "$r/order.log";then
  echo "Preserving completed session $s; no rerun"
  continue
 fi
 if [[ -e "$f" || -e "$gz" ]];then echo "partial session exists: preserve and stop for review" >&2;exit 1;fi
 (cd "$here"; sha256sum -c FREEZE_SHA256SUMS)
 echo "$(date -u +%FT%TZ) TIMING_SESSION_${s}_START cpu=$cpu" >> "$r/order.log"
 {
  echo "HOST $(go env GOOS)/$(go env GOARCH) $(go env GOVERSION) CPU=$cpu"
  grep -m1 'model name' /proc/cpuinfo || true
  echo "PGO off GOMAXPROCS=1 target=30ms"
  SIC_R4D2_SESSION="$s" taskset -c "$cpu" "$workroot/bench" -test.run '^TestR4D2Timing$' -test.count=1 -test.benchtime=30ms -test.v
 } > "$f"
 grep -q '^PASS$' "$f"
 python3 - "$f" <<'PY'
import gzip,sys,pathlib,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();g=p.with_suffix(p.suffix+".gz")
assert len([l for l in b.splitlines() if l.startswith(b"ROW,")])==840
g.write_bytes(gzip.compress(b,mtime=0))
assert gzip.decompress(g.read_bytes())==b and g.stat().st_size<=95000
p.with_suffix(p.suffix+".sha256").write_text(hashlib.sha256(b).hexdigest()+"  "+p.name+"\n")
p.unlink()
PY
 echo "$(date -u +%FT%TZ) TIMING_SESSION_${s}_COMPLETE" >> "$r/order.log"
done
(cd "$workroot"; sha256sum -c "$r/bench.sha256")
(cd "$here"; sha256sum -c FREEZE_SHA256SUMS)
echo "$(date -u +%FT%TZ) HELDOUT_TIMING_COMPLETE" >> "$r/order.log"

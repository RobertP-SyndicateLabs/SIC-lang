from pathlib import Path
import csv
import os
import random
import re
import statistics
import subprocess
import sys

probe = str(Path(sys.argv[1]).resolve(strict=True))
cases = [(n, phase) for n in (0,17,128,256,511,512) for phase in ("full","prepared")] + [(0,"check"),(512,"check")]
rng = random.Random(102201)
rows = []
for block in range(11):
    order = cases.copy()
    rng.shuffle(order)
    for n, phase in order:
        env = os.environ | {"SIC_ROW_PROFILE_LIMIT":str(n), "SIC_ROW_PROFILE_PHASE":phase}
        p = subprocess.run([probe,"-test.run=^$","-test.bench=^BenchmarkDotRowProfile$","-test.benchtime=75ms"],
                           env=env,text=True,capture_output=True,check=True,timeout=30)
        line = next((line for line in p.stdout.splitlines() if line.startswith("BenchmarkDotRowProfile")), "")
        m = re.fullmatch(r"BenchmarkDotRowProfile(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", line.strip())
        if not m:
            raise RuntimeError((n, phase, p.stdout, p.stderr))
        number,ns,byte,alloc = m.groups()
        rows.append((block,n,phase,int(number),float(ns),int(byte),int(alloc)))
with Path("row-raw.csv").open("w",newline="") as f:
    writer = csv.writer(f,lineterminator="\n")
    writer.writerow(("block","rows_allowed","phase","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(rows)
for n, phase in cases:
    samples = [v for v in rows if v[1:3] == (n,phase)]
    ms, b, a = [statistics.median(v[i] for v in samples) for i in (4,5,6)]
    print(f"{n:3} {phase:8} {ms/1e6:.3f} ms  {b:.0f} B/op  {a:.0f} allocs/op")
for hi,lo in ((128,17),(256,128),(511,256),(512,0)):
    def paired(block, n):
        return next(x[4] for x in rows if x[:3] == (block,n,"prepared"))
    slope = [(paired(b,hi)-paired(b,lo))/(hi-lo)/1000 for b in range(11)]
    print(f"prepared {lo}->{hi}: {statistics.median(slope):.2f} us per additional row (paired)")

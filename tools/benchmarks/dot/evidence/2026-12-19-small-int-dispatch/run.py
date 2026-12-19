import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

probe = str(Path(sys.argv[1]).resolve(strict=True))
cases = {
    "row-0": ("BenchmarkDotRowProfile", "0"),
    "row-17": ("BenchmarkDotRowProfile", "17"),
    "row-512": ("BenchmarkDotRowProfile", "512"),
    "checksum-25000": ("BenchmarkDotSmallIntSentinel", "checksum-25000"),
    "exact-12000": ("BenchmarkDotSmallIntSentinel", "exact-12000"),
    "governed-12000": ("BenchmarkDotSmallIntSentinel", "governed-12000"),
}
confirm = len(sys.argv) == 3 and sys.argv[2] == "--confirm"
if len(sys.argv)>3 or len(sys.argv)==3 and not confirm:
    raise SystemExit("expected optional --confirm")
blocks = 21 if confirm else 11
if confirm:
    cases = {k: cases[k] for k in ("row-512", "checksum-25000")}
rng = random.Random(515104 if confirm else 192482)
rows = []
for b in range(blocks):
    jobs = [(n,m) for n in cases for m in ("base","fast")]
    rng.shuffle(jobs)
    for n,m in jobs:
        bench, k = cases[n]
        env = os.environ | {"SIC_SMALL_MODE":m, "SIC_ROW_PROFILE_LIMIT":k,
                            "SIC_ROW_PROFILE_PHASE":"full","SIC_SMALL_SENTINEL":k}
        result = subprocess.run([probe,"-test.run=^$","-test.bench=^"+bench+"$","-test.benchtime=75ms"],
                                env=env,capture_output=True,text=True,check=True,timeout=30)
        line = next((l for l in result.stdout.splitlines() if l.startswith(bench)),"")
        match = re.fullmatch(bench+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if not match:
            raise RuntimeError((n,m,result.stdout,result.stderr))
        it,ns,byte,alloc=match.groups()
        rows.append((n,m,b,int(it),float(ns),int(byte),int(alloc)))

with Path("confirm-raw.csv" if confirm else "small-int-raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("case","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(rows)

for n in cases:
    def get(m, i, b=None):
        return median(r[i] for r in rows if r[0:2]==(n,m) and (b is None or r[2]==b))
    d=[100*(get("fast",4,b)/get("base",4,b)-1) for b in range(blocks)]
    r=random.Random(67231)
    ci=sorted(median(r.choices(d,k=blocks)) for _ in range(20000))
    print(f"{n}: {get('base',4)/1e6:.3f} -> {get('fast',4)/1e6:.3f} ms; "
          f"{median(d):+.2f}% paired [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], "
          f"{sum(v<0 for v in d)}/{blocks} wins; "
          f"{get('base',5):.0f} -> {get('fast',5):.0f} B/op; "
          f"{get('base',6):.0f} -> {get('fast',6):.0f} allocs/op")

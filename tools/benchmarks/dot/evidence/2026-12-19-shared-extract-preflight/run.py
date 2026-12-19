import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys


w = Path(sys.argv[1]).resolve(strict=True)
lanes = {"clean":("clean.test","base"),"overlay-off":("overlay.test","base"),"syntax":("overlay.test","syntax"),"shared":("overlay.test","fast")}
cases = {
    "row-0": ("BenchmarkDotRowProfile","0"),
    "row-17": ("BenchmarkDotRowProfile","17"),
    "row-512": ("BenchmarkDotRowProfile","512"),
    "checksum-25000": ("BenchmarkDotSmallIntSentinel","checksum-25000"),
    "governed-12000": ("BenchmarkDotSmallIntSentinel","governed-12000")
}
if len(sys.argv) > 3 or (len(sys.argv) == 3 and sys.argv[2] != "--confirm"):
    raise SystemExit("expected optional --confirm")
confirm = len(sys.argv) == 3
if confirm:
    cases = {k:v for k,v in cases.items() if k in ("row-512","checksum-25000")}
blocks = 19 if confirm else 13
rng = random.Random(169351 if confirm else 860493)
rows = []
for b in range(blocks):
    order = [(n,m) for n in cases for m in lanes]
    rng.shuffle(order)
    for n,m in order:
        bench,k = cases[n]
        binary,switch = lanes[m]
        env = os.environ | {"SIC_ROW_ADMISSION_MODE":switch, "SIC_ROW_PROFILE_LIMIT":k,
                            "SIC_ROW_PROFILE_PHASE":"full", "SIC_SMALL_SENTINEL":k}
        p = subprocess.run([str(w/binary),"-test.run=^$","-test.bench=^"+bench+"$","-test.benchtime=80ms" if confirm else "-test.benchtime=65ms"],
                           env=env,check=True,text=True,capture_output=True,timeout=30)
        line = next((v for v in p.stdout.splitlines() if v.startswith(bench)), "")
        match = re.fullmatch(bench+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if not match:
            raise RuntimeError((n,m,p.stdout,p.stderr))
        it,ns,byte,alloc = match.groups()
        rows.append((n,m,b,int(it),float(ns),int(byte),int(alloc)))
with (w/("confirm-raw.csv" if confirm else "timing-raw.csv")).open("w",newline="") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(("case","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    cw.writerows(rows)
data={r[:3]:r[4:] for r in rows}
for n in cases:
    def get(m,k):
        return median(data[n,m,b][k] for b in range(blocks))
    print(n+": "+"; ".join(f"{m} {get(m,0)/1e6:.3f} ms / {get(m,1):.0f} B / {get(m,2):.0f} allocs" for m in lanes))
    for a,b in (("shared","syntax"),("shared","overlay-off"),("shared","clean"),("syntax","overlay-off")):
        d=[100*(data[n,a,j][0]/data[n,b,j][0]-1) for j in range(blocks)]
        r=random.Random(113839)
        ci=sorted(median(r.choices(d,k=blocks)) for _ in range(20000))
        print(f"  {a} vs {b}: {median(d):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(t<0 for t in d)}/{blocks} wins")

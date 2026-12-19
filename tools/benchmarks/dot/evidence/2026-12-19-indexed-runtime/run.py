import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

clean = str(Path(sys.argv[1]).resolve(strict=True))
overlay = str(Path(sys.argv[2]).resolve(strict=True))
modes = {"clean":(clean,"base"),"overlay-off":(overlay,"base"),"indexed":(overlay,"fast")}
cases = {
    "row-0": ("BenchmarkDotRowProfile","0"),
    "row-17": ("BenchmarkDotRowProfile","17"),
    "row-512": ("BenchmarkDotRowProfile","512"),
    "work-1": ("BenchmarkDotSlotWork","1"),
    "work-512": ("BenchmarkDotSlotWork","512"),
    "work-25000": ("BenchmarkDotSlotWork","25000"),
    "checksum-25000": ("BenchmarkDotSmallIntSentinel","checksum-25000"),
    "governed-12000": ("BenchmarkDotSmallIntSentinel","governed-12000"),
}
mode = sys.argv[3] if len(sys.argv) == 4 else None
if len(sys.argv) > 4 or mode not in (None, "--confirm", "--checksum-confirm"):
    raise SystemExit("expected optional --confirm or --checksum-confirm")
blocks = 19 if mode else 11
if mode == "--confirm":
    cases = {k: cases[k] for k in ("row-512","work-25000","checksum-25000")}
elif mode == "--checksum-confirm":
    cases = {"checksum-25000": cases["checksum-25000"]}
rng = random.Random({None: 12766, "--confirm": 170224, "--checksum-confirm": 330021}[mode])
rows = []
for b in range(blocks):
    order = [(n,m) for n in cases for m in modes]
    rng.shuffle(order)
    for n,m in order:
        bench, k = cases[n]
        binary, switch = modes[m]
        env = os.environ | {"SIC_SLOT_MODE":switch, "SIC_SLOT_WORK":k, "SIC_ROW_PROFILE_LIMIT":k,
                            "SIC_ROW_PROFILE_PHASE":"full", "SIC_SMALL_SENTINEL":k}
        p=subprocess.run([binary,"-test.run=^$","-test.bench=^"+bench+"$","-test.benchtime=75ms"],
                         env=env,check=True,text=True,capture_output=True,timeout=30)
        line=next((v for v in p.stdout.splitlines() if v.startswith(bench)),"")
        match=re.fullmatch(bench+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if not match:
            raise RuntimeError((n,m,p.stdout,p.stderr))
        it,ns,byte,alloc=match.groups()
        rows.append((n,m,b,int(it),float(ns),int(byte),int(alloc)))

with Path({None: "clean-raw.csv", "--confirm": "clean-confirm.csv", "--checksum-confirm": "checksum-confirm.csv"}[mode]).open("w",newline="") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(("case","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    w.writerows(rows)
for n in cases:
    def get(m,i,b=None):
        return median(r[i] for r in rows if r[:2]==(n,m) and (b is None or r[2]==b))
    print(n+": "+"; ".join(f"{m} {get(m,4)/1e6:.3f} ms / {get(m,5):.0f} B / {get(m,6):.0f} allocs" for m in modes))
    for a,b in (("indexed","clean"),("overlay-off","clean"),("indexed","overlay-off")):
        d=[100*(get(a,4,i)/get(b,4,i)-1) for i in range(blocks)]
        r=random.Random(63189)
        ci=sorted(median(r.choices(d,k=blocks)) for _ in range(20000))
        print(f"  {a} vs {b}: {median(d):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(t<0 for t in d)}/{blocks} wins")

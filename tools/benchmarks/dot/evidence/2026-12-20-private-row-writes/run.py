import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w = Path(sys.argv[1]).resolve(strict=True)
layouts = tuple(sys.argv[2:]) or ("default","7")
lanes = {"baseline":("baseline","off"),"off":("overlay","off"),"store":("overlay","store"),
         "reuse":("overlay","reuse"),"both":("overlay","both")}
cases = {"policy-full":("BenchmarkDotRowProfile","full"),
         "policy-prepared":("BenchmarkDotRowProfile","prepared"),
         "checksum-25000":("BenchmarkDotSmallIntSentinel","full"),
         "governed-12000":("BenchmarkDotSmallIntSentinel","full")}
confirm = os.environ.get("SIC_DOT_WRITES_CONFIRM") == "1"
if confirm:
    selected=os.environ.get("SIC_DOT_WRITES_WINNER","reuse")
    lanes={k:v for k,v in lanes.items() if k in ("baseline","off",selected)}
    cases = {k: v for k, v in cases.items() if k.startswith("policy-")}
blocks = 17 if confirm else 11
rng = random.Random(892406 if confirm else 482735)
raw=[]
for block in range(blocks):
    order=[(s,n,l) for s in layouts for n in cases for l in lanes]
    rng.shuffle(order)
    for seed, name, lane in order:
        benchmark,phase=cases[name]
        binary,switch=lanes[lane]
        env=os.environ | {"SIC_DOT_GUARD_PLAN":"plan", "SIC_DOT_PRIVATE_READS":"1", "SIC_DOT_WRITE_MODE":switch, "SIC_ROW_PROFILE_LIMIT":"512",
                          "SIC_ROW_PROFILE_PHASE":phase, "SIC_SMALL_SENTINEL":name}
        cmd=[str(w/f"{binary}-{seed}.test"),"-test.run=^$","-test.bench=^"+benchmark+"$", ("-test.benchtime=70ms" if confirm else "-test.benchtime=45ms")]
        p=subprocess.run(cmd,env=env,check=True,text=True,capture_output=True,timeout=30)
        line=next((x for x in p.stdout.splitlines() if x.startswith(benchmark)),"")
        m=re.fullmatch(benchmark+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if not m: raise RuntimeError((cmd,p.stdout,p.stderr))
        n,ns,byte,alloc=m.groups()
        raw.append((seed,name,lane,block,int(n),float(ns),int(byte),int(alloc)))
with (w/("confirm-raw.csv" if confirm else "raw.csv")).open("w",newline="") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(("layout","workload","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    cw.writerows(raw)
data={r[:4]:r[5:] for r in raw}
for workload in cases:
    for seed in layouts:
        def q(lane,i,k):return data[seed,workload,lane,i][k]
        print(f"{workload} {seed}: "+"; ".join(
            f"{l} {median(q(l,i,0) for i in range(blocks))/1e6:.3f} ms / {median(q(l,i,2) for i in range(blocks))} allocs" for l in lanes))
        for a,b in tuple((l,c) for l in lanes if l not in ("baseline","off") for c in ("baseline","off")):
            if a not in lanes or b not in lanes: continue
            ds=[100*(q(a,i,0)/q(b,i,0)-1) for i in range(blocks)]
            rr=random.Random(391059)
            ci=sorted(median(rr.choices(ds,k=blocks)) for _ in range(20000))
            print(f"  {a} vs {b}: {median(ds):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(t<0 for t in ds)}/{blocks} wins")

import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w = Path(sys.argv[1]).resolve(strict=True)
blocks = 19
cases = ("hit","mixed","spill")
modes = ("normal-map","name-scan","direct-slot","site-map")
rng = random.Random(560239)
rows = []
for block in range(blocks):
    order = [(c,l) for c in cases for l in modes]
    rng.shuffle(order)
    for c,l in order:
        p = subprocess.run([str(w/"probe.test"),"-test.run=^$",
                            f"-test.bench=^BenchmarkDotReadCost$/^{c}$/^{l}$",
                            "-test.benchtime=60ms"],env=os.environ,check=True,text=True,capture_output=True,timeout=20)
        pat=rf"BenchmarkDotReadCost/{c}/{l}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op"
        result=next((re.fullmatch(pat,line.strip()) for line in p.stdout.splitlines() if line.startswith("Benchmark")),None)
        if not result:
            raise RuntimeError((c,l,p.stdout,p.stderr))
        it, ns, memory, allocs = result.groups()
        rows.append((c,l,block,int(it),float(ns),int(memory),int(allocs)))
with (w/"raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("case","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(rows)
times={r[:3]:r[4] for r in rows}
for c in cases:
    print(c)
    for mode in modes:
        print(f"  {mode}: {median(times[c,mode,i] for i in range(blocks)):.2f} ns")
    for a,b in (("direct-slot","name-scan"),("site-map","direct-slot"),("site-map","name-scan"),("direct-slot","normal-map"),("site-map","normal-map")):
        ds=[100*(times[c,a,i]/times[c,b,i]-1) for i in range(blocks)]
        r=random.Random(649762)
        ci=sorted(median(r.choices(ds,k=blocks)) for _ in range(20000))
        ns=median(times[c,a,i]-times[c,b,i] for i in range(blocks))
        print(f"  {a} vs {b}: {ns:+.2f} ns; paired {median(ds):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(x<0 for x in ds)}/{blocks} wins")

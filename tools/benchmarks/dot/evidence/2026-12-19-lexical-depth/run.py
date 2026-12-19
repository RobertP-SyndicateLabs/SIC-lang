import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w = Path(sys.argv[1]).resolve(strict=True)
blocks = 15
cases = ("local","parent","grandparent")
modes = ("walk","depth")
rng = random.Random(826166)
rows = []
for block in range(blocks):
    order = [(c,l) for c in cases for l in modes]
    rng.shuffle(order)
    for c,l in order:
        p = subprocess.run([str(w/"probe.test"),"-test.run=^$",
                            f"-test.bench=^BenchmarkDotLexicalDepth$/^{c}$/^{l}$",
                            "-test.benchtime=75ms"],env=os.environ,check=True,text=True,capture_output=True,timeout=20)
        pat=rf"BenchmarkDotLexicalDepth/{c}/{l}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op"
        result=next((re.fullmatch(pat,line.strip()) for line in p.stdout.splitlines() if line.startswith("Benchmark")),None)
        if not result:
            raise RuntimeError((c,l,p.stdout,p.stderr))
        it, ns, memory, allocs = result.groups()
        rows.append((c,l,block,int(it),float(ns),int(memory),int(allocs)))
with (w/"raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("scope","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(rows)
times={r[:3]:r[4] for r in rows}
for c in cases:
    a=[times[c,"walk",i] for i in range(blocks)]
    b=[times[c,"depth",i] for i in range(blocks)]
    ds=[100*(y/x-1) for x,y in zip(a,b)]
    r=random.Random(649762)
    ci=sorted(median(r.choices(ds,k=blocks)) for _ in range(20000))
    print(f"{c}: {median(a):.2f} -> {median(b):.2f} ns; paired {median(ds):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(x<0 for x in ds)}/{blocks} wins")

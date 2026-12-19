import csv
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys

w=Path(sys.argv[1]).resolve(strict=True)
cases=("short","medium","large")
modes=("normal","sync","async")
cpus=(1,2)
blocks=13
rng=random.Random(881903)
raw=[]
for block in range(blocks):
    order=[(p,c,l) for p in cpus for c in cases for l in modes]
    rng.shuffle(order)
    for p,c,l in order:
        cmd=[str(w/"probe.test"),"-test.run=^$",f"-test.bench=^BenchmarkDotDynamicSetup$/^{c}$/^{l}$","-test.benchtime=65ms"]
        out=subprocess.run(cmd,env=os.environ|{"GOMAXPROCS":str(p)},check=True,text=True,capture_output=True,timeout=20)
        name=f"BenchmarkDotDynamicSetup/{c}/{l}"
        lines=[line.split() for line in out.stdout.splitlines() if line.startswith(name)]
        if len(lines)!=1 or len(lines[0])%2:
            raise RuntimeError((cmd,out.stdout,out.stderr))
        fields=lines[0]
        metrics={fields[i+1]:float(fields[i]) for i in range(2,len(fields),2)}
        raw.append((p,c,l,block,int(fields[1]),metrics["ns/op"],metrics["B/op"],metrics["allocs/op"],metrics["switch_pct"],metrics.get("first_row","")))
with (w/"raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("gomaxprocs","rows","lane","block","iterations","ns/op","bytes/op","allocs/op","switch_pct","first_row"))
    writer.writerows(raw)
data={r[:4]:r[5:] for r in raw}
for p in cpus:
    for c in cases:
        def value(l,j,k): return data[p,c,l,j][k]
        print(f"threads={p} {c}")
        for l in modes:
            fields=[median(value(l,j,k) for j in range(blocks)) for k in range(4)]
            first=[value(l,j,4) for j in range(blocks) if value(l,j,4)!=""]
            print(f"  {l}: {fields[0]/1000:.2f} us / {fields[1]:.0f} B / {fields[2]:.0f} allocs; switch {fields[3]:.1f}%; first {median(first) if first else '-'}")
        for a,b in (("sync","normal"),("async","normal"),("async","sync")):
            d=[100*(value(a,j,0)/value(b,j,0)-1) for j in range(blocks)]
            r=random.Random(947003)
            ci=sorted(median(r.choices(d,k=blocks)) for _ in range(20000))
            print(f"  {a} vs {b}: {median(d):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(x<0 for x in d)}/{blocks} wins")

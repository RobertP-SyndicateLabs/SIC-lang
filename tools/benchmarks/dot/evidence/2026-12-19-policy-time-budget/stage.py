import csv
import json
import os
from pathlib import Path
import random
import statistics
import subprocess
import sys
import time
w=Path(sys.argv[1]).resolve(strict=True)
case=json.loads((w/"fixtures.json").read_text())[-1]
source=w/"stage-policy.sic"
source.write_text(case["Source"])
env=os.environ | {"SIC_DOT_GUARD_PLAN":"plan","SIC_POLICY_CLI_CLOCKS":"1"}
rows=[]
rng=random.Random(410018)
for i in range(31):
    lanes=["clean","timed"]
    rng.shuffle(lanes)
    for lane in lanes:
        before=time.perf_counter_ns()
        p=subprocess.run([str(w/(lane+"-cli")),"run",str(source)],env=env,capture_output=True,text=True,timeout=15)
        total=time.perf_counter_ns()-before
        if p.returncode!=0 or p.stdout!=case["Output"]:raise RuntimeError((lane,p.stdout,p.stderr))
        values=[]
        if lane=="timed":
            tag,*v=p.stderr.split()
            if tag!="DOT_CLOCKS" or len(v)!=5:raise RuntimeError(p.stderr)
            inside,read,grammar,check,invoke=map(int,v)
            cli_extra=inside-read-grammar-check-invoke
            if cli_extra<0 or total<inside:raise RuntimeError((total,v))
            values=[inside,read,grammar,check,invoke,cli_extra,total-inside]
        elif p.stderr:raise RuntimeError(p.stderr)
        rows.append([i,lane,total]+values)
labels=["block","lane","wall","inside","read","grammar","check","execute","other_cli_inside","outside_main"]
with (w/"cold.csv").open("w",newline="") as f:
    out=csv.writer(f,lineterminator="\n")
    out.writerow(labels)
    for r in rows:out.writerow(r+[""]*(len(labels)-len(r)))
for lane in ("clean","timed"):
    print(lane+", "+", ".join(f"{labels[i]}={statistics.median(r[i] for r in rows if r[1]==lane)/1e6:.4f}ms"
           for i in range(2,3 if lane=="clean" else len(labels))))
d={tuple(r[:2]):r[2] for r in rows}
deltas=[100*(d[i,"timed"]/d[i,"clean"]-1) for i in range(31)]
boot=sorted(statistics.median(rng.choices(deltas,k=31)) for _ in range(10000))
print(f"timed vs clean wall {statistics.median(deltas):+.2f}% [{boot[250]:+.2f}%,{boot[9750]:+.2f}%]")

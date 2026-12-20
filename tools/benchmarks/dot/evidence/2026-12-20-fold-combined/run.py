import argparse
import csv
import json
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

cli=argparse.ArgumentParser()
cli.add_argument("workspace",type=Path)
cli.add_argument("--rounds",type=int,default=13)
cli.add_argument("--qualify-only",action="store_true")
args=cli.parse_args()
w=args.workspace.resolve(strict=True)
if not 1<=args.rounds<=50:raise ValueError("rounds must be 1..50")
# Prepared guard, private row reads, and syntax-only routes. Never
# enables either of the later write experiments.
lanes={"gate-h":("gate-h","off","0","0"),
       "maintained":("maintained","off","0","0"),
       "overlay-off":("overlay","off","0","0"),
       "guard+reads":("overlay","plan","1","0"),
       "full-stack":("overlay","plan","1","1")}
def environment(lane):
    _,guard,reads,route=lanes[lane]
    return os.environ|dict(SIC_DOT_GUARD_PLAN=guard,SIC_DOT_PRIVATE_READS=reads,
           SIC_DOT_EXPR_MASK=route,SIC_DOT_WRITE_MODE="off",GOMAXPROCS="1")

fixtures=json.loads((w/"fixtures.json").read_text())
policies=w/"policies";policies.mkdir(exist_ok=True)
for f in fixtures:
    path=policies/(str(f["Limit"])+".sic")
    path.write_text(f["Source"])
    expected=f["Output"].encode()
    ref=None
    for lane,cfg in lanes.items():
        p=subprocess.run([str(w/(cfg[0]+".sic-cli")),"run",str(path)],env=environment(lane),
            capture_output=True,timeout=30)
        if p.stdout!=expected:raise RuntimeError((lane,f["Limit"],p.stdout,expected))
        if f["Status"]=="ok":
            if p.returncode!=0 or p.stderr:raise RuntimeError((lane,f["Limit"],p))
        elif p.returncode!=1 or b"C1-R008" not in p.stderr or f["Status"].encode() not in p.stderr:
            raise RuntimeError((lane,f["Limit"],p))
        got=(p.returncode,p.stdout,p.stderr)
        if ref is None:ref=got
        if got!=ref:raise RuntimeError((lane,f["Limit"],ref,got))
print(f"CLI exact exit/status/stdout/stderr parity: {len(fixtures)} fixtures x {len(lanes)} lanes",flush=True)

if args.qualify_only:sys.exit(0)
cases={"policy-512-full":("BenchmarkDotRowProfile","full"),
       "policy-512-reused":("BenchmarkDotRowProfile","prepared"),
       "policy-17-refusal":("BenchmarkDotRowProfile","prepared"),
       "checksum-25000":("BenchmarkDotSmallIntSentinel","full"),
       "governed-12000":("BenchmarkDotSmallIntSentinel","full")}
rng=random.Random(705940)
raw=[]
for b in range(args.rounds):
    order=[(case,lane) for case in cases for lane in lanes]
    rng.shuffle(order)
    for case,lane in order:
        bench,phase=cases[case]
        env=environment(lane)|dict(SIC_ROW_PROFILE_PHASE=phase,SIC_ROW_PROFILE_LIMIT="17" if case=="policy-17-refusal" else "512",
             SIC_SMALL_SENTINEL=case)
        binary=w/(lanes[lane][0]+".test")
        p=subprocess.run([str(binary),"-test.run=^$","-test.bench=^"+bench+"$","-test.benchtime=50ms"],
             env=env,capture_output=True,check=True,text=True,timeout=90)
        line=next((q for q in p.stdout.splitlines() if q.startswith(bench)),"")
        m=re.fullmatch(bench+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if not m:raise RuntimeError((case,lane,p.stdout,p.stderr))
        n,ns,byte,alloc=m.groups()
        raw.append((b,case,lane,int(n),float(ns),int(byte),int(alloc)))
with (w/"stack-raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("block","workload","lane","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(raw)
data={r[:3]: r[4:] for r in raw}
for case in cases:
    def q(l,b,k):return data[b,case,l][k]
    print(case+": "+"; ".join(f"{l} {median(q(l,b,0) for b in range(args.rounds))/1e6:.3f} ms"
                             for l in lanes))
    for compare in ("gate-h","maintained","overlay-off","guard+reads"):
        ds=[100*(q("full-stack",b,0)/q(compare,b,0)-1) for b in range(args.rounds)]
        rr=random.Random(611947)
        interval=sorted(median(rr.choices(ds,k=args.rounds)) for _ in range(10000))
        print(f"  full-stack vs {compare}: {median(ds):+.2f}% [{interval[250]:+.2f}%, {interval[9750]:+.2f}%], {sum(x<0 for x in ds)}/{args.rounds} wins")

import csv
from pathlib import Path
import random
from statistics import median
import sys

w=Path(sys.argv[1])
cases=("prepared","full","check","checksum-25000","governed-12000","exact-12000","fresh-policy","fresh-launch")
lanes=("base","pgo")
comparisons=(("pgo","base"),)
rows={}
cpus=[]
for session in range(1,4):
    with (w/f"session-{session}.csv").open() as f:
        cpu=set()
        for r in csv.DictReader(f):
            key=int(r["session"]),r["workload"],int(r["block"]),r["lane"]
            if (key[0]!=session or key[1] not in cases or key[3] not in lanes or
                not 0<=key[2]<21 or key in rows or float(r["ns/op"])<=0):
                raise RuntimeError(("invalid observation",key,r))
            rows[key]=float(r["ns/op"])
            cpu.add(int(r["cpu"]))
        if len(cpu)!=1:
            raise RuntimeError(("CPU mismatch",session,cpu))
        cpus+=list(cpu)
if len(set(cpus)) not in (1,3):
    raise RuntimeError(("schedule mismatch",cpus))
groups={}
for session in range(1,4):
    for case in cases:
        selected={k[2] for k in rows if k[:2]==(session,case)}
        if len(selected)!=(21 if case=="prepared" else 11):
            raise RuntimeError(("missing pairs",session,case,selected))
        groups[session,case]={l:[rows[session,case,b,l] for b in sorted(selected)] for l in lanes}
if any(c < 0 for c in cpus) and cpus != [-1, -1, -1]:
    raise RuntimeError(("invalid managed affinity marker", cpus))
affinity = "Android-managed affinity" if cpus == [-1, -1, -1] else f"CPUs {cpus}"
print(f"validated {len(rows)} raw rows across three sessions; {affinity}")
aggregate={}
for case in cases:
    print(f"\n{case} (negative means shorter time):")
    print("median of session lane medians, ms: "+
          "; ".join(f"{l} {median(median(groups[s,case][l]) for s in range(1,4))/1e6:.4f}" for l in lanes))
    for first,second in comparisons:
        ds=[[100*(a/b-1) for a,b in zip(groups[s,case][first],groups[s,case][second])] for s in range(1,4)]
        points=[median(x) for x in ds]
        rng=random.Random(21801)
        draws=[]
        for _ in range(12000):
            sessions=rng.choices(ds,k=len(ds))
            draws.append(median(median(rng.choices(x,k=len(x))) for x in sessions))
        draws.sort()
        lo,hi=draws[300],draws[11700]
        favorable=sum(x<0 for x in points)
        aggregate[case,first,second]=(median(points),lo,hi,favorable)
        print(f"{first} vs {second}: {median(points):+.2f}% [{lo:+.2f}%, {hi:+.2f}%]; "
              f"{favorable}/3 sessions favorable; per session "
              +" ".join(f"{x:+.2f}%" for x in points))

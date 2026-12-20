from collections import defaultdict
import csv
from pathlib import Path
import random
from statistics import median
import sys

w=Path(sys.argv[1])
cases=("prepared","full","checksum-25000")
lanes=("baseline","off","on","always")
comparisons=(("on","off"),("always","baseline"),("on","baseline"),("off","baseline"))
rows={}
cpus=[]
for session in range(1,7):
    with (w/f"session-{session}.csv").open() as f:
        cpu=set()
        for r in csv.DictReader(f):
            key=int(r["session"]),r["workload"],int(r["block"]),r["lane"]
            if (key[0]!=session or key[1] not in cases or key[3] not in lanes or
                not 0<=key[2]<31 or key in rows or float(r["ns/op"])<=0):
                raise RuntimeError(("invalid observation",key,r))
            rows[key]=float(r["ns/op"])
            cpu.add(int(r["cpu"]))
        if len(cpu)!=1:
            raise RuntimeError(("CPU mismatch",session,cpu))
        cpus+=list(cpu)
if len(set(cpus))!=3 or not (cpus[0]==cpus[5] and cpus[1]==cpus[3] and cpus[2]==cpus[4]):
    raise RuntimeError(("schedule mismatch",cpus))
groups={}
for session in range(1,7):
    for case in cases:
        selected={k[2] for k in rows if k[:2]==(session,case)}
        if len(selected)!=(31 if case=="prepared" else 7):
            raise RuntimeError(("missing pairs",session,case,selected))
        groups[session,case]={l:[rows[session,case,b,l] for b in sorted(selected)] for l in lanes}
print(f"validated {len(rows)} raw rows across six sessions; CPUs {cpus}")
aggregate={}
for case in cases:
    print(f"\n{case} (negative means shorter time):")
    print("median of session lane medians, ms: "+
          "; ".join(f"{l} {median(median(groups[s,case][l]) for s in range(1,7))/1e6:.4f}" for l in lanes))
    for first,second in comparisons:
        ds=[[100*(a/b-1) for a,b in zip(groups[s,case][first],groups[s,case][second])] for s in range(1,7)]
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
              f"{favorable}/6 sessions favorable; per session "
              +" ".join(f"{x:+.2f}%" for x in points))
primary=[aggregate["prepared",a,b] for a,b in comparisons[:2]]
controls=[aggregate[case,"always","baseline"] for case in cases[1:]]
proceeds=all(hi<0 and favorable>=5 for _,_,hi,favorable in primary)
clear_regression=any(lo>2 for _,lo,_,_ in controls)
print("\nPREDECLARED_REVIEW_BAR:", "MET" if proceeds and not clear_regression else "NOT_MET")

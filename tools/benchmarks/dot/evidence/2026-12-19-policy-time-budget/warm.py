import csv
from pathlib import Path
from statistics import median
import sys
w=Path(sys.argv[1])
labels=("clock","block","total","json-input","setup","allowance","extract-and-bind","range-guard",
        "request-arithmetic","release-decision","increment","output","other")
rows=[]
for line in (w/"timed-test.txt").read_text().splitlines():
    if not line.startswith("TRACE,"):continue
    _,clock,*nums=line.split(",")
    rows.append([clock,*map(int,nums)])
if len(rows)!=62:raise RuntimeError("incomplete warm analysis")
with (w/"warm.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(labels)
    writer.writerows(rows)
for clock in ("false","true"):
    run=[r for r in rows if r[0]==clock]
    print(f"clock={clock}: "+", ".join(f"{labels[i]}={median(r[i] for r in run)/1e6:.4f}ms" for i in range(2,len(labels))))

d={(r[0],r[1]):r[2] for r in rows}
print(f"clock on/off, median paired total change: {median(100*(d['true',i]/d['false',i]-1) for i in range(31)):+.2f}%")

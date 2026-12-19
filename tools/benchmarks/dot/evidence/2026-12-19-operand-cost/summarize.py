from pathlib import Path
import csv
import re
import sys

w=Path(sys.argv[1]).resolve(strict=True)
symbols=[
    "(*canonicalExecutor).evaluateOutcome","(*canonicalExecutor).expressionValue",
    "(*canonicalExecutor).expressionValueCore","(*canonicalExecutor).binary",
    "(*canonicalExecutor).admitCanonicalConsequences","(*canonicalExecutor).evaluateCanonicalControl",
    "canonicalFractionDependency","canonicalProtectedDependency","readSigilBinding",
    "(*canonicalExecutor).checkLifetime","(*canonicalExecutor).charge",
    "(*canonicalExecutor).retainExpressionConsequence","combineObservationMetadata",
    "interpretStructuredJSON","storeSigilBinding",
]
rows=[]
for key in ("row0","row512","checksum"):
    for run in (1,2):
        data={}
        for l in (w/f"{key}-{run}.top").read_text().splitlines():
            m=re.fullmatch(r"\s*\S+\s+([\d.]+)%\s+[\d.]+%\s+\S+\s+([\d.]+)%\s+(\S+).*",l)
            if m:
                fn=m[3].removeprefix("github.com/RobertP-SyndicateLabs/SIC-lang/compiler.")
                if fn in symbols:data[fn]=(float(m[1]),float(m[2]))
        if "(*canonicalExecutor).evaluateOutcome" not in data:
            raise RuntimeError(f"could not read profile: {key}-{run}")
        bench=next(l for l in (w/f"{key}-{run}.bench").read_text().splitlines() if l.startswith("Benchmark"))
        print(f"{key} run {run}: {bench}")
        for name in symbols:
            flat,cum=data.get(name,(0,0))
            rows.append((key,run,name,flat,cum))
            print(f"  {name}: self {flat:.2f}%, inclusive {cum:.2f}%")
with (w/"results/profile-selected.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("case","run","function","flat_percent","cumulative_percent"))
    writer.writerows(rows)

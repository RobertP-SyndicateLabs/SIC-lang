#!/usr/bin/env python3
from pathlib import Path
import csv,hashlib,sys
repo=Path(sys.argv[1]);out=Path(sys.argv[2]);base=repo/'tools/benchmarks/runic'
linux=base/'r4c4/results';fold=base/'r4c4a/owner-evidence/output/results';new=base/'r4c6/results'
rows=lambda r:[l for l in (r/'memory.txt').read_bytes().splitlines(keepends=True) if l.startswith(b'MEMORY,')]
sha=lambda b:hashlib.sha256(b).hexdigest()
for label,p in [('R4c4 Linux',linux),('R4c4a Fold owner-reported',fold),('R4c6 separate Linux',new)]:
 r=rows(p);print(label,len(r),'raw MEMORY rows sha256',sha(b''.join(r)),'summary sha256',sha((p/'memory-summary.csv').read_bytes()))
l,f=rows(linux),rows(fold)
print("R4c4/R4c4a exact raw equality:",len(l),len(f),l==f)
print("R4c4/R4c4a exact summary equality:",(linux/'memory-summary.csv').read_bytes()==(fold/'memory-summary.csv').read_bytes())
print("Numerical equality alone neither proves independent variation nor proves nonindependent execution.")
def table(p,key):
 with p.open() as f:return {tuple(r[k] for k in key):r for r in csv.DictReader(f)}
old=table(linux/'memory-summary.csv',['shape','lane']);cells=table(out/'cell-summary.csv',['shape','lane','plans']);fits=table(out/'fit-summary.csv',['shape','lane','metric'])
for (shape,lane),r in sorted(old.items()):
 q=cells[shape,lane,'128'];retained=float(q['retained_heap_delta_bytes_median'])/128;noGC=float(q['noGC_hold_delta_bytes_median'])/128;slope=float(fits[shape,lane,'retained_heap_delta_bytes']['theil_sen_slope'])
 print(shape,lane,'old reported retained',r['heap_bytes'],'new 128 retained',round(retained,3),'new slope',round(slope,3),'old noGC hold',r['noGC_heap_bytes'],'new 128 hold',round(noGC,3))
print("No new physical Fold measurements are established by this desktop audit.")

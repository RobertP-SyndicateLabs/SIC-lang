#!/usr/bin/env python3
from pathlib import Path
import csv,sys
root=Path(sys.argv[1])
def parse(file):
 d={}
 for line in file.read_text().splitlines():
  if line.startswith('MOVE,'):
   _,shape,n,*row=line.split(',')
   key=shape,int(n);assert key not in d
   d[key]=tuple(map(int,row))
 return d
before=parse(root/'movement-before.txt');after=parse(root/'trace.txt')
assert len(before)==len(after)==21 and before.keys()==after.keys()
with (root/'movement-summary.csv').open('w',newline='') as f:
 w=csv.writer(f)
 w.writerow(['shape','n','pc_visits','charges','polls','reference_reads','candidate_reads','reference_writes','candidate_writes','proven_pairs','access_reduction','binding_reads','binding_writes_including_invalidations','reference_lifetime_sum_pc','candidate_lifetime_sum_pc','reference_peak_live','candidate_peak_live'])
 for key,a in sorted(before.items()):
  b=after[key]
  # array indices match dynamic schema; no PC/charge/poll/read binding drift.
  assert all(a[i]==b[i] for i in (0,3,4,6,7,12,13)),(key,a,b)
  assert a[1]-b[1]==a[2]-b[2]==a[7],(key,a,b)
  w.writerow([*key,a[0],a[12],a[13],a[1],b[1],a[2],b[2],a[7],0 if a[1]+a[2]==0 else 1-(b[1]+b[2])/(a[1]+a[2]),a[3],a[4],a[8],b[8],a[10],b[10]])
print('ACTUAL-PC MOVEMENT',len(before),'cases, exact read/write reductions and governance preserved')

#!/usr/bin/env python3
"""Explain observed retained-plan differences with Go's actual size classes.

This models only code arrays and conditional-plan additions. It does not claim
that all process memory is predicted or ARM64 independently reproduced.
"""
from pathlib import Path
import csv,sys,re
repo=Path(sys.argv[1]);result=Path(sys.argv[2]);goroot=Path(sys.argv[3])
sizeclasses=(goroot/'src/internal/runtime/gc/sizeclasses.go').read_text()
sizes=[int(n) for _,n in re.findall(r'^//\s+(\d+)\s+(\d+)\s+\d+\s+\d+\s+\d+\s+[\d.]+%\s+\d+\s*$',sizeclasses,re.M)]
assert sizes==sorted(set(sizes)) and 208 in sizes and 32 in sizes
def rounded(n):
 return next(s for s in sizes if s>=n) if n else 0
def table(path):
 with path.open() as f:return {(r['shape'],r['lane']):r for r in csv.DictReader(f)}
def value(t,shape,lane,key):return float(t[(shape,lane)][key])
linux=repo/'tools/benchmarks/runic/r4c4/results'
fold=repo/'tools/benchmarks/runic/r4c4a/owner-evidence/output/results'
raw=lambda p:[l for l in (p/'memory.txt').read_text().splitlines() if l.startswith('MEMORY,')]
print('ARCHIVED_MEMORY_LINES',len(raw(linux)),len(raw(fold)),'identical',raw(linux)==raw(fold))
# These are reported observations from the original archive, not a newly
# controlled physical-memory experiment. Equal numerical rows are not counted
# as independent evidence of cross-architecture retained-memory replication.
layout=next(l for l in (result/'memory.txt').read_text().splitlines() if l.startswith('LAYOUT,')).split(',')
d={layout[i]:int(layout[i+1]) for i in range(1,len(layout),2)}
assert d['genericRecord']==16 and d['slotRecord']==8
print('LAYOUT',d,'rounded private',rounded(d['private']),'variant',rounded(d['variant']))
for label,t in [('archived_fold',table(fold/'memory-summary.csv')),('new_linux',table(result/'memory-summary.csv'))]:
 print(label,'shape generic_requested generic_class D_slots_requested D_slots_class fixed_model D_minus_A_model D_minus_A_observed E_minus_D_model E_minus_D_observed E_minus_C_model E_minus_C_observed')
 for shape in sorted({k[0] for k in t}):
  code=lambda lane:int(value(t,shape,lane,'code_capacity_bytes'))
  heap=lambda lane:value(t,shape,lane,'heap_bytes')
  bound=int(value(t,shape,'D','domain_bytes'))
  fixed=rounded(d['private'])+rounded(d['variant'])+rounded(bound)
  # A nonscanned record payload is exact capacity*record bytes; Go allocates
  # the next class. The two independent D slot arrays have the same capacity
  # (identical len, clone mechanism, record type); each rounded separately.
  dclass=2*rounded(code('D')//2)
  ob=heap('D')-heap('A')
  row=[label,shape,code('A'),rounded(code('A')),code('D'),dclass,fixed,fixed+dclass-rounded(code('A')),round(ob,3)]
  if (shape,'E') in t:
   assert code('E')==code('C') and code('D')==2*code('E')
   row.extend([-rounded(d['private'])-rounded(code('C')),round(heap('E')-heap('D'),3),rounded(d['variant'])+rounded(bound),round(heap('E')-heap('C'),3)])
  print(*row)

#!/usr/bin/env python3
import collections as C, statistics as S, pathlib as P, sys
d=P.Path(sys.argv[1] if len(sys.argv)>1 else 'results')
rows={}; mem={}
for f in sorted(d.glob('session-*.txt')):
 for l in f.read_text().splitlines():
  a=l.split(',')
  if a[0]=='ROW':
   _,s,p,w,n,slots,b,pos,lane,calls,ns,by,al=a
   key=(int(s),p,w,int(n),int(slots),int(b))
   group=rows.setdefault(key,{})
   assert lane not in group
   group[lane]=(float(ns),int(by),int(al))
  elif a[0]=='MEM':
   _,s,w,b,pos,lane,by,live=a
   group=mem.setdefault((int(s),w,int(b)),{})
   assert lane not in group
   group[lane]=(int(by)/128,int(live)/128)
base={'compare':'reflect','structural':'original','fresh':'exact'}
print('raw',sum(map(len,rows.values())),'retained',sum(len(g) for k,g in rows.items() if k[-1]),'memory',sum(map(len,mem.values())))
for p in base:
 cells=C.defaultdict(list)
 for (s,phase,w,n,sl,b),g in rows.items():
  if phase!=p or not b:continue
  for lane,v in g.items():
   if lane!=base[p]: cells[w,n,sl,lane].append((s,g[base[p]][0]/v[0],v,g[base[p]]))
 for lane in sorted({k[-1] for k in cells}):
  z={k:v for k,v in cells.items() if k[-1]==lane}
  print(p,lane,'median cell ratios',round(S.median(S.median(x[1] for x in v) for v in z.values()),4),'wins',sum(x[1]>1 for v in z.values() for x in v),'/',sum(map(len,z.values())),'both',sum(all(S.median(x[1] for x in v if x[0]==s)>1 for s in (1,2)) for v in z.values()),'/',len(z))
  for (w,n,sl,_),v in sorted(z.items()):
   print(' ',w,n,sl,'ratio',round(S.median(x[1] for x in v),4),'sessions',*[round(S.median(x[1] for x in v if x[0]==s),4) for s in (1,2)],'ns/B/alloc',*[round(S.median(x[3][i] for x in v),2) for i in range(3)],'->',*[round(S.median(x[2][i] for x in v),2) for i in range(3)])
for w in sorted({k[1] for k in mem}):
 for lane in sorted({l for k,g in mem.items() if k[1]==w for l in g}):
  vals=[g[lane] for k,g in mem.items() if k[1]==w and k[-1]]
  print('MEM',w,lane,*[round(S.median(v[i] for v in vals),2) for i in range(2)])
# Canonical/candidate fresh ratio computed within each paired block.
for w in ('counter','nested'):
 for n in (25,100,200,300,512,10000):
  groups=[g for (s,p,a,b,sl,k),g in rows.items() if p=='fresh' and a==w and b==n and k]
  if groups: print('CROSS',w,n,*[(l,round(S.median(g['canonical'][0]/g[l][0] for g in groups),4)) for l in ('exact','typed','adaptive','preferred')])

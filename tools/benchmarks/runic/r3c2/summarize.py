#!/usr/bin/env python3
"""Recalculate paired medians and allocation statistics; warmup block zero excluded."""
from pathlib import Path
import csv,statistics as st,sys
root=Path(sys.argv[1]); med=lambda x:st.median(x)
def write(name,cols,rows):
 with (root/name).open('w',newline='') as f:
  w=csv.writer(f,lineterminator='\n'); w.writerow(cols);w.writerows(rows)
def parse(path,kind):
 return [x.split(',')[1:] for x in path.read_text().splitlines() if x.startswith(kind+',')]
def analyze(stage):
 is_batch=stage=='batch'; prefix='BATCH' if is_batch else 'ROW'
 raw=[]
 for session in (1,2):
  for row in parse(root/f'{stage}-session-{session}.txt',prefix):
   if is_batch:
    sess,shape,n,block,pos,lane,reps,ns,b,alloc=row
    phase='batch'
   else:
    sess,phase,shape,n,block,pos,lane,reps,ns,b,alloc=row
   assert int(sess)==session
   raw.append((int(sess),phase,shape,int(n),int(block),int(pos),lane,int(reps),float(ns),int(b),int(alloc)))
 write(f'{stage}-raw.csv','session phase shape n block pos lane reps ns bytes allocs'.split(),raw)
 cells={}
 seen=set()
 for s,p,sh,n,block,pos,lane,reps,ns,b,a in raw:
  key=(s,p,sh,n,block,lane)
  assert key not in seen and ns>0 and reps>0
  seen.add(key)
  cells.setdefault((p,sh,n),{}).setdefault((s,block),{})[lane]=(ns,b,a)
 rows=[]
 lanes={'generic','unconditional','conditional','noise'}
 summary=[]
 for cell,groups in sorted(cells.items()):
  assert len(groups)==(14 if stage=='focus' else 10),(cell,len(groups))
  for group in groups.values():assert set(group)==lanes
  g=[x for (s,k),x in groups.items() if k!=0]
  cond=[v['generic'][0]/v['conditional'][0] for v in g]
  un=[v['generic'][0]/v['unconditional'][0] for v in g]
  noise=[v['generic'][0]/v['noise'][0] for v in g]
  cnoise=[v['noise'][0]/v['conditional'][0] for v in g]
  cun=[v['unconditional'][0]/v['conditional'][0] for v in g]
  vals=[]
  for lane in ('generic','unconditional','conditional','noise'):
   vals.extend(med([v[lane][i] for v in g]) for i in range(3))
  sessions=[]
  for s in (1,2):
   data=[v for (sess,k),v in groups.items() if sess==s and k!=0]
   sessions.append(med([v['generic'][0]/v['conditional'][0] for v in data]))
  rows.append([*cell,len(g),*vals,med(cond),sum(v>1 for v in cond),med(cnoise),sum(v>1 for v in cnoise),med(un),med(cun),med(noise),*sessions])
 fields='phase shape n pairs'.split()
 fields += [f'{lane}_{field}' for lane in ('generic','unconditional','conditional','noise') for field in ('ns','bytes','allocs')]
 fields += 'generic_conditional wins_vs_generic noise_conditional wins_vs_noise generic_unconditional unconditional_conditional generic_noise session1_conditional session2_conditional'.split()
 write(f'{stage}-paired.csv',fields,rows)
 print(stage,len(raw),sum(g[4]!=0 for g in raw),len(cells))
 if not is_batch:
  guard=[]
  for session in (1,2):
   for s,block,pos,lane,reps,ns,b,a in parse(root/f'{stage}-session-{session}.txt','GUARD'):
    guard.append((int(s),int(block),int(pos),lane,int(reps),float(ns),int(b),int(a)))
  write(f'{stage}-guard.csv','session block pos lane reps ns bytes allocs'.split(),guard)
  m=[]
  for lane in ('inside','noise','outside','wide'):
   v=[g for g in guard if g[1]!=0 and g[3]==lane]
   assert len(v)==(12 if stage=='focus' else 8)
   m.append([lane,len(v),med([g[5] for g in v]),med([g[6] for g in v]),med([g[7] for g in v])])
  write(f'{stage}-guard-summary.csv','lane observations ns bytes allocs'.split(),m)
  print(stage+' guard',len(guard),sum(g[1]!=0 for g in guard))
for stage in ('timing','focus','batch'): analyze(stage)
rows=parse(root/'retained.txt','MEMORY')
write('retained.csv','shape lane trial plans retained_heap_bytes record_capacity_bytes domain_capacity_bytes'.split(),rows)
summ=[]
for sh in ('counter','nested','dense'):
 for lane in ('generic','unconditional','conditional'):
  x=[r for r in rows if r[:2]==[sh,lane]]
  assert len(x)==3
  summ.append([sh,lane,*[med([float(r[i]) for r in x]) for i in (4,5,6)]])
write('retained-summary.csv','shape lane retained_heap_bytes record_capacity_bytes domain_capacity_bytes'.split(),summ)

rows=[]
for sess in (1,2):
 for se,sh,block,pos,lane,reps,ns,b,a in parse(root/f'component-session-{sess}.txt','COMPONENT'):
  rows.append([int(se),sh,int(block),int(pos),lane,int(reps),float(ns),int(b),int(a)])
write('component-raw.csv','session shape block position lane reps ns bytes allocs'.split(),rows)
summary=[]
for sh in ('counter','nested','dense'):
 for lane in ('unconditional-supply','conditional-supply','conditional-supply-noise','conditional-install'):
  a=[r for r in rows if r[1]==sh and r[2]!=0 and r[4]==lane]
  assert len(a)==8
  summary.append([sh,lane,*[med([r[i] for r in a]) for i in (6,7,8)]])
write('component-summary.csv','shape lane ns bytes allocs'.split(),summary)
print('component',len(rows),sum(r[2]!=0 for r in rows))

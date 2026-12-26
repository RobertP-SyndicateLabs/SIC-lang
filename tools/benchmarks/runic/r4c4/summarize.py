#!/usr/bin/env python3
import csv,sys,pathlib,statistics as s,collections as c
root=pathlib.Path(sys.argv[1]);lanes=["A","B","C","D","A-noise","C-noise"]
def write(name,header,rows):
 with (root/name).open("w",newline="") as f:
  w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(rows)
def med(x):return s.median(x)
def analyze(stage):
 rows=[];guards=[];groups=c.defaultdict(dict)
 for session in (1,2):
  path=root/f"{stage}-session-{session}.txt"
  txt=path.read_text() if path.exists() else "".join(x.read_text() for x in sorted(root.glob(path.name+".part-*")))
  assert txt
  for line in txt.splitlines():
   a=line.split(',')
   if a[0]=='GUARD':guards.append([int(a[1]),int(a[2]),int(a[3]),a[4],int(a[5]),float(a[6]),int(a[7]),int(a[8])]);continue
   if a[0]=='BATCH':
    a=[a[0],a[1],"batch",*a[2:]]
   if a[0] not in ('ROW','BATCH'):continue
   _,ss,phase,shape,n,block,pos,lane,reps,ns,by,al=a
   r=[int(ss),phase,shape,int(n),int(block),int(pos),lane,int(reps),float(ns),int(by),int(al)]
   rows.append(r);g=groups[phase,shape,int(n),int(ss),int(block)]
   assert lane not in g;g[lane]=r
 for (phase,shape,n,ss,b),g in groups.items():
  assert set(g)==set(lanes) and sorted(r[5] for r in g.values())==list(range(6))
  for k,r in g.items():
   expect=(r[5]+b+ss)%6
   if ss==2:expect=5-expect
   assert lanes[expect]==k and r[7]>0 and r[8]>0
 cells=c.defaultdict(list)
 for (phase,shape,n,ss,b),g in groups.items():
  if b:cells[phase,shape,n].append((ss,g))
 header=['phase','shape','n','pairs']
 for x in lanes:header += [x+'_ns',x+'_bytes',x+'_allocs']
 contrasts=[('A','B'),('A','C'),('A','D'),('B','D'),('C','D'),('A-noise','D'),('C-noise','D'),('A','A-noise'),('C','C-noise')]
 for a,b in contrasts:header += [a+'_over_'+b,a+'_over_'+b+'_wins',a+'_over_'+b+'_s1',a+'_over_'+b+'_s2']
 header+=['interaction_D_over_independent','interaction_s1','interaction_s2']
 out=[]
 for key,ps in sorted(cells.items()):
  assert len(ps)==12
  r=[*key,len(ps)]
  for lane in lanes:r +=[med([g[lane][i] for _,g in ps]) for i in (8,9,10)]
  for a,b in contrasts:
   rs=[g[a][8]/g[b][8] for _,g in ps]
   r += [med(rs),sum(x>1 for x in rs),*[med([g[a][8]/g[b][8] for s,g in ps if s==ss]) for ss in (1,2)]]
  # >1 indicates D faster than multiplicative expected B*C/A.
  x=lambda g:g['B'][8]*g['C'][8]/(g['A'][8]*g['D'][8])
  r +=[med([x(g) for _,g in ps]),*[med([x(g) for s,g in ps if s==ss]) for ss in (1,2)]]
  out.append(r)
 write(stage+'-summary.csv',header,out)
 print(stage,'raw',len(rows),'retained',sum(len(x)*6 for x in cells.values()),'cells',len(cells))
 if guards:
  write(stage+'-guard.csv','session block position lane repetitions ns bytes allocs'.split(),guards)
  gs=[]
  for lane in ('inside','inside-noise','outside','wide'):
   a=[r for r in guards if r[1] and r[3]==lane];assert len(a)==8
   gs.append([lane,len(a),*[med([r[i] for r in a]) for i in (5,6,7)]])
  write(stage+'-guard-summary.csv',['lane','pairs','ns','bytes','allocs'],gs)
  print(stage,'guard',len(guards),'retained',sum(r[1]!=0 for r in guards))
for stage in ('timing','focus','batch'):analyze(stage)
m=[]
for line in (root/'memory.txt').read_text().splitlines():
 if not line.startswith('MEMORY,'):continue
 _,sh,lane,tr,n,heap,nogc,cb,bb=line.split(',')
 m.append([sh,lane,int(tr),int(n),float(heap),float(nogc),int(cb),int(bb)])
assert len(m)==48
write('memory.csv','shape lane trial plans heap_bytes noGC_heap_bytes code_capacity_bytes domain_bytes'.split(),m)
out=[]
for sh in sorted(set(r[0] for r in m)):
 for lane in lanes[:4]:
  v=[r for r in m if r[:2]==[sh,lane]];assert len(v)==3
  out.append([sh,lane,*[med([r[i] for r in v]) for i in range(4,8)]])
write('memory-summary.csv','shape lane heap_bytes noGC_heap_bytes code_capacity_bytes domain_bytes'.split(),out)
print('memory',len(m))

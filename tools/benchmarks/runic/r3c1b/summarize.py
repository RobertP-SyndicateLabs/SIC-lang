#!/usr/bin/env python3
import csv, math, pathlib, statistics as st, sys
root=pathlib.Path(sys.argv[1])
lanes=('generic','specialized','selective','noise')
def med(v):return st.median(v)
for focus in (False,True):
 prefix='focus' if focus else 'timing'
 rows={}; coverage={}
 for p in sorted(root.glob(prefix+'-session-*.txt')):
  for line in p.read_text().splitlines():
   if line.startswith('COVERAGE,'):
    _,sess,shape,total,old,new,sel,visits=line.split(',')
    key=(shape,int(sess)); assert key not in coverage
    coverage[key]=(int(total),int(old),int(new),sel,int(visits))
   if not line.startswith('ROW,'):continue
   _,sess,phase,shape,n,b,pos,lane,it,ns,by,alloc=line.split(',')
   key=(phase,shape,int(n),int(sess),int(b))
   group=rows.setdefault(key,{})
   assert lane not in group
   group[lane]=(float(ns),int(by),int(alloc),int(pos),int(it))
 assert len(coverage)==18
 for k,v in coverage.items():assert coverage[k[0],3-k[1]]==v
 assert len(rows)==(16*2*9 if focus else 59*2*5),len(rows)
 data={}
 for (phase,shape,n,sess,b),group in rows.items():
  assert set(group)==set(lanes)
  assert sorted(x[3] for x in group.values())==list(range(4))
  assert all(x[0]>0 and x[4]>0 for x in group.values())
  for i,lane in enumerate(lanes):
   expected=(i if sess==1 else 3-i)
   expected=(expected-b-sess)%4
   assert group[lane][3]==expected
  if b!=0:data.setdefault((phase,shape,n),[]).append((sess,group))
 headers=['phase','shape','n','arithmetic_static','unconditional_proofs','selective_proofs','selected','supplier_visits','pairs']
 for lane in lanes:headers+=[lane+'_ns',lane+'_bytes',lane+'_allocs']
 for x,y in [('generic','specialized'),('generic','selective'),('specialized','selective'),('noise','selective'),('generic','noise')]:
  tag=x+'_over_'+y
  headers += [tag,tag+'_wins',tag+'_session1',tag+'_session2']
 with (root/(prefix+'-summary.csv')).open('w',newline='') as f:
  w=csv.writer(f);w.writerow(headers)
  for key,pairs in sorted(data.items()):
   phase,shape,n=key
   assert len(pairs)==(16 if focus else 8)
   result=[*key,*coverage[shape,1],len(pairs)]
   for lane in lanes:
    result += [med([group[lane][i] for _,group in pairs]) for i in range(3)]
   for x,y in [('generic','specialized'),('generic','selective'),('specialized','selective'),('noise','selective'),('generic','noise')]:
    ratios=[group[x][0]/group[y][0] for _,group in pairs]
    result += [med(ratios),sum(r>1 for r in ratios),*[med([r for r,(s,_) in zip(ratios,pairs) if s==session]) for session in (1,2)]]
   w.writerow(result)
 with (root/(prefix+'-amortization.csv')).open('w',newline='') as f:
  w=csv.writer(f);w.writerow(['shape','n','prep_n','extra_prep_ns','prepared_saved_ns','illustrative_invocations','limitation'])
  for key,pairs in sorted(data.items()):
   phase,shape,n=key
   if phase!='prepared':continue
   prep=[z for z in data if z[0]=='prepare' and z[1]==shape]
   if not prep:continue
   p=min(prep,key=lambda z:abs(z[2]-n))
   extra=med([g['selective'][0]-g['generic'][0] for _,g in data[p]])
   savings=med([g['generic'][0]-g['selective'][0] for _,g in pairs])
   count=math.ceil(extra/savings) if extra>0 and savings>0 else (0 if extra<=0 else 'none')
   w.writerow([shape,n,p[2],extra,savings,count,'not a measured repeated-invocation crossover; noise and workload dependent'])
 print(prefix,'RAW',4*len(rows),'RETAINED',sum(4*len(v) for v in data.values()),'CELLS',len(data))
selectors=[]; retained=[]
for p in sorted(root.glob('aux-session-*.txt')):
 for line in p.read_text().splitlines():
  if line.startswith('SELECTOR,'):
   _,sess,shape,b,total,sel,it,ns,by,al=line.split(',')
   selectors.append((int(sess),shape,int(b),int(total),sel,int(it),float(ns),int(by),int(al)))
  elif line.startswith('RETAINED,'):
   _,sess,shape,lane,batch,before,after,ob,oa,per=line.split(',')
   retained.append((int(sess),shape,lane,int(batch),int(before),int(after),int(ob),int(oa),float(per)))
assert len(selectors)==90 and len(retained)==32
with (root/'selector-summary.csv').open('w',newline='') as f:
 w=csv.writer(f);w.writerow(['shape','decision','arithmetic','ns','bytes','allocations','samples'])
 for shape in sorted({r[1] for r in selectors}):
  rows=[r for r in selectors if r[1]==shape and r[2]!=0]
  assert len(rows)==8 and len({(r[3],r[4]) for r in rows})==1
  w.writerow([shape,rows[0][4],rows[0][3],*[med([r[i] for r in rows]) for i in (6,7,8)],len(rows)])
with (root/'retained-summary.csv').open('w',newline='') as f:
 w=csv.writer(f);w.writerow(['session','shape','lane','batch','heap_before','heap_after','objects_before','objects_after','heap_delta_per_plan'])
 w.writerows(sorted(retained))
print('AUX_SELECTOR',len(selectors),'AUX_RETAINED_HEAP',len(retained))
amort={}
for p in sorted(root.glob('amort-session-*.txt')):
 for line in p.read_text().splitlines():
  if not line.startswith('AMORT,'):continue
  _,sess,shape,repeats,block,pos,lane,it,ns,by,al=line.split(',')
  key=(shape,int(repeats),int(sess),int(block))
  group=amort.setdefault(key,{})
  assert lane not in group
  group[lane]=(float(ns),int(by),int(al),int(pos),int(it))
assert len(amort)==150
pairs={}
for (shape,n,sess,block),group in amort.items():
 assert set(group)==set(lanes)
 assert sorted(x[3] for x in group.values())==list(range(4))
 assert all(x[0]>0 and x[4]>0 for x in group.values())
 for i,lane in enumerate(lanes):
  exp=((i if sess==1 else 3-i)-block-sess)%4
  assert group[lane][3]==exp
 if block!=0:pairs.setdefault((shape,n),[]).append((sess,group))
with (root/'amort-observed-summary.csv').open('w',newline='') as f:
 w=csv.writer(f)
 names=['shape','repeated_invocations','pairs']
 for lane in lanes:names+=[lane+'_ns',lane+'_bytes',lane+'_allocs']
 for x,y in [('generic','specialized'),('generic','selective'),('specialized','selective'),('noise','selective'),('generic','noise')]:
  tag=x+'_over_'+y;names+=[tag,tag+'_wins',tag+'_session1',tag+'_session2']
 w.writerow(names)
 for key,ps in sorted(pairs.items()):
  assert len(ps)==8; row=[*key,len(ps)]
  for lane in lanes:row += [med([g[lane][i] for _,g in ps]) for i in range(3)]
  for x,y in [('generic','specialized'),('generic','selective'),('specialized','selective'),('noise','selective'),('generic','noise')]:
   rs=[g[x][0]/g[y][0] for _,g in ps]
   row += [med(rs),sum(r>1 for r in rs),*[med([r for r,(s,_) in zip(rs,ps) if s==session]) for session in (1,2)]]
  w.writerow(row)
print('ACTUAL_AMORT_RAW',4*len(amort),'RETAINED',sum(4*len(v) for v in pairs.values()),'CELLS',len(pairs))

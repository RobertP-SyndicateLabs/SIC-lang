import csv,sys,pathlib,statistics as st,collections as col
root=pathlib.Path(sys.argv[1])
lanes={'prepared':['prepared-D','prepared-D-noise','lease','lease-noise','lookup-each'],'batch':['fresh-D','prepared-D','prepared-D-noise','lease','lease-noise','lookup-each'],'lookup':['hit','hit-noise','hit-cloned-key','source-miss','domain-miss','collision-miss','pin-release','stale-invoke'],'admission':['prepare-D','prepare-D-noise','register-invalidate','register-invalidate-noise'],'probe':['invalidate','invalidate-noise']}
blocks={'prepared':6,'batch':7,'lookup':9,'admission':5,'probe':9}
cells={'prepared':12,'batch':16,'lookup':2,'admission':2,'probe':1}
contrasts={
'prepared':[('prepared-D','lease'),('prepared-D-noise','lease'),('lease','lease-noise'),('prepared-D','prepared-D-noise'),('lease','lookup-each'),('prepared-D','lookup-each')],
'batch':[('prepared-D','lease'),('prepared-D-noise','lease'),('fresh-D','lease'),('fresh-D','prepared-D'),('lease','lease-noise'),('prepared-D','prepared-D-noise'),('lease','lookup-each'),('prepared-D','lookup-each')],
'lookup':[('hit',x) for x in lanes['lookup'][1:]],
'admission':[('prepare-D','register-invalidate'),('prepare-D-noise','register-invalidate'),('prepare-D','prepare-D-noise'),('register-invalidate','register-invalidate-noise')],
'probe':[('invalidate','invalidate-noise')]}
groups=col.defaultdict(dict);raw=col.Counter()
for stage in ('timing','batch','lookup','probe'):
 for session in (1,2):
  p=root/f'{stage}-session-{session}.txt';txt=p.read_text() if p.exists() else ''.join(x.read_text() for x in sorted(root.glob(p.name+'.part-*')))
  assert txt and 'PASS' in txt
  for l in txt.splitlines():
   a=l.split(',')
   if a[0]=='ROW':
    _,ss,phase,shape,n,block,pos,lane,reps,ns,b,al=a;ss,n,block,pos,reps=map(int,(ss,n,block,pos,reps));ns,b,al=float(ns),int(b),int(al);assert ns>0 and b>=0 and al>=0 and reps>0
   elif a[0]=='PROBE':
    _,ss,block,pos,lane,n,elapsed=a;ss,block,pos,n,elapsed=map(int,(ss,block,pos,n,elapsed));assert n==16 and elapsed>0;phase,shape,ns,b,al='probe','fixed16',elapsed/n,None,None
   else:continue
   assert ss==session
   key=(phase,shape,n,ss,block);ls=lanes[phase];k=(pos+block+ss)%len(ls)
   if ss==2:k=len(ls)-1-k
   assert lane==ls[k] and lane not in groups[key];groups[key][lane]=(ns,b,al);raw[phase]+=1
for phase,ls in lanes.items():
 assert raw[phase]==2*cells[phase]*blocks[phase]*len(ls),(phase,raw[phase])
 keys=sorted({k[:3] for k in groups if k[0]==phase});assert len(keys)==cells[phase]
 cols=['phase','shape','n','pairs']
 for l in ls:cols.extend(f'{l}_{f}' for f in (('ns',) if phase=='probe' else ('ns','bytes','allocs')))
 for a,b in contrasts[phase]:cols.extend((f'{a}_over_{b}',f'{a}_over_{b}_wins',f'{a}_over_{b}_s1',f'{a}_over_{b}_s2'))
 out=[]
 for key in keys:
  valid=[]
  for s in (1,2):
   for b in range(blocks[phase]):
    g=groups[(*key,s,b)];assert set(g)==set(ls)
    if b:valid.append((s,g))
  row=[*key,len(valid)]
  for l in ls:
   for j in range(1 if phase=='probe' else 3):row.append(st.median(g[l][j] for s,g in valid))
  for a,b in contrasts[phase]:
   vals=[(s,g[a][0]/g[b][0]) for s,g in valid];row += [st.median(v for _,v in vals),sum(v>1 for _,v in vals),*[st.median(v for ss,v in vals if ss==s) for s in (1,2)]]
  out.append(row)
 with (root/f'{phase}-summary.csv').open('w',newline='') as f:w=csv.writer(f,lineterminator='\n');w.writerow(cols);w.writerows(out)
 print(phase,'raw',raw[phase],'retained',cells[phase]*len(ls)*(blocks[phase]-1)*2,'cells',len(keys))
m=col.defaultdict(list)
for l in (root/'memory.txt').read_text().splitlines():
 if not l.startswith('MEMORY,'):continue
 _,shape,n,trial,lane,held,released,count,byte=l.split(',');n,trial,held,released,count,byte=map(int,(n,trial,held,released,count,byte))
 assert lane in ('lease','prepared-D') and n in (31,64) and 0<=trial<=2
 assert (count==n and byte>0) if lane=='lease' else count==byte==0
 m[(shape,n,lane)].append((trial,held,released,count,byte))
assert len(m)==12 and sum(map(len,m.values()))==36
with (root/'memory-summary.csv').open('w',newline='') as f:
 w=csv.writer(f,lineterminator='\n');w.writerow(('shape','plans','lane','trials','held_delta_bytes','released_delta_bytes','entry_count','key_bytes'))
 for k,v in sorted(m.items()):
  assert sorted(x[0] for x in v)==[0,1,2];w.writerow([*k,len(v),*[st.median(x[i] for x in v) for i in range(1,5)]])
print('memory',sum(map(len,m.values())))

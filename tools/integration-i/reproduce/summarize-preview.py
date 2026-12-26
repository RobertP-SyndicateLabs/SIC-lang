import pathlib as p, sys, statistics as s, collections as c
d=p.Path(sys.argv[1]);groups={}
for f in sorted(d.glob('preview-session-*.txt')):
 for line in f.read_text().splitlines():
  if not line.startswith('ROW,'):continue
  _,ses,phase,shape,n,b,pos,lane,count,ns,by,al=line.split(',')
  key=(int(ses),phase,shape,int(n),int(b));g=groups.setdefault(key,{})
  assert lane not in g
  g[lane]=(float(ns),int(by),int(al))
assert all(set(g)=={'canonical','runic','canonical-noise'} for g in groups.values())
print('recorded',sum(map(len,groups.values())),'retained',sum(len(g) for k,g in groups.items() if k[-1]))
for phase in ('prepared','fresh'):
 for shape in ('counter','nested','conditional','wide'):
  for n in (0,512,10000):
   vals=[(k[0],g) for k,g in groups.items() if k[1:4]==(phase,shape,n) and k[-1]]
   if not vals:continue
   pairs=[g['canonical'][0]/g['runic'][0] for _,g in vals]
   noise=[g['canonical'][0]/g['canonical-noise'][0] for _,g in vals]
   metrics=[[s.median(g[l][i] for _,g in vals) for i in (0,1,2)] for l in ('canonical','runic')]
   print(phase,shape,n,'base->runic ns/B/alloc',metrics,'paired',round(s.median(pairs),3),'wins',sum(x>1 for x in pairs),'/',len(pairs),'sessions',[round(s.median(g['canonical'][0]/g['runic'][0] for session,g in vals if session==i),3) for i in sorted({k for k,_ in vals})],'noise',round(s.median(noise),3))

"""Separate process per lane; timed boundaries are internal prepared invocations."""
import csv,json,os,pathlib,subprocess,sys
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
rows=[json.loads(l) for l in (w/'expect.jsonl').open()]
# Inputs must be oracle-qualified. Fixed matrix selects the maximum-budget,
# uncancelled row at each sustained size and representative cutoff rows.
# Defaults to all shapes and 0, 512, 10000; include 1000 for late ceiling.
groups={}
for r in rows:
 k=(r['Name'],r['N']);groups.setdefault(k,[]).append(r)
choices=[]
for (name,n),rs in sorted(groups.items()):
 if n not in (0,512,10000) and not (name in ('ledger','threshold') and n in (10,1000)):continue
 nom=[r for r in rs if r['At']==0]
 if not nom:raise ValueError((name,n,'no uncancelled oracle'))
 full=max(nom,key=lambda x:x['Budget'])
 choices.append((name,n,'full',full))
 # Economical subset of governed cutoff timing: one late-cancel and one
 # competing budget/cancel. Qualification sweeps all selected cutoffs.
 if n==512 and name in ('ledger','threshold','fresh-local','nested'):
  cancel=[r for r in rs if r['At']>0 and r['Budget']==full['Budget'] and r['Code']=='C1-R018']
  if cancel:choices.append((name,n,'late-cancel',max(cancel,key=lambda r:r['At'])))
  both=[r for r in rs if r['At']>0 and r['Budget']<full['Budget']]
  if both:choices.append((name,n,'competing',min(both,key=lambda r:abs(r['Budget']-full['Steps']//2)+abs(r['At']-full['Polls']//2))))
lanes={'canonical':3,'original':0,'pc':2,'pc-placebo':2,'python':None,'python-fast':None,'go':None}
cpus=sorted(os.sched_getaffinity(0))
for idx,cpu in enumerate([cpus[0],cpus[-1]],1):
 with (out/f'timing-{idx}.csv').open('w',newline='') as f:
  wr=csv.writer(f,lineterminator='\n');wr.writerow(['session','cpu','name','n','case','budget','cancel_at','block','position','lane','calls','elapsed_ns','bytes_op','allocs_op'])
  for name,n,case,row in choices[::1 if idx==1 else -1]:
   p=w/'case.json';p.write_text(json.dumps(row))
   for block in range(len(lanes)+1):
    names=list(lanes);k=(block+idx)%len(names);order=names[k:]+names[:k]
    if idx==2:order.reverse()
    for pos,label in enumerate(order):
     env=os.environ|{'CLQ_CASE':str(p),'CLQ_SPEC':str(w/'spec.jsonl'),'GOMAXPROCS':'1'}
     l=lanes[label]
     if l is not None:
      env['CLQ_LANE']=str(l);cmd=[str(w/'sic.test'),'-test.run=^TestCLQ2BTiming$','-test.count=1','-test.benchtime=20ms']
     elif label.startswith('python'):cmd=[sys.executable,str(pathlib.Path(__file__).parent/'timing_python.py'),str(w/'spec.jsonl'),str(p)]+(['fast'] if label=='python-fast' else [])
     else:cmd=[str(w/'go-timing'),str(w/'spec.jsonl'),str(p)]
     r=subprocess.run(['taskset','-c',str(cpu)]+cmd,text=True,capture_output=True,env=env)
     if r.returncode:raise RuntimeError((name,n,case,label,r.stdout,r.stderr))
     z=next(x.split() for x in r.stdout.splitlines() if x.startswith('CLQ2B_RESULT '))
     assert len(z) in (3,5)
     _,count,ns,*alloc=z
     wr.writerow([idx,cpu,name,n,case,row['Budget'],row['At'],block,pos,label,count,ns,*(alloc or ['',''])]);f.flush()

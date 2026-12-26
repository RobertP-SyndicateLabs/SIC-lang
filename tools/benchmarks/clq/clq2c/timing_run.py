import csv,json,os,pathlib,subprocess,sys
from native_driver import project
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
rows=[json.loads(l) for l in (w/'expect.jsonl').open()]
spec={(s['Name'],s['N']):s for s in map(json.loads,(w/'spec.jsonl').open())}
pdir=pathlib.Path(__file__).resolve().parents[1]/'clq2b'
groups={}
for r in rows:groups.setdefault((r['Name'],r['N']),[]).append(r)
choices=[]
for (name,n),rs in sorted(groups.items()):
 if n not in (0,512,10000):continue
 full=max((r for r in rs if r['At']==0),key=lambda x:x['Budget'])
 choices.append((name,n,'full',full))
 if n==512 and name in ('ledger','threshold'):
  cancel=[r for r in rs if r['At']>0 and r['Budget']==full['Budget'] and r['Code']=='C1-R018']
  choices.append((name,n,'late-cancel',max(cancel,key=lambda r:r['At'])))
  both=[r for r in rs if r['At']>0 and r['Budget']<full['Budget']]
  choices.append((name,n,'competing',min(both,key=lambda r:abs(r['Budget']-full['Steps']//2)+abs(r['At']-full['Polls']//2))))
lanes={'canonical':3,'pc':2,'pc-placebo':2,'python-direct':None,'go':None,'node':None,'c':None,'cpp':None}
cpus=sorted(os.sched_getaffinity(0))
def measure(cpu,label,row):
 p=w/'case.json';p.write_text(json.dumps(row))
 env=os.environ|{'CLQ_CASE':str(p),'CLQ_SPEC':str(w/'spec.jsonl'),'GOMAXPROCS':'1','CLQ_FRESH':'0'}
 l=lanes.get(label)
 if l is not None:
  env['CLQ_LANE']=str(l);cmd=[str(w/'sic.test'),'-test.run=^TestCLQ2BTiming$','-test.count=1','-test.benchtime=20ms']
 elif label=='python-direct':cmd=[sys.executable,str(pdir/'timing_python.py'),str(w/'spec.jsonl'),str(p),'fast']
 elif label=='go':cmd=[str(w/'go-timing'),str(w/'spec.jsonl'),str(p)]
 elif label=='node':cmd=['node',str(pathlib.Path(__file__).parent/'node.js'),'timing',str(w/'spec.jsonl'),str(p)]
 else:
  binary='c' if label=='c-fresh-scratch' else label
  mode='timing-fresh-scratch' if label=='c-fresh-scratch' else 'timing'
  cmd=[str(w/f'{binary}-fast'),mode,row['Name'],str(row['N']),str(row['Budget']),str(row['At'])]
 r=subprocess.run(['taskset','-c',str(cpu)]+cmd,text=True,capture_output=True,env=env)
 if r.returncode:raise RuntimeError((row['Name'],row['N'],row['Budget'],row['At'],label,r.stdout[:1000],r.stderr[:1000]))
 if label in ('c','cpp','c-fresh-scratch'):
  base=next(s.removeprefix('BASE\t') for s in r.stdout.splitlines() if s.startswith('BASE\t'))
  actual=project(base,spec[row['Name'],row['N']]);assert actual==dict(row,Init='',Binds=0,Clears=0),(label,row['Name'],actual)
 z=next(x.split() for x in r.stdout.splitlines() if x.startswith('CLQ2B_RESULT '))
 assert len(z) in (3,5)
 return [*z[1:3],*(z[3:] or ['',''])]
def run(prefix,labels,selected):
 for idx,cpu in enumerate([cpus[0],cpus[-1]],1):
  with (out/f'{prefix}-{idx}.csv').open('w',newline='') as f:
   wr=csv.writer(f,lineterminator='\n');wr.writerow(['session','cpu','name','n','case','budget','cancel_at','block','position','lane','calls','elapsed_ns','bytes_op','allocs_op'])
   for name,n,case,row in selected[::1 if idx==1 else -1]:
    for block in range(len(labels)+1):
     names=list(labels);k=(block+idx)%len(names);order=names[k:]+names[:k]
     if idx==2:order.reverse()
     for pos,label in enumerate(order):
      z=measure(cpu,label,row)
      wr.writerow([idx,cpu,name,n,case,row['Budget'],row['At'],block,pos,label,*z]);f.flush()
run('timing',list(lanes),choices)
# C scratch reuse is a separate legitimate prepared implementation choice.
# Compare against resetting destinations per invocation without rebuilding seed.
run('scratch',['c','c-fresh-scratch','pc','pc-placebo'],[q for q in choices if q[0] in ('promotion','wide','ceiling') and q[1] in (0,10000) and q[2]=='full'])

import pathlib,sys,os,subprocess,csv,json
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True,parents=True)
rows=[json.loads(l) for l in (w/'expect.jsonl').open()]
# preregistered witness cutoffs: no-cancel full vs tight budget vs competing cancellation
choices=[('two-limit',10,0),('two-limit',10,7),('two-ok',12,0),('loop-one',17,0),('loop-one',10,0),('loop-one',10,15),('init',8,6)]
lanes={'pc':2,'pc-placebo':2,'python':None,'python-fast':None}
cpus=sorted(os.sched_getaffinity(0))
for idx,cpu in enumerate([cpus[0],cpus[-1]],1):
 with (out/f'challenge-{idx}.csv').open('w') as f:
  wr=csv.writer(f);wr.writerow(['session','cpu','name','budget','cancel_at','block','position','lane','calls','elapsed_ns'])
  for key in choices[::1 if idx==1 else -1]:
   row=next(x for x in rows if (x['Name'],x['Budget'],x['At'])==key)
   p=w/'case.json';p.write_text(json.dumps(row))
   for block in range(5):
    names=list(lanes);k=(block+idx)%len(names);order=names[k:]+names[:k]
    if idx==2:order.reverse()
    for pos,label in enumerate(order):
     env=os.environ|{'CLQ_CASE':str(p),'GOMAXPROCS':'1'}
     l=lanes[label]
     if l is not None:
      env['CLQ_LANE']=str(l);cmd=[str(w/'sic.test'),'-test.run=^TestCLQ2Timing$','-test.count=1']
     elif label.startswith('python'):cmd=[sys.executable,str(pathlib.Path(__file__).parent/'timing_python.py'),str(w/'spec.jsonl'),str(p)]+(['fast'] if label=='python-fast' else [])
     else:cmd=[str(w/'go-timing'),str(w/'spec.jsonl'),str(p)]
     r=subprocess.run(['taskset','-c',str(cpu)]+cmd,text=True,capture_output=True,env=env)
     if r.returncode:raise RuntimeError((key,label,r.stdout,r.stderr))
     _,n,elapsed=next(x for x in r.stdout.splitlines() if x.startswith('CLQ2_RESULT ')).split()
     wr.writerow([idx,cpu,*key,block,pos,label,n,elapsed]);f.flush()

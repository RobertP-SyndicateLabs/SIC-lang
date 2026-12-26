import csv,json,os,pathlib,subprocess,sys
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
rows=[json.loads(l) for l in (w/'expect.jsonl').open()]
specs=[json.loads(l) for l in (w/'spec.jsonl').open()]
# Fully checked fresh route versus prepared on the same exact witnesses;
# no comparison of this boundary to handwritten external algorithms.
choices=[next(r for r in rows if (r['Name'],r['N'],r['Budget'],r['At'])==(s['Name'],s['N'],s['Steps']+1,0)) for s in specs if s['N'] in (0,512,10000)]
lanes={'canonical-fresh':(3,1),'pc-fresh':(2,1),'pc-prepared':(2,0),'pc-fresh-placebo':(2,1)}
cpus=sorted(os.sched_getaffinity(0))
for idx,cpu in enumerate([cpus[0],cpus[-1]],1):
 with (out/f'fresh-{idx}.csv').open('w') as f:
  wr=csv.writer(f,lineterminator='\n');wr.writerow(['session','cpu','name','n','block','position','lane','calls','elapsed_ns','bytes_op','allocs_op'])
  for row in choices[::1 if idx==1 else -1]:
   p=w/'case.json';p.write_text(json.dumps(row))
   for block in range(5):
    names=list(lanes);k=(block+idx)%len(names);order=names[k:]+names[:k]
    if idx==2:order.reverse()
    for pos,label in enumerate(order):
     l,fresh=lanes[label];env=os.environ|{'CLQ_CASE':str(p),'GOMAXPROCS':'1','CLQ_LANE':str(l),'CLQ_FRESH':str(fresh)}
     r=subprocess.run(['taskset','-c',str(cpu),str(w/'sic.test'),'-test.run=^TestCLQ2BTiming$','-test.count=1','-test.benchtime=20ms'],capture_output=True,text=True,env=env,check=True)
     z=next(x.split() for x in r.stdout.splitlines() if x.startswith('CLQ2B_RESULT '));_,calls,ns,b,alloc=z
     wr.writerow([idx,cpu,row['Name'],row['N'],block,pos,label,calls,ns,b,alloc]);f.flush()

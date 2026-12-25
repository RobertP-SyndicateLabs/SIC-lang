import pathlib,sys,os,subprocess,csv
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);aff=sorted(os.sched_getaffinity(0));cpus=[aff[0],aff[-1]]
# Selected groups fixed in advance; pair per group, addsub expression only.
groups={"signed-transition":[4,5,8,9],"wide":[14,15],"limit-success":[18,19],"intermediate-refusal":[16,17,22]}
fixtures={l.split("\t",1)[0]:l for l in (w/'input.tsv').read_text().splitlines()}
lanes={"canonical":3,"original":0,"pc":2,"pc-placebo":2,"python":None,"node":None,"go":None,"c":None,"cpp":None}
for s,cpu in enumerate(cpus,1):
 with (out/f'session-{s}.csv').open('w') as f:
  writer=csv.writer(f);writer.writerow(['session','cpu','group','block','position','lane','calls','elapsed_ns'])
  for g,ids in (groups.items() if s==1 else reversed(list(groups.items()))):
   p=w/f'{g}.tsv';p.write_text('\n'.join(fixtures['addsub'+str(i)] for i in ids)+'\n')
   for b in range(len(lanes)+1):
    order=list(lanes);order=order[(b+s)%len(order):]+order[:(b+s)%len(order)]
    if s==2:order.reverse()
    for pos,l in enumerate(order):
     env=os.environ|{'CLQ_FIXTURES':str(p),'GOMAXPROCS':'1'}
     lane=lanes[l]
     if lane is not None:
      env['CLQ_LANE']=str(lane);cmd=[str(w/'sic.test'),'-test.run=^TestCLQ1BTiming$','-test.count=1']
     elif l=='python':cmd=[sys.executable,str(w/'python.py')]
     elif l=='node':cmd=['node',str(w/'node.js')]
     else:cmd=[str(w/l)]
     r=subprocess.run(['taskset','-c',str(cpu)]+cmd,input=p.read_text(),text=True,capture_output=True,check=True,env=env)
     _,k,ns=next(x for x in r.stdout.splitlines() if x.startswith('CLQ1B_RESULT ')).split()
     writer.writerow([s,cpu,g,b,pos,l,k,ns]);f.flush()

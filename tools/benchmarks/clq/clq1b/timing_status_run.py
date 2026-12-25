import csv,pathlib,subprocess,os,sys
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
aff=sorted(os.sched_getaffinity(0));cpus=[aff[0],aff[-1]]
groups={"limit-success":[18,19],"intermediate-refusal":[16,17,22]}
fixtures={l.split("\t",1)[0]:l for l in (w/'input.tsv').read_text().splitlines()}
lanes=['pc','pc-placebo','python','python-status','node','node-status']
for s,cpu in enumerate(cpus,1):
 with (out/f'session-{s}.csv').open('w') as f:
  writer=csv.writer(f);writer.writerow(['session','cpu','group','block','position','lane','calls','elapsed_ns'])
  for g,ids in (groups.items() if s==1 else reversed(list(groups.items()))):
   p=w/f'{g}.tsv';p.write_text('\n'.join(fixtures['addsub'+str(i)] for i in ids)+'\n')
   for b in range(len(lanes)+1):
    order=lanes[(b+s)%len(lanes):]+lanes[:(b+s)%len(lanes)]
    if s==2:order.reverse()
    for pos,l in enumerate(order):
     env=os.environ|{'CLQ_FIXTURES':str(p),'GOMAXPROCS':'1','CLQ_LANE':'2'}
     if l.startswith('pc'):cmd=[str(w/'sic.test'),'-test.run=^TestCLQ1BTiming$','-test.count=1']
     elif l.startswith('python'):cmd=[sys.executable,str(w/(l+'.py'))]
     else:cmd=['node',str(w/(l+'.js'))]
     r=subprocess.run(['taskset','-c',str(cpu)]+cmd,input=p.read_text(),text=True,capture_output=True,check=True,env=env)
     _,k,ns=next(x for x in r.stdout.splitlines() if x.startswith('CLQ1B_RESULT ')).split()
     writer.writerow([s,cpu,g,b,pos,l,k,ns]);f.flush()

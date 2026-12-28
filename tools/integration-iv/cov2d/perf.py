import subprocess,random,sys,re,json,statistics
binary=sys.argv[1]; seed=int(sys.argv[2]) if len(sys.argv)>2 else 527
routes=['canonical-prepare','nested-prepare','canonical-prepared','canonical-noise','nested-prepared','canonical-fresh','nested-fresh','canonical-batch16','nested-batch16','canonical-batch64','nested-batch64']
rng=random.Random(seed)
rows=[]
for rep in range(4):
 for shape in [0,1,2,99]:
  order=routes[:];rng.shuffle(order)
  for route in order:
   pat=f'^BenchmarkCOV2D$/{shape}/^{route}$'
   proc=subprocess.run([binary,'-test.run=^$','-test.bench='+pat,'-test.benchtime=40ms','-test.count=1','-test.cpu=2'],capture_output=True,text=True,check=True)
   match=re.search(r'BenchmarkCOV2D/\d+/\S+\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',proc.stdout);assert match,proc.stdout
   row=dict(repetition=rep,shape=shape,route=route,ns=int(match[1]),bytes=int(match[2]),allocs=int(match[3]))
   rows.append(row);print(json.dumps(row),flush=True)

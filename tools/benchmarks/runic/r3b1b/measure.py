import csv,os,statistics as st,subprocess,sys,random
from pathlib import Path
binary,output,cpu_arg=sys.argv[1:]
out=Path(output);out.mkdir(parents=True,exist_ok=False)
allowed=sorted(os.sched_getaffinity(0));cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
assert len(cpus)==2 and len(set(cpus))==2 and set(cpus)<=set(allowed)
(out/"host.txt").write_text(subprocess.check_output(["uname","-sm"],text=True)+next(x for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name"))+"\n"+f"CPUs {cpus}, GOMAXPROCS=1, Go 1.26.4, PGO off; 50ms focus/noise; 25ms matrix; block zero warmup then six orders in each session.\n")
names=["counter","accum","conditional","local","nested","wide","empty-refusal"]
cells={"matrix":[(w,n) for w in names for n in (0,512,10000)]+[(w,n) for w in ("counter","nested") for n in (25,100,200,300)],"noise":[(w,n) for w in ("counter","wide") for n in (512,10000)],"focus":[(w,n) for w in ("counter","nested","wide","local") for n in (512,10000)]+[("empty-refusal",10000),("local",0)]}
from itertools import permutations
orders=set(permutations(range(3)))
def run(stage,s,cpu):
 env={**os.environ,"GOMAXPROCS":"1","R3B1B_STAGE":stage,"R2C_SESSION":str(s)}
 cmd=["taskset","-c",str(cpu),binary,"-test.run=^TestR3B1bTiming$","-test.v","-test.count=1","-test.benchtime="+("25ms" if stage=="matrix" else "50ms"),"-test.timeout=20m"]
 log=[]
 with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env,bufsize=1) as p:
  for l in p.stdout:
   log.append(l)
   if l.startswith(("CELL ","panic:","--- FAIL")):print(l.rstrip(),flush=True)
  if p.wait():raise RuntimeError("".join(log))
 return log
def write(name,header,data):
 with (out/name).open("w",newline="") as f:
  w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
def summary(pairs):
 x,y=zip(*pairs);r=[a[-3]/b[-3] for a,b in pairs]
 rng=random.Random(20261225);boot=sorted(st.median([rng.choice(r[:6]) for _ in range(6)]+[rng.choice(r[6:]) for _ in range(6)]) for _ in range(4000))
 return [st.median(a[-3] for a in x),st.median(b[-3] for b in y),st.median(r),boot[100],boot[3899],sum(q>1 for q in r),len(r),st.median(r[:6]),st.median(r[6:]),st.median(a[-2] for a in x),st.median(b[-2] for b in y),st.median(a[-1] for a in x),st.median(b[-1] for b in y)]
hdr=["base_ns","candidate_ns","ratio","lo95","hi95","wins","pairs","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs"]
for stage in ("noise","matrix","focus"):
 rows=[]
 for s,cpu in enumerate(cpus,1):
  for l in run(stage,s,cpu):
   if l.startswith("ROW,"):
    x=l.strip().split(",")[1:];assert x[0]==stage
    rows.append([int(x[1]),cpu,x[2],int(x[3]),x[4],*map(int,x[5:9]),int(x[12]),int(x[13]),float(x[9]),int(x[10]),int(x[11])])
  print(stage,"session",s,"complete",flush=True)
 idx={(r[0],r[2],r[3],r[4],r[5],r[7]):r for r in rows}
 expected={(s,w,n,f,b,l) for s in (1,2) for w,n in cells[stage] for f in ("false","true") for b in range(7) for l in range(3)}
 assert len(rows)==len(expected) and set(idx)==expected,(len(rows),len(expected))
 for s in (1,2):
  for w,n in cells[stage]:
   for f in ("false","true"):
    assert {tuple(r[7] for r in sorted((r for r in rows if r[0]==s and r[2]==w and r[3]==n and r[4]==f and r[5]==b),key=lambda r:r[6])) for b in range(1,7)}==orders
 for s in (1,2):
  for w in sorted(set(w for w,n in cells[stage])):
   write(f"{stage}-{w}-{s}.csv",["session","cpu","workload","n","fresh","block","position","lane","N","steps","inner","ns_op","B_op","allocs_op"],[r for r in rows if r[0]==s and r[2]==w])
 ans=[]
 for w,n in cells[stage]:
  for f in ("false","true"):
   for a,b in ((0,1),(0,2),(1,2)):
    ans.append([w,n,f,a,b,*summary([(idx[s,w,n,f,k,a],idx[s,w,n,f,k,b]) for s in (1,2) for k in range(1,7)])])
 write(stage+"-summary.csv",["workload","n","fresh","base","candidate",*hdr],ans)
 print("VALIDATED",stage,len(rows),"rows",flush=True)
# CPU profiles, no concurrent builds/timing. Retain text tables, not binary blobs.
for w in names:
 for lane in (0,1,2):
  p=out/f"{w}-{lane}.cpu.pb.gz"
  log=subprocess.check_output(["taskset","-c",str(cpus[0]),binary,"-test.run=^TestR3B1bProfile$","-test.v","-test.count=1","-test.cpuprofile="+str(p)],text=True,env={**os.environ,"GOMAXPROCS":"1","R3B1B_PROFILE":w,"R3B1B_LANE":str(lane)})
  files=["=== profile ===\n"+log]
  for flags in (["-top","-nodecount=15"],["-top","-cum","-nodecount=15"],["-list","compiler\\.\\(\\*r1Prepared\\)\\.execute$" if lane==0 else ("compiler\\.\\(\\*r3bPrivate\\)\\.executePC$" if lane==1 else "compiler\\.\\(\\*r3bPrivate\\)\\.executeLazySpan$")]):
   z=subprocess.run(["go","tool","pprof",*flags,binary,str(p)],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   files.append("=== "+" ".join(flags)+" ===\n"+z.stdout)
  (out/f"{w}-{lane}-profile.txt").write_text("\n".join(files))
  p.unlink()
  print("PROFILE",w,lane,"complete",flush=True)

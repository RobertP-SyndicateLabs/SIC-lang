import csv,os,statistics as st,subprocess,sys
from pathlib import Path
from itertools import permutations
binary,output,cpu_arg=sys.argv[1:]
out=Path(output);allowed=sorted(os.sched_getaffinity(0));cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
assert len(cpus)==2 and len(set(cpus))==2 and set(cpus)<=set(allowed)
def write(name,header,data):
 with (out/name).open("w",newline="") as f:
  w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
cross=[];mem=[]
for stage,test in [('cross','TestR3B1aCrossover'),('memory','TestR3B1aMemory')]:
 for s,cpu in enumerate(cpus,1):
  cmd=["taskset","-c",str(cpu),binary,"-test.run=^"+test+"$","-test.v","-test.count=1","-test.benchtime=25ms","-test.timeout=20m"]
  log=[]
  with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env={**os.environ,"GOMAXPROCS":"1","R3B1A_STAGE":stage,"R2C_SESSION":str(s)},bufsize=1) as p:
   for l in p.stdout:
    log.append(l)
    if l.startswith("CELL "):print(l.rstrip(),flush=True)
    if l.startswith("CROSS,"):
     x=l.strip().split(",")[1:];cross.append([int(x[0]),cpu,x[1],*map(int,x[2:7]),float(x[7]),*map(int,x[8:10])])
    if l.startswith("MEM,"):
     x=l.strip().split(",")[1:];mem.append([int(x[0]),cpu,x[1],*map(int,x[2:])])
   if p.wait():raise RuntimeError("".join(log))
cells=[(w,n) for w in ("counter","nested") for n in (0,25,100,200,300,512,10000)]
idx={(r[0],r[2],r[3],r[4],r[6]):r for r in cross}
expected={(s,w,n,b,l) for s in (1,2) for w,n in cells for b in range(9) for l in range(4)}
assert len(cross)==len(expected) and set(idx)==expected
for s in (1,2):
 for w,n in cells:
  for l in range(4):
   assert sorted(idx[s,w,n,b,l][5] for b in range(1,9))==[0,0,1,1,2,2,3,3]
for s in (1,2):
 for w in ("counter","nested"):
  write(f"crossover-{w}-{s}.csv",["session","cpu","workload","n","block","position","lane","N","ns_op","B_op","allocs_op"],[r for r in cross if r[0]==s and r[2]==w])
ans=[]
for w,n in cells:
 for l in range(3):
  a=[idx[s,w,n,b,3][8]/idx[s,w,n,b,l][8] for s in (1,2) for b in range(1,9)]
  ans.append([w,n,3,l,st.median(a),sum(x>1 for x in a),len(a),st.median(a[:8]),st.median(a[8:])])
write("crossover-summary.csv",["workload","n","base","candidate","ratio","wins","pairs","session1","session2"],ans)
names=["counter","accum","conditional","local","nested","wide","empty"]
mi={(r[0],r[2],r[3],r[5]):r for r in mem}
expected={(s,w,b,l) for s in (1,2) for w in names for b in range(7) for l in range(3)}
assert len(mem)==len(expected) and set(mi)==expected
for s in (1,2):
 for w in names:
  assert {tuple(r[5] for r in sorted((mi[s,w,b,l] for l in range(3)),key=lambda x:x[4])) for b in range(1,7)}==set(permutations(range(3)))
write("memory-raw.csv",["session","cpu","workload","block","position","lane","batch","noGC_heap_delta_B","postGC_retained_delta_B","total_alloc_delta_B"],mem)
ans=[]
for w in names:
 for l in range(3):
  rows=[mi[s,w,b,l] for s in (1,2) for b in range(1,7)]
  ans.append([w,l,*[st.median(r[j]/r[6] for r in rows) for j in (7,8,9)],len(rows)])
write("memory-summary.csv",["workload","lane","noGC_heap_delta_per_plan_B","postGC_retained_delta_per_plan_B","total_alloc_delta_per_plan_B","retained_rows"],ans)
print("VALIDATED",len(cross),"crossover and",len(mem),"memory rows",flush=True)

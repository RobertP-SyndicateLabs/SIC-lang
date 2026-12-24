import csv, os, subprocess, sys, statistics as st
from pathlib import Path
binary, output, cpu_arg=sys.argv[1:]
out=Path(output);out.mkdir(parents=True,exist_ok=False)
allowed=sorted(os.sched_getaffinity(0));cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
assert len(cpus)==2 and len(set(cpus))==2 and set(cpus)<=set(allowed)
(out/"host.txt").write_text(subprocess.check_output(["uname","-sm"],text=True)+next(x for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name"))+"\n"+f"CPUs {cpus}; Go 1.26.4, PGO off, GOMAXPROCS=1; 50ms preparation timing, 7 blocks including warmup, 6 retained orders; memory batch 64, 4 blocks including warmup; no execution of compact representation.\n")
names=["counter","accum","conditional","local","nested","wide","empty"]
lanes=["generic-a","generic-b","compact-full","encode","decode","snapshot","regeneration","fidelity","structural","admit"]
def run(s,cpu,test):
 cmd=["taskset","-c",str(cpu),binary,"-test.run=^"+test+"$","-test.v","-test.count=1","-test.benchtime=50ms","-test.timeout=20m"]
 log=[]
 with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env={**os.environ,"GOMAXPROCS":"1","R3B_TIMING":"1","R3B_SESSION":str(s)},bufsize=1) as p:
  for l in p.stdout:
   log.append(l)
   if l.startswith(("CELL ","panic:","--- FAIL")):print(l.rstrip(),flush=True)
  if p.wait():raise RuntimeError("".join(log))
 return log
timing=[];layout=[];memory=[]
for s,cpu in enumerate(cpus,1):
 for l in run(s,cpu,"TestR3BTiming"):
  if l.startswith("TIME,"):
   x=l.strip().split(",")[1:];timing.append([int(x[0]),cpu,x[1],int(x[2]),int(x[3]),x[4],int(x[5]),float(x[6]),int(x[7]),int(x[8])])
  elif l.startswith("LAYOUT,"):
   x=l.strip().split(",")[1:];layout.append([int(x[0]),cpu,x[1],*map(int,x[2:])])
for s,cpu in enumerate(cpus,1):
 for l in run(s,cpu,"TestR3BMemory"):
  if l.startswith("MEM,"):
   x=l.strip().split(",")[1:];memory.append([int(x[0]),cpu,x[1],int(x[2]),int(x[3]),x[4],*map(int,x[5:])])
def write(name,header,data):
 with (out/name).open("w",newline="") as f:
  w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
t={(r[0],r[2],r[3],r[5]):r for r in timing}
assert len(timing)==len(t)==2*7*7*10 and set(t)=={(s,w,b,l) for s in (1,2) for w in names for b in range(7) for l in lanes}
from itertools import permutations
for s in (1,2):
 for w in names:
  assert {tuple(r[5] for r in sorted((t[s,w,b,l] for l in lanes[:3]),key=lambda x:x[4])) for b in range(1,7)}==set(permutations(lanes[:3]))
assert len(layout)==14 and {(r[0],r[2]) for r in layout}=={(s,w) for s in (1,2) for w in names}
m={(r[0],r[2],r[3],r[5]):r for r in memory}
assert len(memory)==len(m)==2*7*4*2 and set(m)=={(s,w,b,l) for s in (1,2) for w in names for b in range(4) for l in ("generic","compact")}
for w in names:
 for s in (1,2):
  write(f"timing-{w}-{s}.csv",["session","cpu","workload","block","position","lane","N","ns_op","B_op","allocs_op"],[r for r in timing if r[0]==s and r[2]==w])
write("layout-raw.csv",["session","cpu","workload","PC","slots","original_op_B","compact_op_B","span_B","constant_B","original_payload_B","compact_payload_B","literal_text_bytes_sum","literal_count","old_code_cap","old_span_cap"],layout)
write("memory-raw.csv",["session","cpu","workload","block","position","lane","batch","noGC_heap_delta_B","postGC_retained_delta_B","total_alloc_delta_B"],memory)
summ=[];paired=[];mem=[]
for w in names:
 for l in lanes:
  r=[t[s,w,b,l] for s in (1,2) for b in range(1,7)]
  summ.append([w,l,st.median(x[7] for x in r),st.median(x[8] for x in r),st.median(x[9] for x in r),len(r)])
 for a,b in [("generic-a","generic-b"),("generic-a","compact-full"),("generic-b","compact-full")]:
  ratios=[t[s,w,k,a][7]/t[s,w,k,b][7] for s in (1,2) for k in range(1,7)]
  paired.append([w,a,b,st.median(ratios),min(ratios),max(ratios),sum(x>1 for x in ratios),len(ratios),st.median(ratios[:6]),st.median(ratios[6:])])
 for l in ("generic","compact"):
  r=[m[s,w,b,l] for s in (1,2) for b in range(1,4)]
  mem.append([w,l,*[st.median(x[j]/x[6] for x in r) for j in (7,8,9)],len(r)])
write("timing-summary.csv",["workload","lane","ns_op","B_op","allocs_op","retained_rows"],summ)
write("paired-summary.csv",["workload","base","candidate","ratio","min","max","wins","pairs","session1","session2"],paired)
write("memory-summary.csv",["workload","lane","noGC_heap_delta_per_plan_B","postGC_retained_delta_per_plan_B","total_alloc_delta_per_plan_B","retained_rows"],mem)
print(f"VALIDATED {len(timing)} timing rows, {len(memory)} memory rows, {len(layout)} layout records; balanced full preparation orders",flush=True)

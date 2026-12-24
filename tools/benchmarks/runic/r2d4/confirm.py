import csv,os,statistics as st,subprocess,sys
from pathlib import Path
binary,out,cpu_arg=sys.argv[1:]
out=Path(out)
allowed=sorted(os.sched_getaffinity(0));cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
if len(cpus)!=2 or len(set(cpus))!=2 or not set(cpus)<=set(allowed):raise SystemExit("two allowed CPUs required")
rows=[]
for s,cpu in enumerate(cpus,1):
 log=subprocess.check_output(["taskset","-c",str(cpu),binary,"-test.run=^TestR2D4Confirm$","-test.v","-test.count=1","-test.benchtime=80ms","-test.timeout=20m"],text=True,env={**os.environ,"GOMAXPROCS":"1","R2D4_MATRIX":"1","R2C_SESSION":str(s)})
 for l in log.splitlines():
  if l.startswith("CONFIRM,"):
   x=l.split(",")[1:];rows.append([int(x[0]),cpu,x[1],int(x[2]),int(x[3]),x[4],int(x[5]),float(x[6]),int(x[7]),int(x[8])])
 print("Confirmation session",s,"complete",flush=True)
cells=[("counter",512),("counter",10000),("conditional",10000),("local",512),("wide",512),("wide",10000),("wide65536",512),("wide-negative",512)]
lanes=["runic-prepared","scratch-prepared","runic-fresh","scratch-fresh"]
idx={(r[0],r[2],r[3],r[4],r[5]):r for r in rows}
assert len(rows)==len(cells)*2*6*4 and set(idx)=={(s,w,n,b,l) for s in (1,2) for w,n in cells for b in range(6) for l in lanes}
with (out/"confirmation-raw.csv").open("w",newline="") as f:
 w=csv.writer(f,lineterminator="\n");w.writerow(["session","cpu","workload","n","block","lane","N","ns_op","B_op","allocs_op"]);w.writerows(rows)
with (out/"confirmation-summary.csv").open("w",newline="") as f:
 writer=csv.writer(f,lineterminator="\n");writer.writerow(["workload","n","base","candidate","old_ns","new_ns","paired_ratio","min_ratio","max_ratio","wins","pairs","session1","session2"])
 for w,n in cells:
  for base,alt in [("runic-prepared","scratch-prepared"),("runic-fresh","scratch-fresh")]:
    pairs=[(idx[s,w,n,b,base],idx[s,w,n,b,alt]) for s in (1,2) for b in range(1,6)]
    x,y=zip(*pairs);r=[a[7]/b[7] for a,b in pairs]
    writer.writerow([w,n,base,alt,st.median(a[7] for a in x),st.median(b[7] for b in y),st.median(r),min(r),max(r),sum(q>1 for q in r),len(r),st.median(r[:5]),st.median(r[5:])])
print(f"Validated {len(rows)} confirmation rows",flush=True)

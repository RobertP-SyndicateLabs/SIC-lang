import csv, os, statistics as st, subprocess, sys
from pathlib import Path
binary,out,cpu_arg=sys.argv[1:]
out=Path(out)
allowed=sorted(os.sched_getaffinity(0));cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
assert len(cpus)==2 and len(set(cpus))==2 and set(cpus)<=set(allowed)
rows=[]
for s,cpu in enumerate(cpus,1):
    cmd=["taskset","-c",str(cpu),binary,"-test.run=^TestR2D4BCrossover$","-test.v","-test.count=1","-test.benchtime=35ms","-test.timeout=20m"]
    with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env={**os.environ,"GOMAXPROCS":"1","R2D4B_STAGE":"crossover","R2C_SESSION":str(s)}) as p:
        logs=[]
        for line in p.stdout:
            logs.append(line)
            if line.startswith("CELL "):print(line.rstrip(),flush=True)
            if line.startswith("CROSS,"):
                x=line.strip().split(",")[1:]
                rows.append([int(x[0]),cpu,x[1],*map(int,x[2:7]),float(x[7]),*map(int,x[8:10])])
        if p.wait():raise RuntimeError("".join(logs))
cells=[(w,n) for w in ("counter","nested") for n in (0,25,100,200,300,512)]
idx={(r[0],r[2],r[3],r[4],r[6]):r for r in rows}
expected={(s,w,n,b,l) for s in (1,2) for w,n in cells for b in range(9) for l in range(4)}
assert len(rows)==len(expected) and set(idx)==expected
for s in (1,2):
    for w,n in cells:
        for l in range(4):
            assert sorted(idx[s,w,n,b,l][5] for b in range(1,9))==[0,0,1,1,2,2,3,3]
def write(name,header,data):
    with (out/name).open("w",newline="") as f:
        w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
for s in (1,2):
    for w in ("counter","nested"):
        write(f"crossover-{w}-{s}.csv",["session","cpu","workload","n","block","position","lane","N","ns_op","B_op","allocs_op"],[r for r in rows if r[0]==s and r[2]==w])
ans=[]
for w,n in cells:
    for l in range(3):
        pairs=[(idx[s,w,n,b,3],idx[s,w,n,b,l]) for s in (1,2) for b in range(1,9)]
        ratios=[a[8]/b[8] for a,b in pairs]
        ans.append([w,n,3,l,st.median(ratios),sum(x>1 for x in ratios),len(ratios),st.median(ratios[:8]),st.median(ratios[8:])])
write("crossover-summary.csv",["workload","n","base","candidate","ratio","wins","pairs","session1","session2"],ans)
print("VALIDATED crossover",len(rows),"rows",flush=True)

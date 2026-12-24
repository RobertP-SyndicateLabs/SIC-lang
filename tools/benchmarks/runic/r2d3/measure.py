import csv, os, statistics as st, subprocess, sys
from pathlib import Path
binary, output, cpu_arg=sys.argv[1:]
out=Path(output);out.mkdir(parents=True,exist_ok=False)
allowed=sorted(os.sched_getaffinity(0))
cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
if len(cpus)!=2 or len(set(cpus))!=2 or not set(cpus)<=set(allowed):raise SystemExit("two allowed CPUs required")
names=["counter","accum","conditional","local","nested","wide","empty-refusal"]
counts=[0,10,25,50,75,100,200,300,512,10000]
lanes=["canonical-prepared","runic-prepared","canonical-fresh","runic-fresh","shadow","hot-prepared","hot-fresh","hot-shadow"]
cells=[(w,n) for w in names for n in counts if w in ("counter","nested") or n in (0,512,10000)]
(out/"host.txt").write_text(subprocess.check_output(["uname","-sm"],text=True)+next(x for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name"))+"\n"+f"CPUs {cpus}, GOMAXPROCS=1, Go 1.26.4, PGO off; 60ms access/preparation (4 blocks), 40ms matrix (4 blocks), first discarded\n")
rows=[]; audits=[]
def run(cpu,pattern,session,benchtime):
    env={**os.environ,"GOMAXPROCS":"1","R2D3_MATRIX":"1","R2C_SESSION":str(session)}
    command=["taskset","-c",str(cpu),binary,"-test.run=^"+pattern+"$","-test.v","-test.count=1","-test.benchtime="+benchtime,"-test.timeout=20m"]
    with subprocess.Popen(command,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env,bufsize=1) as p:
        log=[]
        for line in p.stdout:
            log.append(line)
            if line.startswith(("CELL ","panic:","--- FAIL")):print(line.rstrip(),flush=True)
        if p.wait():raise RuntimeError("".join(log))
    return log
for s,cpu in enumerate(cpus,1):
    for l in run(cpu,"TestR2D3AccessPreparation",s,"60ms"):
        if l.startswith("PHASE,"):
            x=l.strip().split(",")[1:]
            audits.append([int(x[0]),cpu,x[1],int(x[2]),x[3],int(x[4]),float(x[5]),int(x[6]),int(x[7])])
    print("Phase session",s,"complete",flush=True)
    for l in run(cpu,"TestR2D3Matrix",s,"40ms"):
        if l.startswith("ROW,"):
            x=l.strip().split(",")[1:]
            rows.append([int(x[0]),cpu,x[1],*map(int,x[2:8]),x[8],int(x[9]),float(x[10]),int(x[11]),int(x[12])])
def write(name,header,data):
    with (out/name).open("w",newline="") as f:
        w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
idx={(r[0],r[2],r[3],r[8],r[9]):r for r in rows}
expected={(s,w,n,b,l) for s in (1,2) for w,n in cells for b in range(4) for l in lanes}
assert len(rows)==len(expected) and set(idx)==expected
ai={(r[0],r[2],r[3],r[4]):r for r in audits}
ae={(s,w,b,l) for s in (1,2) for w in names for b in range(4) for l in ("scan-original","scan-hot","derive-validate","full-original","full-hot")}
assert len(audits)==len(ae) and set(ai)==ae
write("phase-raw.csv",["session","cpu","workload","block","lane","N","ns_op","B_op","allocs_op"],audits)
def summary(x,y,t,b,a,mid):
    ratio=[p[t]/q[t] for p,q in zip(x,y)]; m=st.median(ratio)
    return [st.median(p[t] for p in x),st.median(q[t] for q in y),m,min(ratio),max(ratio),sum(r>1 for r in ratio),len(ratio),st.median(ratio[:mid]),st.median(ratio[mid:]),st.median(p[b] for p in x),st.median(q[b] for q in y),st.median(p[a] for p in x),st.median(q[a] for q in y)]
hdr=["base_ns","candidate_ns","paired_ratio","min_ratio","max_ratio","wins","pairs","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs"]
a=[]
for w in names:
    for base,alt in [("scan-original","scan-hot"),("full-original","full-hot")]:
        x,y=zip(*[(ai[s,w,b,base],ai[s,w,b,alt]) for s in (1,2) for b in range(1,4)])
        a.append([w,base,alt,*summary(x,y,6,7,8,3)])
write("phase-summary.csv",["workload","base","candidate",*hdr],a)
d=[]
for w in names:
    x=[ai[s,w,b,"derive-validate"] for s in (1,2) for b in range(1,4)]
    d.append([w,st.median(r[6] for r in x),min(r[6] for r in x),max(r[6] for r in x),st.median(r[7] for r in x),st.median(r[8] for r in x)])
write("derive-summary.csv",["workload","median_ns","min_ns","max_ns","B_op","allocs_op"],d)
for w in names:
    selected=[r for r in rows if r[2]==w]
    # Split larger per-workload datasets for practical source review.
    for s in (1,2):
        write(f"raw-{w}-{s}.csv",["session","cpu","workload","n","outer","inner","budget","steps","block","lane","N","ns_op","B_op","allocs_op"],[r for r in selected if r[0]==s])
ss=[]
for w,n in cells:
    for base,alt in [("canonical-prepared","runic-prepared"),("canonical-prepared","hot-prepared"),("runic-prepared","hot-prepared"),("canonical-fresh","runic-fresh"),("canonical-fresh","hot-fresh"),("runic-fresh","hot-fresh"),("canonical-fresh","shadow"),("canonical-fresh","hot-shadow"),("shadow","hot-shadow")]:
        x,y=zip(*[(idx[s,w,n,b,base],idx[s,w,n,b,alt]) for s in (1,2) for b in range(1,4)])
        ss.append([w,n,base,alt,*summary(x,y,11,12,13,3)])
write("matrix-summary.csv",["workload","n","base","candidate",*hdr],ss)
print(f"Validated {len(audits)} phase and {len(rows)} matrix rows, {len(cells)} cells.",flush=True)

for w in names:
    for lane in ("runic-prepared","hot-prepared"):
        path=out/f"{w}-{lane}.cpu.pb.gz"
        log=subprocess.check_output(["taskset","-c",str(cpus[0]),binary,"-test.run=^TestR2D3Profile$","-test.v","-test.count=1","-test.cpuprofile="+str(path)],text=True,env={**os.environ,"GOMAXPROCS":"1","R2D3_PROFILE":w,"R2D3_PROFILE_LANE":lane})
        top=subprocess.check_output(["go","tool","pprof","-top","-nodecount=20",binary,str(path)],text=True,stderr=subprocess.STDOUT)
        (out/f"{w}-{lane}-profile.txt").write_text(log+"\n"+top)
        regex=r"\(\*r1Prepared\).execute$" if lane=="runic-prepared" else r"\(\*r2d3Prepared\).execute$"
        lines=subprocess.check_output(["go","tool","pprof","-list="+regex,binary,str(path)],text=True,stderr=subprocess.STDOUT)
        (out/f"{w}-{lane}-lines.txt").write_text(lines.replace(str(Path(binary).parent)+"/","scratch/"))
        print("Profile",w,lane,"complete",flush=True)

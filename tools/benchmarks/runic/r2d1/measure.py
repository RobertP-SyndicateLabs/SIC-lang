import csv,os,statistics as st,subprocess,sys
from pathlib import Path
binary,output,cpu_arg=sys.argv[1:]
out=Path(output);out.mkdir(parents=True,exist_ok=False)
allowed=sorted(os.sched_getaffinity(0))
cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
if len(cpus)!=2 or len(set(cpus))!=2 or not set(cpus)<=set(allowed):raise SystemExit("two allowed CPUs required")
blocks=4
counts=[0,10,25,50,75,100,200,300,512]
names=["counter","nested"]
lanes=["canonical-prepared","runic-prepared","canonical-fresh","runic-fresh","shadow"]
phases=["parse","validate-parsed","check","lower-checked","regenerate-compare","fidelity","structural","prepare-private","full-preparation"]
(out/"host.txt").write_text(subprocess.check_output(["uname","-sm"],text=True)+next(x for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name"))+"\n"+f"CPUs {cpus}, GOMAXPROCS=1, Go 1.26.4, PGO off, 80ms, 4 blocks/session (first discarded)\n")
rows=[];pr=[]
def run(cpu,pattern,env,extra=[]):
    command=["taskset","-c",str(cpu),binary,"-test.run=^"+pattern+"$","-test.v","-test.count=1","-test.benchtime=80ms","-test.timeout=20m"]+extra
    with subprocess.Popen(command,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env={**os.environ,"GOMAXPROCS":"1",**env},bufsize=1) as p:
        log=[]
        for line in p.stdout:
            log.append(line)
            if line.startswith(("CELL ","PROFILE ","panic:","--- FAIL")):print(line.rstrip(),flush=True)
        if p.wait():raise RuntimeError("".join(log))
    return log
for session,cpu in enumerate(cpus,1):
    env={"R2C_SESSION":str(session),"R2C_BLOCKS":str(blocks)}
    for l in run(cpu,"TestR2DPhases",{**env,"R2D_PHASES":"1"}):
        if l.startswith("PHASE,"):
            x=l.strip().split(",")[1:]
            pr.append([int(x[0]),cpu,x[1],int(x[2]),x[3],int(x[4]),float(x[5]),int(x[6]),int(x[7])])
    print("Phase session",session,"complete",flush=True)
    for l in run(cpu,"TestR2CMatrix",{**env,"R2C_MATRIX":"1"}):
        if l.startswith("R2C,"):
            x=l.strip().split(",")[1:]
            rows.append([int(x[0]),cpu,x[1],*map(int,x[2:8]),x[8],int(x[9]),float(x[10]),int(x[11]),int(x[12])])
def write(name,header,data):
    with (out/name).open("w",newline="") as f:
        w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
idx={(r[0],r[2],r[3],r[8],r[9]):r for r in rows}
expected={(s,w,n,b,l) for s in (1,2) for w in names for n in counts for b in range(blocks) for l in lanes}
assert len(rows)==len(expected) and set(idx)==expected
pi={(r[0],r[2],r[3],r[4]):r for r in pr}
pe={(s,w,b,p) for s in (1,2) for w in names for b in range(blocks) for p in phases}
assert len(pr)==len(pe) and set(pi)==pe
write("phase-raw.csv",["session","cpu","workload","block","phase","N","ns_op","B_op","allocs_op"],pr)
ps=[]
for w in names:
 for p in phases:
    pairs=[pi[s,w,b,p] for s in (1,2) for b in range(1,blocks)]
    ps.append([w,p,st.median(r[6] for r in pairs),min(r[6] for r in pairs),max(r[6] for r in pairs),st.median(r[7] for r in pairs),st.median(r[8] for r in pairs)])
write("phase-summary.csv",["workload","phase","median_ns","min_ns","max_ns","median_B","median_allocs"],ps)
for w in names:
    write(f"crossover-{w}.csv",["session","cpu","workload","n","outer","inner","budget","steps","block","lane","N","ns_op","B_op","allocs_op"],[r for r in rows if r[2]==w])
summary=[]
for w in names:
 for n in counts:
    for base,alt in [("canonical-prepared","runic-prepared"),("canonical-fresh","runic-fresh"),("canonical-fresh","shadow")]:
        pairs=[(idx[s,w,n,b,base],idx[s,w,n,b,alt]) for s in (1,2) for b in range(1,blocks)]
        x,y=zip(*pairs);ratio=[a[11]/b[11] for a,b in pairs]
        summary.append([w,n,base,alt,st.median(a[11] for a in x),st.median(b[11] for b in y),st.median(ratio),min(ratio),max(ratio),sum(r>1 for r in ratio),len(ratio),st.median(ratio[:3]),st.median(ratio[3:])])
write("crossover-summary.csv",["workload","n","base","candidate","base_ns","candidate_ns","paired_ratio","min_ratio","max_ratio","wins","pairs","session1","session2"],summary)
print(f"Validated {len(pr)} phase and {len(rows)} crossover records",flush=True)
for w in ["counter","local","nested","wide"]:
    cp=out/f"{w}.cpu.pb.gz";mp=out/f"{w}.mem.pb.gz"
    log=run(cpus[0],"TestR2DPreparedProfile",{"R2D_PROFILE":w,"R2D_PROFILE_DURATION":"3s"},["-test.cpuprofile="+str(cp),"-test.memprofile="+str(mp)])
    (out/f"{w}-profile-log.txt").write_text("".join(log))
    for mode,opt,file in [("cpu-flat",[],cp),("cpu-cumulative",["-cum"],cp),("alloc-space",["-alloc_space"],mp),("alloc-objects",["-alloc_objects"],mp)]:
        text=subprocess.check_output(["go","tool","pprof","-top","-nodecount=25",*opt,binary,str(file)],text=True,stderr=subprocess.STDOUT)
        (out/f"{w}-{mode}.txt").write_text(text)
    annotated=subprocess.check_output(["go","tool","pprof","-list=\\(\\*r1Prepared\\).execute$",binary,str(cp)],text=True,stderr=subprocess.STDOUT)
    (out/f"{w}-execute-lines.txt").write_text(annotated.replace(str(Path(binary).parent)+"/","scratch/"))
    print("Profile",w,"complete",flush=True)

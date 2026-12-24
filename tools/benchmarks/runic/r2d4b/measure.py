import csv, os, statistics as st, subprocess, sys, random
from pathlib import Path
binary, output, cpu_arg=sys.argv[1:]
out=Path(output);out.mkdir(parents=True,exist_ok=False)
allowed=sorted(os.sched_getaffinity(0))
cpus=[allowed[0],allowed[-1]] if cpu_arg=="auto" else list(map(int,cpu_arg.split(",")))
assert len(cpus)==2 and len(set(cpus))==2 and set(cpus)<=set(allowed)
(out/"host.txt").write_text(subprocess.check_output(["uname","-sm"],text=True)+next(x for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name"))+"\n"+f"CPUs {cpus}, GOMAXPROCS=1, Go 1.26.4, PGO off; 60ms focus/kernel/noise; 35ms matrix; one warmup, six balanced orders per session\n")
names=["counter","accum","conditional","local","nested","wide","empty-refusal"]
focus=[("counter",512),("counter",10000),("wide",512),("wide",10000),("wide-negative",512),("wide65536",512)]
matrix=[(w,n) for w in names for n in (512,10000)]+[("counter",n) for n in (0,25,100,300)]+[("nested",n) for n in (0,25,100)]+[(w,512) for w in ("wide128","wide4096","wide65536","wide-negative")]
noise=[("counter",512),("wide",512)]
arith=["small","promotion","wide64-demote","wide65-mixed","wide128-mixed","wide1024-mixed","wide1024-negative","wide4096-mixed","wide65536-mixed","wide-wide","wide-cancel","wide-overflow"]
orders={(0,1,2),(0,2,1),(1,0,2),(1,2,0),(2,0,1),(2,1,0)}
def run(stage,s,cpu):
    env={**os.environ,"GOMAXPROCS":"1","R2D4B_STAGE":stage,"R2C_SESSION":str(s)}
    pattern="TestR2D4BArithmeticTiming" if stage=="kernel" else "TestR2D4BTiming"
    benchtime="35ms" if stage=="matrix" else "60ms"
    cmd=["taskset","-c",str(cpu),binary,"-test.run=^"+pattern+"$","-test.v","-test.count=1","-test.benchtime="+benchtime,"-test.timeout=20m"]
    log=[]
    with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env,bufsize=1) as p:
        for line in p.stdout:
            log.append(line)
            if line.startswith(("CELL ","panic:","--- FAIL")):print(line.rstrip(),flush=True)
        if p.wait():raise RuntimeError("".join(log))
    return log
def write(name,header,data):
    with (out/name).open("w",newline="") as f:
        w=csv.writer(f,lineterminator="\n");w.writerow(header);w.writerows(data)
def summary(pairs):
    x,y=zip(*pairs);ratios=[a[-3]/b[-3] for a,b in pairs]
    rng=random.Random(20261224)
    # paired bootstrap within session (6 pairs each). Exploratory intervals.
    boot=sorted(st.median([rng.choice(ratios[:6]) for _ in range(6)]+[rng.choice(ratios[6:]) for _ in range(6)]) for _ in range(4000))
    return [st.median(a[-3] for a in x),st.median(b[-3] for b in y),st.median(ratios),boot[100],boot[3899],sum(r>1 for r in ratios),len(ratios),st.median(ratios[:6]),st.median(ratios[6:]),st.median(a[-2] for a in x),st.median(b[-2] for b in y),st.median(a[-1] for a in x),st.median(b[-1] for b in y)]
hdr=["base_ns","candidate_ns","ratio","lo95","hi95","wins","pairs","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs"]
for stage in ("noise","focus","kernel","matrix"):
    rows=[]
    for s,cpu in enumerate(cpus,1):
        for line in run(stage,s,cpu):
            if stage=="kernel" and line.startswith("ARITH,"):
                x=line.strip().split(",")[1:]
                rows.append([int(x[0]),cpu,x[1],*map(int,x[2:6]),float(x[6]),*map(int,x[7:9])])
            elif stage!="kernel" and line.startswith("ROW,"):
                x=line.strip().split(",")[1:]
                assert x[0]==stage
                rows.append([int(x[1]),cpu,x[2],int(x[3]),x[4],*map(int,x[5:9]),int(x[12]),int(x[13]),float(x[9]),int(x[10]),int(x[11])])
        print(stage,"session",s,"complete",flush=True)
    if stage=="kernel":
        idx={(r[0],r[2],r[3],r[5]):r for r in rows}
        expected={(s,w,b,l) for s in (1,2) for w in arith for b in range(7) for l in range(3)}
        assert len(rows)==len(expected) and set(idx)==expected
        for s in (1,2):
            for w in arith:
                assert {tuple(r[5] for r in sorted((r for r in rows if r[0]==s and r[2]==w and r[3]==b),key=lambda r:r[4])) for b in range(1,7)}==orders
        write("kernel-raw.csv",["session","cpu","workload","block","position","lane","N","ns_op","B_op","allocs_op"],rows)
        ans=[]
        for w in arith:
            for a,b in ((0,1),(0,2),(1,2)):
                ans.append([w,a,b,*summary([(idx[s,w,k,a],idx[s,w,k,b]) for s in (1,2) for k in range(1,7)])])
        write("kernel-summary.csv",["workload","base","candidate",*hdr],ans)
    else:
        cells={"noise":noise,"focus":focus,"matrix":matrix}[stage]
        idx={(r[0],r[2],r[3],r[4],r[5],r[7]):r for r in rows}
        expected={(s,w,n,f,b,l) for s in (1,2) for w,n in cells for f in ("true","false") for b in range(7) for l in range(3)}
        assert len(rows)==len(expected) and set(idx)==expected,(len(rows),len(expected))
        for s in (1,2):
            for w,n in cells:
                for f in ("true","false"):
                    assert {tuple(r[7] for r in sorted((r for r in rows if r[0]==s and r[2]==w and r[3]==n and r[4]==f and r[5]==b),key=lambda r:r[6])) for b in range(1,7)}==orders
        for s in (1,2):
            # Split by workload for practical repository review.
            for w in sorted(set(w for w,n in cells)):
                write(f"{stage}-{w}-{s}.csv",["session","cpu","workload","n","fresh","block","position","lane","N","steps","inner","ns_op","B_op","allocs_op"],[r for r in rows if r[0]==s and r[2]==w])
        ans=[]
        for w,n in cells:
            for f in ("false","true"):
                for a,b in ((0,1),(0,2),(1,2)):
                    ans.append([w,n,f,a,b,*summary([(idx[s,w,n,f,k,a],idx[s,w,n,f,k,b]) for s in (1,2) for k in range(1,7)])])
        write(stage+"-summary.csv",["workload","n","fresh","base","candidate",*hdr],ans)
    print("VALIDATED",stage,len(rows),"raw rows; all six retained orders",flush=True)

#!/usr/bin/env python3
import csv,os,random,subprocess,sys,time,pathlib
D=pathlib.Path(__file__).resolve().parent
B=pathlib.Path(sys.argv[1]).resolve()
OUT=pathlib.Path(sys.argv[2]).resolve()
OUT.mkdir(parents=True,exist_ok=True)
langs={"python":[sys.executable,str(D/"python.py")],"node":["node",str(D/"node.js")],"go":[str(B/"go")],"c":[str(B/"c")],"cpp":[str(B/"cpp")]}
sic={"original":0,"numeric":1,"pc":2,"canonical":3,"pc-placebo":2}
cpus=sorted(os.sched_getaffinity(0))
if len(cpus)<2:raise RuntimeError("need two allowed CPUs")
cpus=[cpus[0],cpus[-1]]
def invoke(lane,name,n,boundary,mode,cpu):
    env=os.environ.copy();env.update(GOMAXPROCS="1",CLQ_NAME=name,CLQ_N=str(n),CLQ_FRESH=str(int(boundary=="fresh")),CLQ_ONCE=str(int(boundary=="process")))
    if lane in sic:
        env["CLQ_LANE"]=str(sic[lane])
        cmd=[str(B/"sic.test"),"-test.run=^TestCLQ$","-test.count=1"]
    else:cmd=langs[lane]+[name,str(n),"once" if boundary=="process" else mode]
    start=time.perf_counter_ns()
    z=subprocess.run(["taskset","-c",str(cpu)]+cmd,env=env,capture_output=True,text=True,check=True)
    elapsed=time.perf_counter_ns()-start
    if boundary=="process":
        assert "CLQ_OK" in z.stdout,z.stdout
        return 2,elapsed
    line=next(l for l in z.stdout.splitlines() if l.startswith("CLQ_RESULT "))
    k,ns=map(int,line.split()[1:]);assert k>0 and ns>0
    return k,ns
cells=[(s,n) for s in ("counter","accum","conditional","local","nested","wide") for n in (512,10000)]+[("counter",0),("nested",0)]
# Source execution all lanes; independent ceiling-screened positive-wide lane and fresh SIC admission.
groups=[("warm","raw",name,n,list(sic)+list(langs)) for name,n in cells]
groups += [("warm","ceiling","wide",n,list(langs)) for n in (512,10000)]
groups += [("fresh","governed",name,n,list(sic)) for name,n in cells]
# process rows include validation of two calls; SIC harness builds all ready lanes, not production startup.
groups += [("process","raw",name,n,list(sic)+list(langs)) for name,n in (("counter",0),("nested",512))]
for session,cpu in enumerate(cpus,1):
    rng=random.Random(20261225+session);order=groups[:];rng.shuffle(order)
    with (OUT/f"session-{session}.csv").open("w",newline="") as f:
        w=csv.writer(f);w.writerow(["session","cpu","boundary","contract","workload","n","block","position","lane","calls","elapsed_ns","ns_per_call"])
        for boundary,mode,name,n,lanes in order:
            for block in range(5):
                # Rotate position, reverse in session 2. Block zero is discarded.
                rotated=lanes[(block+session)%len(lanes):]+lanes[:(block+session)%len(lanes)]
                if session==2:rotated=rotated[::-1]
                for pos,lane in enumerate(rotated):
                    calls,ns=invoke(lane,name,n,boundary,mode,cpu)
                    w.writerow([session,cpu,boundary,mode,name,n,block,pos,lane,calls,ns,f"{ns/calls:.6f}"]);f.flush()
            print(session,boundary,mode,name,n,flush=True)

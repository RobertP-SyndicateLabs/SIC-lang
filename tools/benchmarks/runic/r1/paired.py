"""Prepared invocation pilot: alternating lanes on two allowed Linux CPUs."""
import csv,re,statistics,subprocess,sys,os
if len(sys.argv)!=4: raise SystemExit("usage: paired.py TEST_BINARY RAW_CSV CPU,CPU")
binary,dest,cpus=sys.argv[1:]
cores=[int(x) for x in cpus.split(",")]
if len(cores)!=2 or len(set(cores))!=2 or not set(cores)<=os.sched_getaffinity(0):
    raise SystemExit("need two distinct allowed Linux CPUs")
rows=[]
for session,cpu in enumerate(cores,1):
    for block in range(15):
        lanes=["canonical-prepared","runic-prepared"]
        if block%2: lanes.reverse()
        for lane in lanes:
            cmd=["taskset","-c",str(cpu),binary,"-test.run=^$",
                 "-test.bench=^BenchmarkRunicR1$/^"+lane+"$",
                 "-test.benchtime=100ms","-test.benchmem","-test.count=1"]
            out=subprocess.check_output(cmd,text=True,env={**os.environ,"GOMAXPROCS":"1"})
            pat=r"^BenchmarkRunicR1/"+lane+r"(?:-\d+)?\s+(\d+)\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op"
            matches=re.findall(pat,out,re.M)
            if len(matches)!=1 or not re.search(r"^PASS$",out,re.M): raise SystemExit(out)
            n,ns,b,a=matches[0]
            rows.append((session,cpu,block,lane,int(n),float(ns),int(b),int(a)))
with open(dest,"x",newline="") as f:
    w=csv.writer(f,lineterminator="\n");w.writerow(["session","cpu","block","lane","iterations","ns_per_op","bytes_per_op","allocs_per_op"]);w.writerows(rows)
for session in (1,2):
    paired=[{r[3]:r[5] for r in rows if r[0]==session and r[2]==b} for b in range(2,15)]
    a=[v["canonical-prepared"] for v in paired];b=[v["runic-prepared"] for v in paired]
    print(f"session {session} cpu {cores[session-1]}: {statistics.median(a):.1f} -> {statistics.median(b):.1f} ns/op, paired reduction {100*statistics.median(1-y/x for x,y in zip(a,b)):.2f}%, {sum(y<x for x,y in zip(a,b))}/13 wins")

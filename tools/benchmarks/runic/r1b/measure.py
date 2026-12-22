"""Same binary, two pinned sessions, balanced block order; discard block 0."""
import csv, os, re, statistics, subprocess, sys
if len(sys.argv)!=4: raise SystemExit("usage: measure.py binary csv cpu,cpu")
binary,dest,cores=sys.argv[1:];cores=list(map(int,cores.split(",")))
if len(cores)!=2 or len(set(cores))!=2 or not set(cores)<=os.sched_getaffinity(0): raise SystemExit("need two allowed CPUs")
cells=[("Preparation","",["r1a","r1b"])]
cells += [("Distribution",d,["canonical","runic"]) for d in ("true","false","alternating","balanced","wide")]
cells += [("Amortization","N"+str(n),["canonical","r1a","r1b"]) for n in (1,2,5,10,25,50,100,1000)]
rows=[]
for session,cpu in enumerate(cores,1):
 for group,case,lanes in cells:
  for block in range(6):
   ordered=lanes[block%len(lanes):]+lanes[:block%len(lanes)]
   if session==2:ordered=ordered[::-1]
   for lane in ordered:
    name="BenchmarkR1B"+group+("/"+case if case else "")+"/"+lane
    regex="/".join("^"+part+"$" for part in name.split("/"))
    out=subprocess.check_output(["taskset","-c",str(cpu),binary,"-test.run=^$","-test.bench="+regex,"-test.benchtime=40ms","-test.benchmem","-test.count=1"],text=True,env={**os.environ,"GOMAXPROCS":"1"})
    match=re.findall(r"^"+re.escape(name)+r"(?:-\d+)?\s+(\d+)\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",out,re.M)
    if len(match)!=1 or not re.search(r"^PASS$",out,re.M):raise SystemExit(out)
    n,ns,b,a=match[0];rows.append((session,cpu,group,case,block,lane,int(n),float(ns),int(b),int(a)))
  print(f"session {session}: {group} {case} complete",flush=True)
with open(dest,"x",newline="") as f:
 w=csv.writer(f,lineterminator="\n");w.writerow(["session","cpu","group","case","block","lane","iterations","ns_per_op","bytes_per_op","allocs_per_op"]);w.writerows(rows)
for group,case,lanes in cells:
 base=lanes[0]; comp=lanes[-1]
 for sess in (1,2):
  pairs=[{r[5]:r for r in rows if r[:5]==(sess,cores[sess-1],group,case,block)} for block in range(1,6)]
  if any(set(p)!=set(lanes) for p in pairs):raise SystemExit("incomplete block")
  med={lane:statistics.median(p[lane][7] for p in pairs) for lane in lanes}
  alloc={lane:(statistics.median(p[lane][8] for p in pairs),statistics.median(p[lane][9] for p in pairs)) for lane in lanes}
  change=statistics.median(1-p[comp][7]/p[base][7] for p in pairs)
  wins=sum(p[comp][7]<p[base][7] for p in pairs)
  print(f"{group} {case} session {sess}: {med}; {comp} vs {base} {change*100:+.2f}% shorter; {wins}/5 wins; B/allocs {alloc}")

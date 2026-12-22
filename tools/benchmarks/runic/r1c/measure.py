import csv,os,re,statistics,subprocess,sys
if len(sys.argv)!=4:raise SystemExit("usage: measure.py binary csv cpu,cpu")
binary,dest,cpus=sys.argv[1:]
cores=list(map(int,cpus.split(",")))
if len(cores)!=2 or len(set(cores))!=2 or not set(cores)<=os.sched_getaffinity(0):raise SystemExit("need two different allowed CPUs")
# Longer than R.1b (100ms vs 40ms), alternating lane order, first block dropped.
cells=[("Phase","",["parse","validate","check","lower","regenerate","fidelity","private","full-a","full-b","full-c"])]
cells += [("Amortization","N"+str(n),["canonical","r1a","r1b","r1c"]) for n in (1,2,5,10,25,50,100,1000)]
rows=[]
with open(dest,"x",newline="") as f:
 w=csv.writer(f,lineterminator="\n");w.writerow(["session","cpu","group","case","block","lane","iterations","ns_per_op","bytes_per_op","allocs_per_op"])
 for session,cpu in enumerate(cores,1):
  for group,case,lanes in cells:
   for block in range(5):
    order=lanes[block%len(lanes):]+lanes[:block%len(lanes)]
    if session==2:order=order[::-1]
    for lane in order:
     name="BenchmarkR1C"+group+("/"+case if case else "")+"/"+lane
     regex="/".join("^"+part+"$" for part in name.split("/"))
     out=subprocess.check_output(["taskset","-c",str(cpu),binary,"-test.run=^$","-test.bench="+regex,"-test.benchtime=100ms","-test.benchmem","-test.count=1"],text=True,env={**os.environ,"GOMAXPROCS":"1"})
     match=re.findall(r"^"+re.escape(name)+r"(?:-\d+)?\s+(\d+)\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",out,re.M)
     if len(match)!=1 or not re.search(r"^PASS$",out,re.M):raise SystemExit(out)
     n,ns,b,a=match[0];row=(session,cpu,group,case,block,lane,int(n),float(ns),int(b),int(a));rows.append(row);w.writerow(row);f.flush()
   print(f"session {session}: {group} {case} complete",flush=True)
for group,case,lanes in cells:
 for session,cpu in enumerate(cores,1):
  pairs=[{r[5]:r for r in rows if r[:5]==(session,cpu,group,case,k)} for k in range(1,5)]
  if any(set(p)!=set(lanes) for p in pairs):raise SystemExit("incomplete block")
  med={lane:statistics.median(p[lane][7] for p in pairs) for lane in lanes}
  alloc={lane:(statistics.median(p[lane][8] for p in pairs),statistics.median(p[lane][9] for p in pairs)) for lane in lanes}
  base,alt=("full-b","full-c") if group=="Phase" else ("canonical","r1c")
  gain=statistics.median(1-p[alt][7]/p[base][7] for p in pairs)
  wins=sum(p[alt][7]<p[base][7] for p in pairs)
  print(f"{group} {case} session {session}: {med}; {alt} vs {base} {100*gain:+.2f}% shorter, {wins}/4 wins; B/allocs {alloc}")

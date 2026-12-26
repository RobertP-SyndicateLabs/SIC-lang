from pathlib import Path
from itertools import permutations
import csv, statistics as st, random, sys
d=Path(sys.argv[1]); data={}; mem={}; seen={}; cap=[]
for sess in (1,2):
    raw=d/f"session-{sess}.txt"
    parts=sorted(d.glob(f"session-{sess}.part-*.txt"))
    assert raw.is_file() != bool(parts)
    lines=(raw.read_text() if raw.is_file() else "".join(p.read_text() for p in parts)).splitlines()
    assert lines[-1]=="PASS"
    for line in lines:
        if not line.startswith(("ROW,","MEM,","CAP,")):continue
        a=line.split(",")
        if a[0]=="ROW":
            _,s,w,n,p,b,pos,l,_,ns,byte,alloc=a
            key=(w,int(n),p,int(s),int(b),int(l))
            assert key not in data
            data[key]=(float(ns),int(byte),int(alloc))
            seen.setdefault(key[:-1],{})[int(pos)]=int(l)
        elif a[0]=="CAP":cap.append(a[1:])
        else:
            _,s,w,n,b,pos,l,total,ret=a
            mem[w,int(s),int(b),int(l)]=(int(total)/128,int(ret)/128)
stages=sorted({k[:3] for k in data})
for w,n,p in stages:
    for s in (1,2):
        orders=[tuple(seen[w,n,p,s,b][x] for x in range(4)) for b in range(1,9)]
        assert len(set(orders))==8
        assert all(sorted(o[x] for o in orders)==[0,0,1,1,2,2,3,3] for x in range(4))
with (d/"paired-summary.csv").open("w") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(["workload","n","stage","base","candidate","base_ns","candidate_ns","ratio","lo95","hi95","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs"])
    for w,n,p in stages:
        for a,b in ((0,1),(0,2),(0,3),(1,2),(1,3),(2,3)):
            t=[(data[w,n,p,s,k,a],data[w,n,p,s,k,b]) for s in (1,2) for k in range(1,9)]
            x,y=zip(*t);r=[p[0]/q[0] for p,q in t]; rng=random.Random(20261226)
            bt=sorted(st.median(rng.choices(r[:8],k=8)+rng.choices(r[8:],k=8)) for _ in range(4000))
            cw.writerow([w,n,p,a,b,st.median(z[0] for z in x),st.median(z[0] for z in y),st.median(r),bt[100],bt[3899],st.median(r[:8]),st.median(r[8:]),st.median(z[1] for z in x),st.median(z[1] for z in y),st.median(z[2] for z in x),st.median(z[2] for z in y)])
p=d/"paired-summary.csv"
with p.open() as f:
    reader=csv.DictReader(f); records=list(reader); fields=reader.fieldnames
for phase,base in sorted({(a["stage"],a["base"]) for a in records}):
    with (d/f"paired-{phase}-{base}.csv").open("w") as f:
        writer=csv.DictWriter(f,fieldnames=fields,lineterminator="\n");writer.writeheader()
        writer.writerows(a for a in records if a["stage"]==phase and a["base"]==base)
p.unlink()
with (d/"memory-summary.csv").open("w") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(["workload","lane","allocated_bytes","live_gc_bytes"])
    for w in sorted({k[0] for k in mem}):
        for lane in (0,1,2,3):
            t=[mem[w,s,k,lane] for s in (1,2) for k in range(1,9)]
            cw.writerow([w,lane,*map(st.median,zip(*t))])
print(f"validated {len(data)} timings and {len(mem)} retained-memory blocks")

with (d/"capacity.csv").open("w") as f:
 writer=csv.writer(f,lineterminator="\n");writer.writerow(["session","workload","n","lane","length","code_cap","span_cap","constant_cap"]);writer.writerows(cap)
 assert all(int(x[4])==int(x[5])==int(x[6])==int(x[7]) for x in cap if x[3]=="3")

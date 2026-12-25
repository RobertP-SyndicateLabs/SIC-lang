from pathlib import Path
from itertools import permutations
import csv, statistics as st, random, sys
d=Path(sys.argv[1]); data={}; mem={}; seen={}
for sess in (1,2):
    raw=d/f"session-{sess}.txt"
    parts=sorted(d.glob(f"session-{sess}.part-*.txt"))
    assert raw.is_file() != bool(parts)
    lines=(raw.read_text() if raw.is_file() else "".join(p.read_text() for p in parts)).splitlines()
    assert lines[-1]=="PASS"
    for line in lines:
        if not line.startswith(("ROW,","MEM,")):continue
        a=line.split(",")
        if a[0]=="ROW":
            _,s,w,n,p,b,pos,l,_,ns,byte,alloc=a
            key=(w,int(n),p,int(s),int(b),int(l))
            assert key not in data
            data[key]=(float(ns),int(byte),int(alloc))
            seen.setdefault(key[:-1],{})[int(pos)]=int(l)
        else:
            _,s,w,n,b,pos,l,total,ret=a
            mem[w,int(s),int(b),int(l)]=(int(total)/128,int(ret)/128)
stages=sorted({k[:3] for k in data})
for w,n,p in stages:
    for s in (1,2):
        assert {tuple(seen[w,n,p,s,b][x] for x in range(3)) for b in range(1,7)}==set(permutations(range(3)))
with (d/"paired-summary.csv").open("w") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(["workload","n","stage","base","candidate","base_ns","candidate_ns","ratio","lo95","hi95","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs"])
    for w,n,p in stages:
        for a,b in ((0,1),(0,2),(1,2)):
            t=[(data[w,n,p,s,k,a],data[w,n,p,s,k,b]) for s in (1,2) for k in range(1,7)]
            x,y=zip(*t);r=[p[0]/q[0] for p,q in t]; rng=random.Random(20261226)
            bt=sorted(st.median(rng.choices(r[:6],k=6)+rng.choices(r[6:],k=6)) for _ in range(4000))
            cw.writerow([w,n,p,a,b,st.median(z[0] for z in x),st.median(z[0] for z in y),st.median(r),bt[100],bt[3899],st.median(r[:6]),st.median(r[6:]),st.median(z[1] for z in x),st.median(z[1] for z in y),st.median(z[2] for z in x),st.median(z[2] for z in y)])
p=d/"paired-summary.csv"
with p.open() as f:
    reader=csv.DictReader(f); records=list(reader); fields=reader.fieldnames
for phase in sorted({a["stage"] for a in records}):
    with (d/f"paired-{phase}.csv").open("w") as f:
        writer=csv.DictWriter(f,fieldnames=fields,lineterminator="\n");writer.writeheader()
        writer.writerows(a for a in records if a["stage"]==phase)
p.unlink()
with (d/"memory-summary.csv").open("w") as f:
    cw=csv.writer(f,lineterminator="\n")
    cw.writerow(["workload","lane","allocated_bytes","live_gc_bytes"])
    for w in sorted({k[0] for k in mem}):
        for lane in (0,1,2):
            t=[mem[w,s,k,lane] for s in (1,2) for k in range(1,7)]
            cw.writerow([w,lane,*map(st.median,zip(*t))])
print(f"validated {len(data)} timings and {len(mem)} retained-memory blocks")

from pathlib import Path
import csv,statistics as st,random,sys
d=Path(sys.argv[1]); data={}; orders={}; meta=[]
for session in (1,2):
 p=d/f"session-{session}.txt";parts=sorted(d.glob(f"session-{session}.part-*.txt"))
 assert p.is_file()!=bool(parts)
 lines=(p.read_text() if p.is_file() else "".join(x.read_text() for x in parts)).splitlines()
 assert lines[-1]=="PASS"
 for l in lines:
  a=l.split(",")
  if a[0]=="META":meta.append(a[1:]);continue
  if a[0]!="ROW":continue
  _,s,w,b,p,k,pos,l,_,ns,bytes_,alloc=a
  key=(w,b,int(p),int(s),int(k),int(l));assert key not in data
  data[key]=(float(ns),int(bytes_),int(alloc))
  orders.setdefault(key[:-1],{})[int(pos)]=int(l)
cases=sorted({k[:3] for k in data})
for w,b,p in cases:
 for s in (1,2):
  o=[tuple(orders[w,b,p,s,k][j] for j in range(4)) for k in range(1,9)]
  assert len(set(o))==8 and all(sorted(x[j] for x in o)==[0,0,1,1,2,2,3,3] for j in range(4))
with (d/"cost-summary.csv").open("w") as f:
 c=csv.writer(f,lineterminator="\n")
 c.writerow(["workload","bounded","phase","lane","median_ns","B_op","allocs","ratio_to_base","lo95","hi95","session1","session2"])
 for w,b,p in cases:
  for l in range(4):
   vals=[data[w,b,p,s,k,l] for s in (1,2) for k in range(1,9)]
   # ratio = lane / baseline; phase 0 supplier, phase 1 complete route, phase 2 noise.
   r=[data[w,b,p,s,k,l][0]/data[w,b,p,s,k,0][0] for s in (1,2) for k in range(1,9)]
   rng=random.Random(20261229);boot=sorted(st.median(rng.choices(r[:8],k=8)+rng.choices(r[8:],k=8)) for _ in range(4000))
   c.writerow([w,b,p,l,*map(st.median,zip(*vals)),st.median(r),boot[100],boot[3899],st.median(r[:8]),st.median(r[8:])])
with (d/"metadata.csv").open("w") as f:
 c=csv.writer(f,lineterminator="\n");c.writerow(["session","workload","bounded","lane","logical_capacity_bytes","unique_capacity_bytes","slot_arrays","stack_arrays","visits"]);c.writerows(meta)
print(f"validated {len(data)} timings and {len(meta)} metadata rows")
# Sharing is a separate candidate; compare directly with plain in each
# paired block rather than dividing independently summarized medians.
with (d/"sharing-summary.csv").open("w") as f:
 c=csv.writer(f,lineterminator="\n")
 c.writerow(["workload","bounded","phase","sharing_over_plain","lo95","hi95","session1","session2"])
 for w,b,p in cases:
  if p==2:continue
  r=[data[w,b,p,s,k,2][0]/data[w,b,p,s,k,1][0] for s in (1,2) for k in range(1,9)]
  rng=random.Random(20261230);boot=sorted(st.median(rng.choices(r[:8],k=8)+rng.choices(r[8:],k=8)) for _ in range(4000))
  c.writerow([w,b,p,st.median(r),boot[100],boot[3899],st.median(r[:8]),st.median(r[8:])])

#!/usr/bin/env python3
from pathlib import Path
import csv,statistics as s,sys,random,collections
root=Path(sys.argv[1]);focus=len(sys.argv)>2 and sys.argv[2]=='focus'
prefix='focus' if focus else 'timing'
rows={}
static={}
for p in sorted(root.glob(prefix+'-session-*.txt')):
    for line in p.read_text().splitlines():
        if line.startswith('STATIC,'):
            _,session,shape,pcs,heads,cap=line.split(',')
            assert (shape,int(session)) not in static
            static[shape,int(session)]=(int(pcs),int(heads),int(cap))
        if not line.startswith('ROW,'):continue
        _,ss,phase,shape,n,block,pos,lane,N,ns,by,al=line.split(',')
        key=(phase,shape,int(n),int(ss),int(block))
        d=rows.setdefault(key,{})
        assert lane not in d
        d[lane]=(float(ns),int(by),int(al),int(pos),int(N))
assert len(static)==14
for shape,ss in static:assert static[shape,ss]==static[shape,3-ss]
assert len(rows)==(20*2*9 if focus else 49*2*5),len(rows)
data=collections.defaultdict(list)
for (phase,shape,n,ss,b),d in rows.items():
    assert set(d)=={'reference','direct','noise','canonical'}
    assert sorted(a[3] for a in d.values())==[0,1,2,3]
    assert all(a[0]>0 and a[4]>0 for a in d.values())
    if b:data[phase,shape,n].append((ss,b,d))
rng=random.Random(14)
def ci(r,ss):
    groups=[[x for x,t in zip(r,ss) if t==k] for k in (1,2)]
    boot=sorted(s.median([rng.choice(g) for g in groups for _ in g]) for _ in range(2500))
    return boot[62],boot[2437]
with (root/(prefix+'-summary.csv')).open('w',newline='') as out:
    w=csv.writer(out)
    w.writerow(['phase','shape','n','original_pcs','scratch_temps','record_capacity_bytes','reference_ns','direct_ns','canonical_ns','ratio','lo95','hi95','sess1','sess2','wins','pairs','noise_ratio','noise_to_direct_ratio','noise_to_direct_wins','canonical_to_direct','reference_bytes','direct_bytes','reference_allocs','direct_allocs'])
    for (phase,shape,n),pairs in sorted(data.items()):
        target=16 if focus else 8
        assert len(pairs)==target,(phase,shape,n,len(pairs))
        ss=[a for a,_,_ in pairs]
        for sess in (1,2):
            ps=[d for a,_,d in pairs if a==sess]
            assert len(ps)==target//2
            for lane in ps[0]:assert sorted(d[lane][3] for d in ps)==sorted([0,1,2,3]*(target//8))
        g=[d['reference'] for _,_,d in pairs]
        b=[d['direct'] for _,_,d in pairs]
        z=[d['noise'] for _,_,d in pairs]
        c=[d['canonical'] for _,_,d in pairs]
        ratio=[a[0]/q[0] for a,q in zip(g,b)]
        noise=[a[0]/q[0] for a,q in zip(g,z)]
        directnoise=[a[0]/q[0] for a,q in zip(z,b)]
        sessionmed=[s.median(x for x,t in zip(ratio,ss) if t==i) for i in (1,2)]
        can=[a[0]/q[0] for a,q in zip(c,b)]
        w.writerow([phase,shape,n,*static[shape,1],s.median(a[0] for a in g),s.median(a[0] for a in b),s.median(a[0] for a in c),s.median(ratio),*ci(ratio,ss),*sessionmed,sum(x>1 for x in ratio),len(ratio),s.median(noise),s.median(directnoise),sum(x>1 for x in directnoise),s.median(can),s.median(a[1] for a in g),s.median(a[1] for a in b),s.median(a[2] for a in g),s.median(a[2] for a in b)])
print(prefix,'RAW',4*len(rows),'RETAINED',sum(4*len(ps) for ps in data.values()),'CELLS',len(data))
# Trace-free forced-GC retained heap, 128 held independently prepared plans.
# Signed delta retained: don't truncate GC noise.
if not focus:
    mem=collections.defaultdict(list)
    for line in (root/'memory.txt').read_text().splitlines():
        if not line.startswith('MEM,'):continue
        _,sh,tr,lane,by,obj,cap=line.split(',')
        mem[sh,int(lane)].append((int(tr),int(by)/128,int(obj)/128,int(cap)))
    assert len(mem)==14 and all(sorted(a[0] for a in v)==[0,1,2] for v in mem.values())
    with (root/'memory-summary.csv').open('w',newline='') as f:
        w=csv.writer(f)
        w.writerow(['shape','reference_heap_bytes','direct_heap_bytes','ratio_direct_over_reference','reference_heap_objects','direct_heap_objects','direct_record_capacity_bytes'])
        for sh in sorted({a[0] for a in mem}):
            g,b=mem[sh,0],mem[sh,1]
            x,y=s.median(a[1] for a in g),s.median(a[1] for a in b)
            w.writerow([sh,x,y,y/x,s.median(a[2] for a in g),s.median(a[2] for a in b),s.median(a[3] for a in b)])
    print('MEMORY',sum(map(len,mem.values())),'OBSERVATIONS')

if not focus:
    prod=collections.defaultdict(dict)
    for p in sorted(root.glob("produce-session-*.txt")):
        for line in p.read_text().splitlines():
            if not line.startswith("PRODUCE,"):continue
            _,ss,shape,block,pos,lane,n,ns,by,al=line.split(",")
            prod[shape,int(ss),int(block)][lane]=(float(ns),int(by),int(al),int(pos),int(n))
    assert len(prod)==7*2*7
    with (root/"producer-summary.csv").open("w",newline="") as f:
        w=csv.writer(f);w.writerow(["shape","reference_ns","direct_ns","ratio","noise_to_direct","sess1","sess2","wins","pairs","reference_bytes","direct_bytes","reference_allocs","direct_allocs"])
        for sh in sorted({a[0] for a in prod}):
            ps=[]
            for k,d in sorted(prod.items()):
                if k[0]!=sh:continue
                assert set(d)=={"reference","direct","noise"} and sorted(x[3] for x in d.values())==[0,1,2]
                if k[2]>0:ps.append((k[1],d))
            assert len(ps)==12
            a=[d["reference"] for _,d in ps];b=[d["direct"] for _,d in ps];z=[d["noise"] for _,d in ps]
            r=[x[0]/y[0] for x,y in zip(a,b)]
            w.writerow([sh,s.median(x[0] for x in a),s.median(y[0] for y in b),s.median(r),s.median(x[0]/y[0] for x,y in zip(z,b)),*[s.median(v for v,p in zip(r,ps) if p[0]==k) for k in (1,2)],sum(v>1 for v in r),len(ps),s.median(x[1] for x in a),s.median(x[1] for x in b),s.median(x[2] for x in a),s.median(x[2] for x in b)])
    print("PRODUCER",3*len(prod),"RAW",3*7*2*6,"RETAINED")

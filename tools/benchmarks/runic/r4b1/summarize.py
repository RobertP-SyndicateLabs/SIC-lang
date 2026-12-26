#!/usr/bin/env python3
"""Recompute fixed-work paired timings and sampled flat CPU categories.

Pprof leaf locations include inline frames; attribute only the first, innermost
frame (never sum cumulative stacks). Categories are descriptive source groups,
not causal component measurements. Retain exact leaf rows for alternate grouping.
"""
import collections as co
import csv, gzip, io, pathlib, re, statistics as st, sys, tarfile
root=pathlib.Path(sys.argv[1]); source=pathlib.Path(sys.argv[2])
lanes=("generic","blocks","singleton","noise")
cases={("counter","prepared",10000),("nested","prepared",10000),("local","prepared",10000),("wide","prepared",10000),("counter","fresh",0),("nested","fresh",0)}
def write(fn, fields, rows):
    with (root/fn).open('w',newline='') as f:
        w=csv.writer(f,lineterminator='\n');w.writerow(fields);w.writerows(rows)
def med(x):return st.median(x)
paired={}
for sess in (1,2):
    for line in (root/f'timing-session-{sess}.txt').read_text().splitlines():
        if not line.startswith("TIMING,"):continue
        _,se,shape,phase,n,rd,pos,lane,reps,ns,by,al=line.split(',')
        k=(shape,phase,int(n),int(se),int(rd))
        assert k[:3] in cases and int(se)==sess
        q=paired.setdefault(k,{})
        assert lane not in q
        q[lane]=(int(pos),int(reps),int(ns),int(by),int(al))
assert len(paired)==6*2*9
data=co.defaultdict(list)
for (shape,phase,n,se,rd),q in paired.items():
    assert set(q)==set(lanes) and len({x[1] for x in q.values()})==1
    for lane,x in q.items():
        k=lanes.index(lane) if se==1 else 3-lanes.index(lane)
        assert x[0]==(k-rd-se)%4 and x[2]>0
    if rd:data[shape,phase,n].append((se,q))
timing=[]
for key,ps in sorted(data.items()):
    assert len(ps)==16
    row=[*key,len(ps)]
    for lane in lanes:
        row.extend(med([q[lane][i]/q[lane][1] for _,q in ps]) for i in (2,3,4))
    for x,y in (("generic","blocks"),("noise","blocks"),("generic","singleton"),("noise","singleton"),("singleton","blocks"),("generic","noise")):
        r=[q[x][2]/q[y][2] for _,q in ps]
        row += [med(r),sum(x>1 for x in r),*[med(x for x,(se,_) in zip(r,ps) if se==sess) for sess in (1,2)]]
    timing.append(row)
fields=["shape","phase","n","pairs"]+[f"{l}_{field}" for l in lanes for field in ("ns","bytes","allocs")]
for x,y in (("generic","blocks"),("noise","blocks"),("generic","singleton"),("noise","singleton"),("singleton","blocks"),("generic","noise")):
    fields += [f'{x}_over_{y}'+suffix for suffix in ("","_wins","_session1","_session2")]
write("timing-summary.csv",fields,timing)
print("TIMING",4*len(paired),"retained",sum(4*len(x) for x in data.values()))

# Raw pprof text is archived alongside original protobufs. Normalization uses
# observed completed invocations; profile samples measured total leaf CPU time.
prof={}
oracle={}
for sess in (1,2):
    for ln in (root/f'profile-session-{sess}.txt').read_text().splitlines():
        if ln.startswith("PROFILE,"):
            _,se,sh,ph,n,lane,reps,elapsed=ln.split(',')
            k=(int(se),sh,ph,lane);assert k not in prof and int(se)==sess
            prof[k]=(int(n),int(reps),int(elapsed))
        if ln.startswith("ORACLE,"):
            _,sh,ph,n,steps,polls,result=ln.split(',')
            k=(sh,ph,int(n));v=(int(steps),int(polls),result)
            assert oracle.setdefault(k,v)==v
assert len(prof)==48 and set(oracle)==cases
profile_rows=[]; leaf_rows=[]; cat_rows=[]; category_data={}
# Exact source lines for evaluator classifications.
source_lines={x.name:x.read_text().splitlines() for x in source.glob("*.go")}
def classify(fn,filename,lineno):
    leaf=filename.rsplit('/',1)[-1]
    if leaf in ("r4b_evaluator.go","runic_preview_evaluator.go") and ("executePC" in fn or "executeR4b" in fn):
        a=source_lines[leaf][lineno-1].strip() if 0<lineno<=len(source_lines[leaf]) else ""
        if "func " in a and "pop" in a:
            return "evaluator_operand_movement"
        if "switch p.r4bHeads" in a or "switch op.Kind" in a or "for pc :=" in a or "op := p.stream.Code" in a:
            return "evaluator_fetch_dispatch"
        if "span := p.stream.Spans" in a:
            return "evaluator_provenance"
        if "e.charge(" in a or "e.check" in a or "e.lifetime.err()" in a or "e.fail(" in a:
            return "evaluator_governance_callsite"
        if any(x in a for x in ("left.add(","left.sub(","left.mul(","left.cmp(",".neg()","integerResult(")):
            return "evaluator_arithmetic_callsite"
        if any(x in a for x in ("stack", "slots", "pop()","append(","readSigilBinding")):
            return "evaluator_operand_movement"
        return "evaluator_other"
    if any(x in fn for x in ("checkLifetime","checkObservationPublication","checkValueObservationPublication","executionLifetime).err","executionLifetime.err","canonicalExecutor).charge","executionStepLimit")):
        return "governance_helper"
    if "r2Slot)." in fn:
        return "slot_helper"
    if any(x in fn for x in ("sicInteger).","sicInteger.","integerResult","math/big.","math/bits.")):
        return "exact_numeric_helper"
    if fn.startswith(("runtime.","internal/runtime/")) or fn=="gcWriteBarrier":
        return "runtime"
    if fn.startswith("context."):
        return "context_helper"
    if fn.startswith("github.com/RobertP-SyndicateLabs/SIC-lang/"):
        return "other_sic"
    return "other_or_unknown"
def parse_raw(text):
    a=text.split("Samples:\n",1)[1]
    s,loc=a.split("\nLocations\n",1)
    loc=loc.split("\nMappings\n",1)[0]
    assert "cpu/nanoseconds" in s.splitlines()[0],s[:300]
    locs={}
    for l in loc.splitlines():
        m=re.match(r'^\s*(\d+):\s+0x[0-9a-fA-F]+\s+(?:M=\d+\s+)?(?:\[F\]\s+)?(.*)$',l)
        if not m:continue
        idx=int(m[1]);rest=m[2]
        z=re.match(r'^(\S+)\s+(.*):(\d+):(\d+)\s+s=',rest)
        locs[idx]=(z[1],z[2],int(z[3])) if z else ("?","?",0)
    count=ns=0;flat=co.Counter()
    for l in s.splitlines()[1:]:
        m=re.match(r'^\s*(\d+)\s+(\d+):\s*(\d+)(?:\s|$)',l)
        if not m:continue
        n,dt,idx=map(int,m.groups());assert idx in locs,(idx,l)
        count+=n;ns+=dt;flat[locs[idx]]+=dt
    assert count>0 and ns>0 and sum(flat.values())==ns,(count,ns,loc[:100])
    return count,ns,flat
for sess in (1,2):
    original=root/f'profiles-{sess}.tar.gz'
    data=original.read_bytes() if original.exists() else b''.join(p.read_bytes() for p in sorted(root.glob(f'profiles-{sess}.tar.gz.part-*')))
    with tarfile.open(fileobj=io.BytesIO(data),mode='r:gz') as archive:
        for member in archive.getmembers():
            if not member.name.startswith("raw/"): continue
            t=pathlib.PurePosixPath(member.name).stem
            se,sh,ph,lane=t.split('-');k=(int(se),sh,ph,lane)
            n,reps,elapsed=prof.pop(k)
            count,total,flat=parse_raw(archive.extractfile(member).read().decode())
            steps,polls,_=oracle[sh,ph,n]
            profile_rows.append([*k,n,reps,steps,polls,count,total,total/reps,elapsed,elapsed/reps,total/elapsed])
            cats=co.Counter()
            for (fn,fnm,ln),ns in sorted(flat.items()):
                cat=classify(fn,fnm,ln)
                leaf_rows.append([*k,n,reps,cat,fn,fnm.rsplit('/',1)[-1],ln,ns,ns/reps])
                cats[cat]+=ns
            category_data[k]=(cats,reps,total)
            for cat,ns in sorted(cats.items()):
                cat_rows.append([*k,n,reps,cat,ns,ns/reps,ns/total])
assert not prof
write("profile-summary.csv","session shape phase lane n completed charges_per_invocation polls_per_invocation samples sampled_cpu_ns cpu_ns_per_invocation wall_ns wall_ns_per_invocation sampled_cpu_over_wall".split(), sorted(profile_rows))
write("profile-flat-lines.csv","session shape phase lane n completed category function file line flat_cpu_ns flat_cpu_ns_per_invocation".split(),sorted(leaf_rows))
p=root/"profile-flat-lines.csv"
(root/"profile-flat-lines.csv.gz").write_bytes(gzip.compress(p.read_bytes(),mtime=0))
p.unlink()
write("profile-categories.csv","session shape phase lane n completed category flat_cpu_ns flat_cpu_ns_per_invocation share".split(),sorted(cat_rows))
allcats=sorted({c for cats,_,_ in category_data.values() for c in cats})
agg=[]
for sh,ph,n in sorted(cases):
    for lane in lanes:
        for cat in allcats+["TOTAL"]:
            v=[]
            for sess in (1,2):
                c,r,t=category_data[sess,sh,ph,lane]
                v.append((c[cat] if cat!="TOTAL" else t)/r)
            agg.append([sh,ph,n,lane,cat,*v,med(v)])
write("profile-categories-summary.csv","shape phase n lane category session1_ns_per_invocation session2_ns_per_invocation median_ns_per_invocation".split(),agg)
print("PROFILES",len(profile_rows),"sampled CPU leaves",len(leaf_rows),"total sampled ms",sum(r[9] for r in profile_rows)/1e6)

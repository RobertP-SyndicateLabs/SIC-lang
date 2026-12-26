#!/usr/bin/env python3
import csv, pathlib, statistics as st, sys
root=pathlib.Path(sys.argv[1])
focus=len(sys.argv)>2 and sys.argv[2]=='focus'
rows={}
coverage={}
for p in sorted(root.glob(('focus' if focus else 'timing')+'-session-*.txt')):
    for line in p.read_text().splitlines():
        if line.startswith('COVERAGE,'):
            _,sess,shape,total,proved=line.split(',')
            cell=(shape,int(sess))
            assert cell not in coverage
            coverage[cell]=(int(total),int(proved))
        if not line.startswith('ROW,'):continue
        _,sess,phase,shape,n,b,pos,lane,it,ns,by,alloc=line.split(',')
        key=(phase,shape,int(n),int(sess),int(b))
        lane_values=rows.setdefault(key,{})
        assert lane not in lane_values
        lane_values[lane]=(float(ns),int(by),int(alloc),int(pos),int(it))
assert len(coverage)==18, len(coverage)
for k,v in coverage.items():assert coverage[k[0],3-k[1]]==v
assert len(rows)==(16*2*7 if focus else 25*2*2*4),len(rows)
data={}
for (phase,shape,n,sess,b),lanes in rows.items():
    assert set(lanes)=={'generic','specialized','noise'}
    assert sorted(v[3] for v in lanes.values())==[0,1,2]
    assert all(v[0]>0 and v[4]>0 for v in lanes.values())
    if b==0:continue
    data.setdefault((phase,shape,n),[]).append((sess,lanes))
def med(x):return st.median(x)
with (root/('focus-summary.csv' if focus else 'summary.csv')).open('w',newline='') as out:
    w=csv.writer(out);w.writerow(['phase','shape','n','proof_static','arithmetic_static','generic_ns','specialized_ns','ratio','session1','session2','wins','pairs','noise_ratio','noise_wins','generic_bytes','specialized_bytes','generic_allocations','specialized_allocations'])
    for (phase,shape,n),pairs in sorted(data.items()):
        assert len(pairs)==(12 if focus else 6)
        g=[r['generic'] for _,r in pairs];c=[r['specialized'] for _,r in pairs];z=[r['noise'] for _,r in pairs]
        ratios=[a[0]/b[0] for a,b in zip(g,c)]
        noise=[a[0]/b[0] for a,b in zip(g,z)]
        rr=[med([x for x,(s,_) in zip(ratios,pairs) if s==session]) for session in [1,2]]
        total,proved=coverage[shape,1]
        w.writerow([phase,shape,n,proved,total,med([v[0] for v in g]),med([v[0] for v in c]),med(ratios),*rr,sum(x>1 for x in ratios),len(ratios),med(noise),sum(x>1 for x in noise),med([v[1] for v in g]),med([v[1] for v in c]),med([v[2] for v in g]),med([v[2] for v in c])])
print('RAW_ROWS',3*len(rows),'RETAINED',sum(3*len(x) for x in data.values()),'CELLS',len(data))

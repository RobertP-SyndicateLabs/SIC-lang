"""Recalculate the owner evidence using paired raw rows, excluding warmups."""
import csv, hashlib, pathlib, re, statistics, collections
root=pathlib.Path(__file__).resolve().parent / 'owner-evidence'
for line in (root/'SHA256SUMS').read_text().splitlines():
    h,n=line.split('  ',1)
    assert hashlib.sha256((root/n).read_bytes()).hexdigest()==h, n
results=root/'output/results'
stages={}
raw=retained=0
for stage in ('timing','focus','batch'):
    groups=collections.defaultdict(dict)
    guard_count=guard_retained=0
    for session in (1,2):
        f=results/f'{stage}-session-{session}.txt'
        data=f.read_text() if f.exists() else ''.join(p.read_text() for p in sorted(results.glob(f.name+'.part-*')))
        for line in data.splitlines():
            v=line.split(',')
            if v[0]=='GUARD':
                guard_count+=1
                guard_retained+=int(v[2]!= '0')
                continue
            if v[0] not in ('ROW','BATCH'): continue
            if v[0]=='BATCH': v=v[:2]+['batch']+v[2:]
            _,ss,phase,shape,n,block,pos,lane,reps,ns,b,a=v
            assert int(ss)==session and int(reps)>0 and float(ns)>0
            key=(phase,shape,int(n),session,int(block))
            assert lane not in groups[key]
            groups[key][lane]=float(ns)
    lanes={'A','B','C','D','A-noise','C-noise'}
    assert all(set(g)==lanes for g in groups.values())
    kept={k:g for k,g in groups.items() if k[-1]!=0}
    raw+=len(groups)*6+guard_count
    retained+=len(kept)*6+guard_retained
    print(stage, 'raw',len(groups)*6+guard_count,'retained',len(kept)*6+guard_retained)
    stages[stage]=kept
assert (raw,retained)==(8900,7624)
focus=stages['focus']
eligible=lambda k: k[1] in {'counter','dense','nested'}
def compare(group, label):
    pairs=list(group)
    print(label, f'{sum(g["C"]>g["D"] for g in pairs)}/{len(pairs)} wins vs C',
          f'{sum(g["C-noise"]>g["D"] for g in pairs)}/{len(pairs)} wins vs C-noise',
          f'{sum(g["D"]<min(g[x] for x in ["A","B","C"]) for g in pairs)}/{len(pairs)} fastest A/B/C/D')
    return sum(g['C']>g['D'] for g in pairs), len(pairs)
assert compare((g for k,g in focus.items() if eligible(k) and k[0]=='prepared'),'Eligible focus prepared')==(72,72)
assert compare((g for k,g in focus.items() if eligible(k) and k[0]=='fresh' and k[2]==10000),'Eligible focus fresh 10k')==(36,36)
assert compare((g for k,g in focus.items() if eligible(k) and k[0]=='fresh' and k[2]==512),'Eligible focus fresh 512')==(0,36)
assert compare((g for k,g in stages['batch'].items() if k[2] in (16,64)),'Actual reuse 16/64')==(71,72)
for phase in ('prepare','prepared','fresh'):
    cell=collections.defaultdict(list)
    for k,g in focus.items():
        if k[0]==phase:cell[k[:3]].append(g)
    vals=[statistics.median([g['C']/g['D'] for g in ps]) for ps in cell.values()]
    print(phase,'median cell ratio C/D',round(statistics.median(vals),6))
mem=list(csv.DictReader((results/'memory.csv').open()))
assert len(mem)==48
for shape in sorted({r['shape'] for r in mem}):
    def median(lane):
        return statistics.median(float(r['heap_bytes']) for r in mem if r['shape']==shape and r['lane']==lane)
    print(shape, 'D-A retained bytes',median('D')-median('A'))
    assert abs(median('D')-median('A')-272)<1e-6
print('PASS: public evidence hashes and independent raw-row checks')

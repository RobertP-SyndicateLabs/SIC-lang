import json, random, re, statistics, subprocess
r=random.Random(1047346)
rows=[]
raw=[]
for trial in range(11):
    for v in r.sample(['base','num'],2):
        p=subprocess.run([f'./decode-bench-{v}','-test.run=^$','-test.bench=^BenchmarkNumericDecoder$','-test.benchtime=220ms','-test.benchmem','-test.cpu=1'],capture_output=True,text=True,check=True,timeout=15)
        raw.append(dict(run=trial,variant=v,stdout=p.stdout))
        matched=re.findall(r'^BenchmarkNumericDecoder/(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',p.stdout,re.M)
        assert len(matched)==3,p.stdout
        for case,ns,bytes_,allocs in matched:
            rows.append(dict(run=trial,variant=v,case=case,ns=float(ns),bytes=int(bytes_),allocs=int(allocs)))
for case in sorted({row['case'] for row in rows}):
    print(case)
    for k in ['ns','bytes','allocs']:
        a,b=([row[k] for row in rows if row['case']==case and row['variant']==v] for v in ['base','num'])
        delta=100*statistics.median(y/x-1 for x,y in zip(a,b))
        print(f' {k}: {statistics.median(a):.0f} -> {statistics.median(b):.0f}, paired {delta:+.2f}%, {sum(y<x for x,y in zip(a,b))}/11 wins')
open('numeric-decoder-raw.json','w').write(json.dumps(dict(rows=rows,raw=raw),indent=1))

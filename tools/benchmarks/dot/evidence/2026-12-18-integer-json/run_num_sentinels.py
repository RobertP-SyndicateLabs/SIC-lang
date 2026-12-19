import json, random, statistics, subprocess, time
from pathlib import Path
cases=['checksum-25000','decision-25000','exact-12000','governed-12000','json-8000']
r=random.Random(27486)
data=[]
for i in range(-2, 25):
    for c in r.sample(cases,len(cases)):
        prior=None
        for label in r.sample(['base','num'],2):
            t=time.perf_counter_ns()
            p=subprocess.run([f'./sic-{label}','run',f'sentinels/cases/{c}.sic'],capture_output=True,timeout=10)
            elapsed=time.perf_counter_ns()-t
            assert p.returncode==0,(c,label,p)
            outcome=p.stdout,p.stderr
            assert prior is None or outcome==prior,(c,label,p)
            prior=outcome
            if i>=0:
                data.append(dict(round=i,case=c,variant=label,ns=elapsed))
Path('num-sentinels.json').write_text(json.dumps(data,indent=1))
for c in cases:
    b,n=([x['ns']/1e6 for x in data if x['case']==c and x['variant']==l] for l in ['base','num'])
    delta=100*statistics.median(y/x-1 for x,y in zip(b,n))
    print(f'{c}: {statistics.median(b):.3f} -> {statistics.median(n):.3f} ms, paired {delta:+.2f}%, {sum(y<x for x,y in zip(b,n))}/25 candidate wins')

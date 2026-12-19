import json,random,statistics as s,subprocess,sys,time
from pathlib import Path
r=random.Random(834108)
cases=(((128,False),12003),((768,True),12003),((3072,False),12003),((48,False),12003),((128,False),0))
root=Path("fixtures")
root.mkdir(exist_ok=True)
template=Path("wide_policy.sic.in").read_text()
want={}
timed=[]
for (bits, negative),n in cases:
    base=(1<<(bits-1))+23
    if negative: base=-base
    delta=(1<<(bits-4))+13
    key=f"{bits}{'-neg' if negative else ''}-{n}"
    (root/f"{key}.json").write_text(json.dumps(dict(Base=str(base),Credit=str(delta),Iterations=n))+"\n")
    if base < 0: base_literal="-"+str(-base)
    else: base_literal=str(base)
    (root/f"{key}.sic").write_text(template.replace("@BASE@",base_literal).replace("@CREDIT@",str(delta)).replace("@COUNT@",str(n)))
    q, remainder=divmod(n,4)
    want[key]=f"{base+remainder*delta}\n{q}\n"
    if n and bits>48: timed.append(key)

def cmd(tag,key,warm=False):
    suffix="sic" if tag.startswith("SIC") else "json"
    variant=tag.split("-")[-1]
    p=str(root/f"{key}.{suffix}")
    if tag=="Python":
        a=[sys.executable,"ledger.py",p]
    elif tag=="Go":
        a=["./ledger-go",p]
    elif warm:
        a=[f"./wide-warm-{variant}",p]
    else:
        a=[f"./sic-{variant}","run",p]
    return a+([want[key],"5"] if warm else [])

labels=["SIC-base","SIC-opt","Go","Python"]
for key in want:
    for tag in labels:
        p=subprocess.run(cmd(tag,key),capture_output=True,timeout=20)
        assert (p.returncode,p.stdout,p.stderr)==(0,want[key].encode(),b""),(tag,key,p)
print("Five cases equal the independent four-step cycle oracle in all four versions.",flush=True)

fresh=[]
for turn in range(-2,21):
    for key in r.sample(timed,len(timed)):
        for tag in r.sample(labels,len(labels)):
            t=time.perf_counter_ns()
            p=subprocess.run(cmd(tag,key),capture_output=True,timeout=20)
            ns=time.perf_counter_ns()-t
            assert (p.returncode,p.stdout,p.stderr)==(0,want[key].encode(),b""),(tag,key,p)
            if turn>=0: fresh.append(dict(case=key,runtime=tag,block=turn,ns=ns))
warm=[]
for block in range(7):
    jobs=[(key,tag) for key in timed for tag in labels]
    r.shuffle(jobs)
    for key,tag in jobs:
        p=subprocess.run(cmd(tag,key,True),capture_output=True,check=True,timeout=20)
        a=json.loads(p.stdout)
        assert len(a)==5
        warm.extend(dict(case=key,runtime=tag,block=block,ns=ns) for ns in a)
for mode,rows in [("fresh",fresh),("resident",warm)]:
    Path(f"wide-{mode}.json").write_text(json.dumps(rows,indent=1))
    for key in timed:
        d=[x for x in rows if x["case"]==key]
        m=lambda tag,i: s.median(row["ns"] / 1e6 for row in d if row["runtime"]==tag and (i is None or row["block"]==i))
        paired=[100*(m("SIC-opt",i)/m("SIC-base",i)-1) for i in sorted({x["block"] for x in d})]
        print(mode,key,"; ".join(f'{tag}: {m(tag,None):.3f} ms' for tag in labels),
          f'paired {s.median(paired):+.2f}%, {sum(z<0 for z in paired)}/{len(paired)} candidate wins')

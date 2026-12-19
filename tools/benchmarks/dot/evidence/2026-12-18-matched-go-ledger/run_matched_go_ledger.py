import argparse,json,os,random,statistics,subprocess,sys,time
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path

def ledger(case):
    i,count=case
    base=(1<<3071)+23+i
    if i%2: base=-base
    delta=(1<<3068)+13
    limit,cycle=base+3*delta,4*delta
    balance=base
    corrections=0
    for _ in range(count):
        balance+=delta
        if balance>limit:
            balance-=cycle
            corrections+=1
    return f"{balance}\n{corrections}\n"

def witness(i,count):
    base=(1<<3071)+23+i
    if i%2: base=-base
    delta=(1<<3068)+13
    return f"{base+(count%4)*delta}\n{count//4}\n"

def python_lane(n,workers,samples):
    args=[(i,12003) for i in range(n)]
    expected=[witness(i,12003) for i in range(n)]
    # Keep the pool resident; pool startup is not measured. Other lanes
    # schedule via in-process workers but use the same number of cores.
    pool=ProcessPoolExecutor(max_workers=workers) if workers>1 else None
    try:
        results=[]
        for i in range(-1,samples):
            before=time.perf_counter_ns()
            got=list(pool.map(ledger,args,chunksize=max(1,n//workers))) if pool else list(map(ledger,args))
            elapsed=time.perf_counter_ns()-before
            assert got==expected
            if i>=0: results.append(elapsed)
        return results
    finally:
        if pool: pool.shutdown()

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--python",nargs=3,type=int)
    p.add_argument("--blocks",type=int,default=7)
    p.add_argument("--exe",default="./probe")
    a=p.parse_args()
    if a.python:
        print(json.dumps(python_lane(*a.python)))
        return
    r=random.Random(7168204)
    cases=((1,1),(64,1),(64,4))
    modes=("typed-live","precheck-live","go-checked","go-reserved","go","python")
    out=[]
    for block in range(a.blocks):
        jobs=[(n,w,mode) for n,w in cases for mode in modes]
        r.shuffle(jobs)
        for n,w,mode in jobs:
            if mode=="python":
                child=subprocess.run([sys.executable,__file__,"--python",str(n),str(w),"2"],
                                     capture_output=True,text=True,check=True,timeout=30)
                values=json.loads(child.stdout)
            else:
                env=os.environ|{"SIC_TANDEM_MODE":mode,"SIC_TANDEM_COUNT":str(n),
                                "SIC_TANDEM_WORKERS":str(w),"SIC_TANDEM_SAMPLES":"2"}
                child=subprocess.run([a.exe,"-test.run=^TestDotTandemTimingLane$","-test.count=1"],
                                     env=env,capture_output=True,text=True,check=True,timeout=35)
                line=next(x for x in child.stdout.splitlines() if x.startswith("TIMED="))
                values=json.loads(line[6:])
            assert len(values)==2
            out.extend(dict(case=n,workers=w,mode=mode,block=block,ns=value) for value in values)
            print(f"block {block} n={n} workers={w} {mode} done",flush=True,file=sys.stderr)
    Path("matched-go-ledger-raw.json").write_text(json.dumps(out,indent=1))
    for n,w in cases:
        a=[x for x in out if x["case"]==n and x["workers"]==w]
        print(n,w,"; ".join(f'{mode}: {statistics.median(x["ns"]/1e6 for x in a if x["mode"]==mode):.3f} ms' for mode in modes))
        for mode, baseline in (("precheck-live","typed-live"),("go-reserved","precheck-live"),("go-checked","typed-live"),("go-reserved","go")):
            def m(k,block):
                return statistics.median(x["ns"] for x in a if x["mode"]==k and x["block"]==block)
            d=[100*(m(mode,block)/m(baseline,block)-1) for block in range(len(set(x["block"] for x in a)))]
            print(f"  {mode} vs {baseline} median paired {statistics.median(d):+.2f}%, wins {sum(v<0 for v in d)}/{len(d)}")
if __name__=="__main__":
    main()

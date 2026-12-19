import argparse
from concurrent.futures import ProcessPoolExecutor
import json
import os
from pathlib import Path
import random
import statistics
import subprocess
import sys
import time

ROUNDS = 1024
CELLS = ((0, 4, 1, 6), (0, 5, 1, 7), (2, 4, 3, 6), (2, 5, 3, 7))

def initial(i, bits):
    return [(-1 if (i+k)%3==1 else 1)*((1<<bits)-(1009+i*37+k*53)) for k in range(8)]

def witness(i, bits):
    z = initial(i, bits)
    triangle = ROUNDS*(ROUNDS-1)//2
    totals = [v*ROUNDS for v in z[:4]]
    totals[0] += triangle
    totals[3] -= triangle
    return "".join(f"{totals[a]*z[b]+totals[c]*z[d]}\n" for a,b,c,d in CELLS)

def multiply(case):
    z = initial(*case)
    r=s=t=w=0
    a,b,c,d,e,f,g,h = z
    for _ in range(ROUNDS):
        r += a*e + b*g
        s += a*f + b*h
        t += c*e + d*g
        w += c*f + d*h
        a += 1
        d -= 1
    return f"{r}\n{s}\n{t}\n{w}\n"

def python_lane(bits, n, workers, samples):
    tasks = [(i,bits) for i in range(n)]
    expected = [witness(*task) for task in tasks]
    pool = ProcessPoolExecutor(max_workers=workers) if workers>1 else None
    values = []
    try:
        for i in range(-1,samples):
            start = time.perf_counter_ns()
            got = list(pool.map(multiply,tasks,chunksize=max(1,n//workers))) if pool else list(map(multiply,tasks))
            elapsed = time.perf_counter_ns()-start
            assert got==expected
            if i>=0:
                values.append(elapsed)
    finally:
        if pool:
            pool.shutdown()
    return values

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--python",nargs=4,type=int)
    p.add_argument("--blocks",type=int,default=9)
    p.add_argument("--exe",default="./probe")
    a=p.parse_args()
    if a.python:
        print(json.dumps(python_lane(*a.python)))
        return
    modes=("reserved","compact","prefix","go","python")
    cases=[(bits,n,w) for bits in (128,1024) for n,w in ((1,1),(32,4))]
    rows=[]
    rng=random.Random(2509239)
    for block in range(a.blocks):
        jobs=[(*case,mode) for case in cases for mode in modes]
        rng.shuffle(jobs)
        for bits,n,w,mode in jobs:
            if mode=="python":
                child=subprocess.run([sys.executable,__file__,"--python",str(bits),str(n),str(w),"2"],
                    check=True,text=True,capture_output=True,timeout=45)
                values=json.loads(child.stdout)
            else:
                env=os.environ|{"SIC_MATRIX_MODE":mode,"SIC_MATRIX_BITS":str(bits),"SIC_MATRIX_COUNT":str(n),
                    "SIC_MATRIX_WORKERS":str(w),"SIC_MATRIX_SAMPLES":"2"}
                child=subprocess.run([a.exe,"-test.run=^TestDotMatrixTiming$","-test.count=1"],env=env,
                    check=True,text=True,capture_output=True,timeout=45)
                values=json.loads(next(x[6:] for x in child.stdout.splitlines() if x.startswith("TIMED=")))
            assert len(values)==2
            rows.extend(dict(bits=bits,n=n,workers=w,mode=mode,block=block,ns=v) for v in values)
            print(f"block {block} bits={bits} n={n} w={w} {mode}",file=sys.stderr,flush=True)
    Path("matrix-raw.json").write_text(json.dumps(rows,indent=1))
    for bits,n,w in cases:
        vals=[x for x in rows if (x["bits"],x["n"],x["workers"])==(bits,n,w)]
        def median(mode, block=None):
            return statistics.median(x["ns"] for x in vals if x["mode"]==mode and (block is None or x["block"]==block))
        print(bits,n,w,"; ".join(f"{mode}: {median(mode)/1e6:.3f} ms" for mode in modes))
        for mode,baseline in (("compact","reserved"),("prefix","reserved"),("prefix","python"),("prefix","go")):
            d=[100*(median(mode,block)/median(baseline,block)-1) for block in range(a.blocks)]
            print(f"  {mode} vs {baseline}: {statistics.median(d):+.2f}% paired, wins {sum(v<0 for v in d)}/{len(d)}")
if __name__=="__main__":
    main()

import json,sys,time
from pathlib import Path

def run(w):
    base,credit=int(w["Base"]),int(w["Credit"])
    balance,ceiling,cycle=base,base+3*credit,4*credit
    corrections=0
    for _ in range(w["Iterations"]):
        balance+=credit
        if balance>ceiling:
            balance-=cycle
            corrections+=1
    return f"{balance}\n{corrections}\n"

w=json.loads(Path(sys.argv[1]).read_text())
if len(sys.argv)==2:
    sys.stdout.write(run(w))
else:
    timings=[]
    for i in range(-2,int(sys.argv[3])):
        t=time.perf_counter_ns()
        got=run(w)
        elapsed=time.perf_counter_ns()-t
        assert got==sys.argv[2]
        if i>=0: timings.append(elapsed)
    print(json.dumps(timings))

import json,sys,time
from pathlib import Path
from policy import release
raw=Path(sys.argv[1]).read_text()
expected=sys.argv[2]
samples=int(sys.argv[3])
buf=[]
for i in range(-5,samples):
    start=time.perf_counter_ns()
    value=release(json.loads(raw))
    result=f"{value.numerator}/{value.denominator}\n"
    elapsed=time.perf_counter_ns()-start
    assert result==expected,(result,expected)
    if i>=0:buf.append(elapsed)
print(json.dumps(buf))

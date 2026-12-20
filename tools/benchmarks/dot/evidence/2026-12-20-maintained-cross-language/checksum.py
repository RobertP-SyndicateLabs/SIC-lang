import sys
from time import perf_counter_ns

def checksum(n):
    s=37
    for i in range(n):
        s=(s*17+i)%1000003
    return s

n, rounds = map(int, sys.argv[1:])
if not rounds:
    print(checksum(n))
    sys.exit(0)
import json

values=[]
first=None
for i in range(-30, rounds):
    start=perf_counter_ns()
    got=checksum(n)
    elapsed=perf_counter_ns()-start
    if first is not None and got!=first:
        raise RuntimeError("inconsistent result")
    first=got
    if i>=0:
        values.append(elapsed)
print(json.dumps(dict(output=f"{first}\n",ns=values)))

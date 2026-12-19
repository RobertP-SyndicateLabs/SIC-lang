import re
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

phases=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    m=re.match(r"BenchmarkDotCapacityProfile/(\S+)/(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
    if m:
        name,lane,ns,byt,alloc=m.groups()
        phases[name,lane].append((float(ns),int(byt),int(alloc)))
    m=re.match(r"BenchmarkDotCapacityReuse/(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
    if m:
        lane,ns,byt,alloc=m.groups()
        phases["replay-512",lane].append((float(ns),int(byt),int(alloc)))
assert len(phases)==14 and all(len(v)==7 for v in phases.values())
for (name,lane), rows in phases.items():
    ns,byt,alloc=map(median,zip(*rows))
    print(f"{name:15s} {lane:9s} {ns/1e6:8.3f} ms {byt:9.0f} B/op {alloc:8.0f} allocations/op")

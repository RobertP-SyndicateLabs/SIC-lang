#!/usr/bin/env python3
import re,sys
from pathlib import Path
rows=Path(sys.argv[1]).read_text()
seen={}
for o,n,v,charges,reads in re.findall(r'FRESH4_ROW old=(\d+) new=(\d+) decision="([^"]+)" charges=(\d+) reads=(\d+) parent=C1-R020',rows):
    key=(int(o),int(n)); assert key not in seen
    seen[key]=(v,int(charges),int(reads))
# Independent straight-line arithmetic selector.
# MAIN entry (1), 3 instructions each entry+literal/OBSERVE (6),
# call instruction+argument+WORK entry (3), declaration+OBSERVE (2),
# DISCERN + binary predicate + two operands (4), SAY+literal (2).
cost=1+3*2+3+2+4+2
assert cost==18
expected={(o,n):("STARTING BIG JOB" if n>300000 else "NOT ENOUGH MEMORY",cost,2)
          for o in (100000,300000,500000) for n in (100000,300000,500000)}
assert seen==expected,(seen,expected)
budget={}
for lim,steps,reads,success in re.findall(r'FRESH4_BUDGET limit=(\d+) steps=(\d+) reads=(\d+) success=(true|false)',rows):
    assert int(lim) not in budget
    budget[int(lim)]=(int(steps),int(reads),success=="true")
assert budget=={lim:(lim,1+(lim>=12),lim>=cost) for lim in range(7,19)}
assert "FRESH4_CONCURRENT contenders=32 accepted=1" in rows
print("FRESH4_INDEPENDENT_ORACLE_PASS decisions=9 budget=12 parent_refusals=9 contenders=32 accepted=1")

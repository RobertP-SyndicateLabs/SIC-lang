"""Independently count the fixed monitor prefix by source operations.
This validates archived normalized test evidence, not the general language."""
import re,sys,pathlib
s=pathlib.Path(sys.argv[1]).read_text()
steps=1
readpoints=[]; eventpoints=[]; generationpoints=[0]
steps+=1+1
steps+=1+1;readpoints.append(steps)
steps+=1+4;eventpoints.append(steps)
steps+=1+1
steps+=1
for _ in range(3):
    steps+=1+3
    steps+=1+1
    steps+=1+1;generationpoints.append(steps)
    steps+=1
    steps+=1+1;readpoints.append(steps)
    steps+=1+4;eventpoints.append(steps)
    steps+=1+3;steps+=1+1;eventpoints.append(steps)
    steps+=1+3
steps+=1+3
steps+=1+1;eventpoints.append(steps)
assert steps==97
rows=re.findall(r'FRESH7_BUDGET limit=(\d+) steps=(\d+) reads=(\d+) events=(\d+) generations=(\d+) code=(\S+)',s)
assert len(rows)==98 and {int(x[0]) for x in rows}==set(range(98))
for limit,spent,reads,events,generations,code in rows:
    n=int(limit)
    assert int(spent)==n
    assert int(reads)==sum(p<=n for p in readpoints)
    assert int(events)==sum(p<=n for p in eventpoints)
    assert int(generations)==sum(p<=n for p in generationpoints)
    assert code==('success' if n==97 else 'C1-R001')
assert re.findall(r'FRESH7_PAIRS (\d+)',s)==['75']
negative=re.findall(r'FRESH7_STATIC ([a-z-]+) refused',s)
assert len(negative)==len(set(negative))==19
assert re.findall(r'FRESH7_MIXED reads=(\d+) generations=(\d+) steps=(\d+) events=(\d+)',s)==[('2','2','53','5')]
assert re.findall(r'FRESH7_ACTION (\w+) code=(\S+) reads=(\d+) events=(\d+)',s)==[('cancel','C1-R018','2','2'),('expire','C1-R020','2','2')]
assert re.findall(r'FRESH7_LONG reads=(\d+) generations=(\d+) events=(\d+) steps=(\d+)',s)==[('71','71','142','1839')]
assert re.findall(r'FRESH7_CAP reads=(\d+) generations=(\d+) events=(\d+) steps=(\d+)',s)==[('513','513','1024','13321')]
for marker in ('FRESH7_CONCURRENT 32','FRESH7_PROVIDER refused and preserved 3 events','FRESH7_LIVE measured 3 six-second waits, 4 generations, 97 steps, 8 accepted events','FRESH7_CONTEXTUAL','FRESH7_ORDINARY_EXPIRED','FRESH7_ROUTE_REFUSALS','FRESH7_DOMAIN'):
    assert marker in s,marker
print("FRESH7_ORACLE_PASS budget=98 paired=75 preinput=19 mixed=5 action=2 concurrent=32 live=3")

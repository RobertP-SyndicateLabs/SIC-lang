import re,sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
def rows(p):return re.findall(p,s)
assert rows(r'FRESH6_DEMO wait="([^"]+)" reads=(\d+) steps=(\d+) events=(\d+)')==[('0 MILLISECONDS','2','22','3'),('6 SECONDS','2','22','3')]
assert rows(r'FRESH6_LOOP reads=(\d+) generation=(\d+) steps=(\d+) events=(\d+)')==[('5','5','78','6')]
# Independently count MAIN entry, 2-charge acquisition, 5-charge text SAY,
# 2-charge counter establish, loop entry; for each of three iterations:
# guard 4, invocation+WORK+OBSERVE 4, SAY 5, mutation 4. Terminating
# false guard 4, then final renewal 4, decision comparison 4, SAY 2, DONE 2.
steps=1
readpoints=[]; eventpoints=[]
steps+=2;readpoints.append(steps)
steps+=5;eventpoints.append(steps)
steps+=2+1
for _ in range(3):
    steps+=4+4;readpoints.append(steps)
    steps+=5;eventpoints.append(steps)
    steps+=4
steps+=4+4;readpoints.append(steps)
steps+=4+2;eventpoints.append(steps)
steps+=2;eventpoints.append(steps)
assert steps==78
b=rows(r'FRESH6_BUDGET limit=(\d+) steps=(\d+) code=(\S+) reads=(\d+) events=(\d+)')
assert len(b)==79 and {int(x[0]) for x in b}==set(range(79))
for lim,count,code,reads,events in b:
    n=int(lim);assert int(count)==n;assert code==('success' if n==78 else 'C1-R001')
    assert int(reads)==sum(n>=p for p in readpoints)
    assert int(events)==sum(n>=p for p in eventpoints)
d=rows(r'FRESH6_DEP ([a-z-]+) code=(\S+) reads=(\d+) events=(\d+)')
expected={'add-zero':('success','2','3'),'subtract-self':('success','2','3'),'arithmetic-unsafe':('C1-R020','1','1'),'division-unsafe':('C1-R020','1','1'),'old-branch':('C1-R020','1','2'),'prior-reachability-survives':('C1-R020','1','1'),'discarded-binding':('C1-R004','2','2'),'old-binding':('C1-R004','2','2')}
assert len(d)==8 and {x[0]:x[1:] for x in d}==expected
for prefix,n in [('PREINPUT',13),('DIRECT',32),('RUNTIME',15),('INPUT',10)]:
    r=rows(fr'FRESH6_{prefix} ([a-z-]+) refused');assert len(r)==n and len(set(r))==n,(prefix,len(r))
assert rows(r'FRESH6_OWNER contenders=(\d+) winners=(\d+) reads=(\d+)')==[('32','1','3')]
assert rows(r'FRESH6_ACTION ([a-z]+) refused reads=(\d+) events=(\d+)')==[('cancel','2','1'),('expiry','2','1')]
for k in ('REPEAT_DECISION_REFUSED','RETURN_AND_FAILURE','CAP','LOOP_CONTROL','RETIRED_RETURN','TOTAL_BOUND'):assert 'FRESH6_'+k in s
print('FRESH6_ORACLE_PASS demo=2 budget=79 dependency=8 source=13 direct=32 runtime=15 input=10 ownership=32/1 action=2 cap=64')

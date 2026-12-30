#!/usr/bin/env python3
"""Independent finite schedule and numeric decision oracle for archived rows."""
import itertools, re, sys
from pathlib import Path
text = Path(sys.argv[1]).read_text()
def rows(pattern):
    return re.findall(pattern,text)
m=rows(r'FRESH5_MATRIX old=(\d+) new=(\d+) limit=(\d+) decision=(START|REFUSE) reads=(\d+) steps=(\d+) events=(\d+)')
expected={(str(a),str(b),"500","START" if b>500 else "REFUSE","2","22","3") for a,b in itertools.product((100,500,900),repeat=2)}
assert len(m)==9 and set(m)==expected, m
# Independent instruction schedule:
# MAIN entry; establish observed; SAY; establish threshold; AWAIT;
# call enter/argument; WORK enter; establish new; conditional compare;
# branch SAY; continuation SAY. Acquisition and publication thresholds
# are the exact completing charge, not the start of the operation.
b=rows(r'FRESH5_BUDGET budget=(\d+) steps=(\d+) code=(\S+) reads=(\d+) events=(\d+)')
assert len(b)==23
for budget,steps,code,reads,events in b:
    z=int(budget)
    assert int(steps)==z
    assert code==("success" if z==22 else "C1-R001")
    assert int(reads)==sum(z>=x for x in (3,14)), (budget,reads)
    assert int(events)==sum(z>=x for x in (5,20,22)), (budget,events)
assert {int(x[0]) for x in b}==set(range(23))
d=rows(r'FRESH5_DEPENDENCY ([a-z-]+) code=(\S+) reads=(\d+) events=(\d+)')
expected_d={'alias-argument':('admission','1','1'),'direct-argument':('admission','1','1'),'derived-reachability':('admission','1','1'),'converged-control':('admission','1','1'),'effectful-control':('admission','1','2'),'old-publication':('C1-R004','2','2'),'alias-publication':('C1-R004','2','2'),'old-overwrite':('success','2','3'),'ordinary-derived':('success','2','3')}
assert len(d)==9 and {x[0]:x[1:] for x in d}==expected_d
assert rows(r'FRESH5_CONCURRENT contenders=(\d+) winners=(\d+) reads=(\d+)')==[('32','1','2')]
assert len(rows(r'FRESH5_GUARD [a-z-]+ refused'))==12
assert len(rows(r'FRESH5_PREINPUT [a-z-]+ refused'))==6
assert len(rows(r'FRESH5_ACTION [a-z-]+ refused events=1 reads=[12]'))==3
assert 'FRESH5_REAL_TIME' in text and 'FRESH5_BASELINE' in text and 'FRESH5_RETURN' in text and 'FRESH5_SINGLE_USE' in text
print("FRESH5_ORACLE_PASS decisions=9 budget=23 dependency=9 ownership=32/1 guards=12 preinput=6 action=3")

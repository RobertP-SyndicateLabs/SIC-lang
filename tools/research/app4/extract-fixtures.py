#!/usr/bin/env python3
"""Extract machine-readable deterministic fixture rows from real Go test logs."""
import json,re,sys
from pathlib import Path
text=Path(sys.argv[1]).read_text()
needle="APP4_FIXTURE "
rows=[json.loads(line.split(needle,1)[1]) for line in text.splitlines() if needle in line]
expected={"at-threshold","changed-old-only","alternating","changed-first-decision","70-renewals","provider-failure","cancel-before-third-acquisition"}
assert len(rows)==len(expected) and {r["case"] for r in rows}==expected
bycase={r["case"]:r for r in rows}
def payload(case):
    return [(e["generation"],e["text"]) for e in bycase[case]["records"]]
assert payload("at-threshold")[1:] == payload("changed-old-only")[1:]
assert payload("at-threshold")[3:] == payload("changed-first-decision")[3:]
assert bycase["at-threshold"]["steps"] == bycase["changed-old-only"]["steps"] == bycase["changed-first-decision"]["steps"] == 97
print("APP4_PAIRED_HISTORY_PASS initial-only and first-decision-only controls")
for marker in ("APP4_BUDGET_PASS 98 exact logical cutoffs","APP4_FAILURE_PASS","APP4_ACTION_CANCEL_PASS accepted=2 steps=35"):
    assert marker in text, marker
# Independent schedule inferred from the manuscript (not fixture helper constants).
# Main's initial event is after 12 charges; loop instruction adds one.
base=13
sample_steps=[12]
read_steps=[7]
for _ in range(3):
    base+=4+2+5 # guard, AWAIT, summon/argument/WORK/OBSERVE
    read_steps.append(base)
    base+=5; sample_steps.append(base)
    base+=4+2; sample_steps.append(base)
    base+=4
base+=4+2 # final false guard and completion
sample_steps.append(base)
rows_b=re.findall(r"APP4_BUDGET cap=(\d+) steps=(\d+) reads=(\d+) events=(\d+) success=(true|false)",text)
assert len(rows_b)==base+1 and {int(row[0]) for row in rows_b}==set(range(base+1))
for cap,steps,reads,events,success in rows_b:
    cap=int(cap)
    assert int(steps)==cap
    assert int(reads)==sum(cap>=s for s in read_steps)
    assert int(events)==sum(cap>=s for s in sample_steps)
    assert (success=="true")== (cap==base)
print("APP4_INDEPENDENT_BUDGET_ORACLE_PASS",len(rows_b))
Path(sys.argv[2]).write_text(json.dumps(rows,indent=2)+"\n")
print("APP4_FIXTURE_EXTRACTION_PASS",len(rows))

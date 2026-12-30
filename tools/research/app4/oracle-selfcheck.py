#!/usr/bin/env python3
"""Known-good synthetic ledger and planted defects: oracle sensitivity only."""
import copy
import datetime as dt
from oracle import check

base=dt.datetime(2026,1,1,tzinfo=dt.timezone.utc)
def ts(offset):
    return (base+dt.timedelta(seconds=offset)).isoformat().replace("+00:00","Z")
def row(g,text,at,deadline):
    return {"generation":g,"text":text,"accepted":ts(at),"deadline":None if deadline is None else ts(deadline)}
valid=[
    row(1,"initial available KiB: 350000",0,5),
    row(2,"available KiB: 300000",6,11),
    row(2,"RECOMMEND DEFER (SIMULATED)",6,11),
    row(3,"available KiB: 300001",12,17),
    row(3,"RECOMMEND START (SIMULATED)",12,17),
    row(3,"MONITOR COMPLETE",12,None),
]
kw=dict(cycles=2,threshold=300000,wait_seconds=6,expected_values=[350000,300000,300001],completed=True)
check(valid,**kw)
mutations={
    "wrong-equality":lambda r:r[2].update(text="RECOMMEND START (SIMULATED)"),
    "old-reading":lambda r:r[3].update(text="available KiB: 350000"),
    "same-generation":lambda r:r[3].update(generation=2),
    "prior-deadline":lambda r:r[3].update(deadline=ts(11)),
    "changed-decision-deadline":lambda r:r[2].update(deadline=ts(12)),
    "post-expiry-decision":lambda r:r[2].update(accepted=ts(12)),
    "premature-sample":lambda r:r[1].update(accepted=ts(5)),
    "reordered-action":lambda r:r.__setitem__(slice(1,3),reversed(r[1:3])),
    "false-completion":lambda r:r.pop(4),
    "boolean-generation":lambda r:r[0].update(generation=True),
    "float-text-reading":lambda r:r[1].update(text="available KiB: 300000.0"),
    "extra-field":lambda r:r[0].update(hidden=True),
}
for name, change in mutations.items():
    ledger=copy.deepcopy(valid)
    change(ledger)
    try: check(ledger,**kw)
    except (AssertionError,ValueError,TypeError): print("APP4_ORACLE_MUTANT_CAUGHT",name)
    else: raise AssertionError(f"{name} survived")
print("APP4_ORACLE_SELFCHECK_PASS",len(mutations))

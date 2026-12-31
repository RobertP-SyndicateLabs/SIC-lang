#!/usr/bin/env python3
"""Independent finite witness oracle: exact logical cutoffs and historical prefix."""
import gzip, json, pathlib, sys
def rows(path):
    result={}
    text = gzip.open(path,"rt").read() if str(path).endswith(".gz") else pathlib.Path(path).read_text()
    for line in text.splitlines():
        if line.startswith("FRESH8_ROW "):
            r=json.loads(line[11:]); key=(r["variant"],r["mask"],r["limit"])
            assert key not in result
            result[key]=r
    return result
baseline,candidate=map(rows,sys.argv[1:])
assert len(baseline)==792 and len(candidate)==1584
assert all(candidate[k]==r for k,r in baseline.items()), "balanced replay differs"
# Calculate independent milestones from source syntax, not the observed rows.
n=1+2
readpoints=[n+2]; n+=2
eventpoints=[n+5]; n+=5+2+1
generationpoints=[0]
for _ in range(3):
    n+=1+3 # loop guard
    n+=1+1 # wait
    n+=1+1 # invoke and parameter
    generationpoints.append(n)
    n+=1 # enter
    n+=1+1; readpoints.append(n)
    n+=1+4; eventpoints.append(n)
    n+=1+3; n+=1+1; eventpoints.append(n)
    n+=1+3 # increment
n+=1+3 # final guard
n+=1+1;eventpoints.append(n)
assert n==97
for mask in range(8):
    for limit in range(99):
        b=baseline["balanced",mask,limit]
        r=candidate["one-sided",mask,limit]
        wanted=[]
        if limit>=eventpoints[0]:
            wanted.append(dict(g=1,text="free memory (kB): 100000",dependent=True))
        for j in range(3):
            selected=bool(mask&(1<<j))
            if limit>=eventpoints[1+2*j]:
                wanted.append(dict(g=j+2,text=f"free memory (kB): {300000+int(selected)}",dependent=True))
            if selected and limit>=eventpoints[2+2*j]:
                wanted.append(dict(g=j+2,text="START",dependent=True))
        if limit>=eventpoints[-1]: wanted.append(dict(g=4,text="DONE",dependent=False))
        assert (r["steps"],r["reads"],r["generations"],r["code"]) == (min(limit,n),sum(p<=limit for p in readpoints),sum(p<=limit for p in generationpoints),"success" if limit>=n else "C1-R001")
        assert r["events"]==wanted
        assert r["events"]==[e for e in b["events"] if e["text"]!="WAIT"]
# Diagnostic identity, exact position, and message must not change with
# different truth choices in the same one-sided source at any cutoff.
for limit in range(99):
    assert len({candidate["one-sided",mask,limit]["diagnostic"] for mask in range(8)})==1
print("FRESH8_PACKET_ORACLE_PASS balanced=792 one_sided=792 diagnostic_truth_independence=99")

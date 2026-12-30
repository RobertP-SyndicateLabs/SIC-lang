#!/usr/bin/env python3
"""Reconcile historical process rows as a multiset, retaining full outcomes."""
import collections, gzip, json, pathlib, sys
def read(p):
    with (gzip.open(p,"rt") if str(p).endswith(".gz") else open(p)) as f:
        return [json.loads(row) for row in f]
def canonical(row):
    row=dict(row);r=dict(row["response"]); row["response"]=r
    for k in ("baseline_commit","baseline_tree","manifest_sha256"):r.pop(k)
    return json.dumps(row,ensure_ascii=True,sort_keys=True)
old,next_ = map(pathlib.Path,sys.argv[1:])
a,b=map(lambda p:collections.Counter(map(canonical,read(p))),(old,next_))
missing=a-b
assert not missing,missing
print("AIC1C_HISTORICAL_REPLAY_PASS",sum(a.values()),"of",sum(a.values()),"rows; current",sum(b.values()))

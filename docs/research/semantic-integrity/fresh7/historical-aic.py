"""Reconcile all old AIC rows including duplicate case labels as multisets."""
import collections,json,pathlib,sys
def read(p):
    c=collections.Counter()
    for line in pathlib.Path(p).read_text().splitlines():
        row=json.loads(line)
        for k in ('baseline_commit','baseline_tree','manifest_sha256'):
            row['response'].pop(k,None)
        c[json.dumps(row,sort_keys=True)]+=1
    return c
a,b=read(sys.argv[1]),read(sys.argv[2])
assert sum(a.values())==165 and sum(b.values())==175 and not a-b
print("FRESH7_AIC_HISTORICAL_PASS 165/165 (three rebound identities removed)")

import json,sys
def load(p):
 r=[json.loads(l) for l in open(p)]
 for x in r:
  for k in ('baseline_commit','baseline_tree','manifest_sha256'): del x['response'][k]
 return r
a,b=map(load,sys.argv[1:])
assert len(a)==len(b)==180
assert a==b,[(x['case'],x,y) for x,y in zip(a,b) if x!=y]
print('IX_REPAIR_AIC_PRIOR_EXACT',len(a))

import pathlib,json,sys
def rows(path):
 r=[json.loads(l) for l in pathlib.Path(path).read_text().splitlines()]
 for x in r:
  for k in ('baseline_commit','baseline_tree','manifest_sha256'):del x['response'][k]
 return {x['case']:x for x in r}
# Some malformed request/control cases share case labels in historical suites; use exact sequence below, not mapping.
def seq(path):
 r=[json.loads(l) for l in pathlib.Path(path).read_text().splitlines()]
 for x in r:
  for k in ('baseline_commit','baseline_tree','manifest_sha256'):del x['response'][k]
 return r
a,b=map(seq,sys.argv[1:3]); changed={'examples/invoice_data_preview.sic','app5-valid','app5-wrong-member','app5-bad-operand','app5-malformed-arity'}
assert len(a)==len(b)==180
n=0
for x,y in zip(a,b):
 assert x['case']==y['case'],(x,y)
 if x['case'] not in changed:assert x==y,(x,y);n+=1
 else:assert x['outcome']==y['outcome'] and x['response']['status']==y['response']['status'],(x,y)
print('IX_AIC_HISTORICAL_EXACT',n,'changed',len(a)-n)

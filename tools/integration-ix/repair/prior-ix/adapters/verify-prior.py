import pathlib,json,sys
w=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);changed={'examples/invoice_data_preview.sic','app5-valid','app5-wrong-member','app5-bad-operand','app5-malformed-arity'}
def rows(p):
 r=[json.loads(l) for l in p.read_text().splitlines()]
 for x in r:
  for k in ('baseline_commit','baseline_tree','manifest_sha256'):del x['response'][k]
 return r
b=rows(p);hist=[x for x in b if x['case'] not in changed];assert len(hist)==175
for sub in ['docs/research/semantic-integrity/convergence1','tools/research/app5','tools/research/cov4','tools/research/sys1']:
 a=rows(w/sub/'evidence/process-rows.jsonl')
 if len(a)==175:assert a==hist
 else:
  assert len(a)==180
  for x,y in zip(a,b):
   assert x['case']==y['case']
   if x['case'] not in changed:assert x==y
   else:assert x['outcome']==y['outcome'] and x['response']['status']==y['response']['status']
 print('IX_PRIOR_PACKET_PARITY',sub.rsplit('/',1)[-1],len(a))
print('IX_ALL_PRIOR_PACKET_PARITY_PASS 700 historical exact; 5 prototype source changes preserve outcome IDs')

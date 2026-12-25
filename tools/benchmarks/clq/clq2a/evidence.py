import collections,hashlib,json,pathlib,sys
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
rows=lambda p:[json.loads(l) for l in p.open()]
def norm(r):return json.dumps(r,sort_keys=True,separators=(',',':'))+'\n'
expected=rows(w/'expect.jsonl')
assert len(expected)==len({(r['Name'],r['Budget'],r['At']) for r in expected})
(out/'spec.jsonl').write_text((w/'spec.jsonl').read_text())
# Every canonical output row preserved. Equal comparator outputs coalesce only
# after exact parsed-record comparison; hashes preserve each original output too.
for i in range(0,len(expected),60):
 (out/f'oracle-{i//60:02}.jsonl').write_text(''.join(map(norm,expected[i:i+60])))
for lane in ['python','go','python-fast']:
 assert rows(w/f'{lane}.jsonl')==expected
report={}
for name in sorted({x['Name'] for x in expected}):
 r=[x for x in expected if x['Name']==name]
 report[name]={'rows':len(r),'codes':dict(collections.Counter(x['Code'] or 'OK' for x in r)),'resource_no_injection':sum(x['At']==0 for x in r),'cancellation_full_budget':sum(x['At']>0 and x['Budget']==max(y['Budget'] for y in r) for x in r),'combined_other':sum(x['At']>0 and x['Budget']<max(y['Budget'] for y in r) for x in r)}
(out/'counts.json').write_text(json.dumps(report,indent=2)+'\n')
for mode in ['skip-mutation','skip-false']:
 a=rows(w/f'python-{mode}.jsonl');b=rows(w/f'go-{mode}.jsonl')
 assert a==b==rows(w/f'python-fast-{mode}.jsonl') and len(a)==len(expected)
 changes=[]
 for e,o in zip(expected,a):
  assert (e['Name'],e['At'],e['Budget'])==(o['Name'],o['At'],o['Budget'])
  if e!=o:
   changes.append({'Name':e['Name'],'Budget':e['Budget'],'At':e['At'],'changed':{k:v for k,v in o.items() if e[k]!=v}})
 assert changes
 for i in range(0,len(changes),60):
  (out/f'{mode}-{i//60:02}.jsonl').write_text(''.join(map(norm,changes[i:i+60])))
 print(mode,len(changes),'distinct mismatched rows, reproduced in all three external comparator implementations')
with (out/'SHA256SUMS.txt').open('w') as f:
 for p in sorted(w.glob('*.jsonl')):
  f.write(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.name+'\n')
print('canonical rows',len(expected),'five witness shapes, 3 external exact JSON comparisons per row (2 languages)')

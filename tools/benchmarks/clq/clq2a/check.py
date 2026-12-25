import json,sys,collections
rows=lambda file:[json.loads(x) for x in open(file)]
a=rows(sys.argv[1]);print('canonical rows',len(a),'codes',dict(collections.Counter(x['Code'] for x in a)))
for path in sys.argv[2:]:
 b=rows(path);assert len(a)==len(b)
 bad=[(x,y) for x,y in zip(a,b) if x!=y]
 if 'skip-' in path:
  assert bad;print(path,len(bad),'rejected negative controls')
 else:
  if bad: print('FIRST MISMATCH',bad[0]);raise AssertionError((path,len(bad)))
  print(path,len(b),'matched')

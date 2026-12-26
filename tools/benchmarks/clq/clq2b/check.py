import sys,json,collections,hashlib,pathlib
rows=lambda f:[json.loads(l) for l in open(f)]
a=rows(sys.argv[1])
assert len(a)==len({(r['Name'],r['N'],r['Budget'],r['At']) for r in a})
print('Canonical rows:',len(a),dict(collections.Counter((r['Code'],r['Cause']) for r in a)))
for file in sys.argv[2:]:
 b=rows(file);assert len(b)==len(a)
 bad=[(x,y) for x,y in zip(a,b) if x!=y]
 if 'skip-' in file:
  assert bad;print(pathlib.Path(file).name,len(bad),'changed outcomes detected')
 else:
  if bad:print('FIRST MISMATCH',bad[0]);raise AssertionError((file,len(bad)))
  print(pathlib.Path(file).name,len(b),'matched')

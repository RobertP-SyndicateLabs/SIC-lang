import json,sys,glob,pathlib,hashlib,collections
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True,parents=True)
rows=lambda f:[json.loads(l) for l in f.open()]
a=rows(w/'expect.jsonl');assert len(a)==6157;assert len(a)==len({(r['Name'],r['N'],r['Budget'],r['At']) for r in a})
projection=[dict(r,Init='',Binds=0,Clears=0) for r in a]
for name in ('node','c','cpp'):
 for suffix in ('','-fast'):
  b=rows(w/f'{name}{suffix}.jsonl');ref=projection if suffix else a
  if b!=ref:
   assert len(b)==len(ref),(name,suffix,len(b))
   bad=[(x,y) for x,y in zip(ref,b) if x!=y];print('FIRST MISMATCH',name,suffix,bad[0]);raise AssertionError(len(bad))
  print(name+suffix,len(b),'exact rows match')
for mode,n in [('skip-mutation',1811),('skip-false',1415)]:
 c=rows(w/f'c-{mode}.jsonl');j=rows(w/f'node-{mode}.jsonl');assert len(c)==len(j)==len(a)
 assert c==j
 changes=[i for i,(x,y) in enumerate(zip(a,c)) if x!=y]
 assert len(changes)==n,(mode,len(changes))
 print(mode,len(changes),'changed rows matched across independent C and JS controls')
 # preserve indices, actual changed projections are identical to previous
 # comparator controls where independently established below.
 (out/f'{mode}-indices.txt').write_text(''.join(f'{i}\n' for i in changes))
# Archived projected stream hashes preserve exact output; baseline full rows
# are already losslessly present in preceding pinned CLQ2b results.
(out/'SHA256SUMS.txt').write_text(''.join(hashlib.sha256(f.read_bytes()).hexdigest()+'  '+f.name+'\n' for f in sorted(w.glob('*.jsonl'))))

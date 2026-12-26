"""Lossless, dictionary-coded canonical outcomes; other equal streams deduplicated.
Output rows can be reconstructed with --decode; original raw output SHA256s
and all differing negative-control fields are preserved."""
import json,sys,pathlib,hashlib,collections,csv
w=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
fields=['Name','N','Budget','At','Steps','Polls','Calls','Code','Cause','Span','LastA','LastB','Value','Init','Binds','Clears']
coded={'Name','Code','Cause','Span','LastA','LastB','Value','Init'}
rows=lambda p:[json.loads(x) for x in p.open()]
def chunks(name,lines,limit=14500):
 part=[];sz=0;i=0
 for line in lines:
  b=len(line.encode())
  assert b<=limit
  if sz+b>limit:
   (out/f'{name}-{i:03}.txt').write_text(''.join(part));i+=1;part=[];sz=0
  part.append(line);sz+=b
 if part:(out/f'{name}-{i:03}.txt').write_text(''.join(part))
if len(sys.argv)>3 and sys.argv[3]=='--decode':
 dic=[json.loads(l) for p in sorted(w.glob('dictionary-*.txt')) for l in p.open()]
 for p in sorted(w.glob('oracle-*.txt')):
  for l in p.open():
   f=list(map(int,l.split('\t')))
   r={k:dic[v] if k in coded else v for k,v in zip(fields,f)}
   print(json.dumps(r,separators=(',',':')))
 exit()
a=rows(w/'expect.jsonl')
assert len(a)==len({(r['Name'],r['N'],r['Budget'],r['At']) for r in a})
for lane in ['python','python-methods','go']:assert rows(w/f'{lane}.jsonl')==a
dic=[];ids={}
def idx(x):
 k=json.dumps(x,separators=(',',':'))
 if k not in ids:ids[k]=len(dic);dic.append(k+'\n')
 return ids[k]
def encode(r):return '\t'.join(str(idx(r[k]) if k in coded else r[k]) for k in fields)+'\n'
chunks('oracle',map(encode,a))
for mode in ['skip-mutation','skip-false']:
 b=rows(w/f'python-{mode}.jsonl');assert len(b)==len(a)
 changes=[]
 for i,(x,y) in enumerate(zip(a,b)):
  assert (x['Name'],x['N'],x['Budget'],x['At'])==(y['Name'],y['N'],y['Budget'],y['At'])
  if x!=y:
   # index + dictionary-coded actual outcome; original row reconstructible.
   changes.append(str(i)+'\t'+encode(y))
 assert changes
 chunks(mode,changes)
 print(mode,len(changes),'changed rows')
chunks('dictionary',dic)
chunks('spec',(w/'spec.jsonl').open())
with (out/'schema.json').open('w') as f:json.dump({'fields':fields,'dictionary_fields':sorted(coded),'negative_control_prefix':'zero-based oracle row index','spec_files':'concatenate in order'},f,indent=2);f.write('\n')
(out/'SHA256SUMS.txt').write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.name+'\n' for p in sorted(w.glob('*.jsonl'))))
counts=collections.Counter((r['Name'],r['Code'],r['Cause']) for r in a)
(out/'counts.json').write_text(json.dumps([{'Name':n,'Code':c,'Cause':ca,'Rows':v} for (n,c,ca),v in sorted(counts.items())],indent=2)+'\n')
print(len(a),'oracle rows preserved, dictionary entries',len(dic))

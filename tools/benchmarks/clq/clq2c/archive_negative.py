import pathlib,json,sys
p=pathlib.Path(__file__).resolve().parents[1]/'clq2b'/'results'
w=pathlib.Path(sys.argv[1])
schema=json.loads((p/'schema.json').read_text());fields=schema['fields'];coded=set(schema['dictionary_fields'])
dic=[json.loads(l) for f in sorted(p.glob('dictionary-*.txt')) for l in f.open()]
for mode in ('skip-mutation','skip-false'):
 rows=[json.loads(l) for l in (w/f'c-{mode}.jsonl').open()]
 n=0
 for f in sorted(p.glob(mode+'-*.txt')):
  for line in f.open():
   idx,*v=map(int,line.split('\t'))
   actual={k:dic[x] if k in coded else x for k,x in zip(fields,v)}
   assert rows[idx]==actual,(mode,idx)
   n+=1
 print(mode,n,'actual changed projections match CLQ2b predecessor archive')

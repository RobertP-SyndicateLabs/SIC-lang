import pathlib,csv,collections,sys
for stage,expected in [('pilot',2400),('primary',1500),('ceiling',224),('ceiling-hoisted',224)]:
 root=pathlib.Path(sys.argv[1])/f'{stage}-raw'
 rows=[r for p in root.glob('session-*.csv') for r in csv.DictReader(p.open())]
 assert len(rows)==expected,(stage,len(rows),expected)
 seen=set()
 for r in rows:
  key=tuple(r[k] for k in ('session','boundary','contract','workload','n','block','lane'))
  assert key not in seen,key
  seen.add(key)
  assert int(r['elapsed_ns'])>0 and int(r['calls'])>0
  assert abs(int(r['elapsed_ns'])/int(r['calls'])-float(r['ns_per_call']))<0.000001
  assert r['session'] in ('1','2') and int(r['cpu'])>=0
 assert all(len({r['cpu'] for r in rows if r['session']==s})==1 for s in ('1','2'))
 assert len({r['cpu'] for r in rows})==2
 print(stage,len(rows),'valid unique measurements')

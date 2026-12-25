import csv,pathlib,sys,statistics,collections
p=pathlib.Path(sys.argv[1]);rows=[]
for f in sorted(p.glob('timing-*.csv')):rows.extend(csv.DictReader(f.open()))
keys=lambda x:tuple(x[k] for k in ('session','name','budget','cancel_at','block'))
lanes=['canonical','original','pc','pc-placebo','python','go']
d=collections.defaultdict(dict)
for x in rows:
 assert x['lane'] not in d[keys(x)]
 d[keys(x)][x['lane']]=int(x['elapsed_ns'])/int(x['calls'])
assert len(rows)==588 and all(set(v)==set(lanes) for v in d.values())
print('Raw',len(rows),'retained',sum(len(v) for k,v in d.items() if k[-1]!='0'))
for g in dict.fromkeys(k[1:4] for k in d):
 vals=[(k[0],v) for k,v in d.items() if k[1:4]==g and k[-1]!='0']
 print('\n',*g)
 print('ns median:',', '.join(f'{l} {statistics.median(v[l] for _,v in vals):.1f}' for l in lanes))
 for l in lanes:
  if l=='pc':continue
  r=[v[l]/v['pc'] for _,v in vals]
  sess=[statistics.median(v[l]/v['pc'] for s,v in vals if s==str(i)) for i in (1,2)]
  print(f'{l}/PC latency median {statistics.median(r):.3f} (session {sess[0]:.3f}/{sess[1]:.3f}); PC wins {sum(z>1 for z in r)}/{len(r)}')

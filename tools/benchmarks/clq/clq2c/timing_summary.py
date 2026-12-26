import csv,pathlib,sys,statistics,collections
p=pathlib.Path(sys.argv[1]);prefix=sys.argv[2] if len(sys.argv)>2 else 'timing'
rows=[]
for f in sorted(p.glob(prefix+'-*.csv')):rows.extend(csv.DictReader(f.open()))
keys=lambda x:tuple(x[k] for k in ('session','name','n','case','budget','cancel_at','block'))
lanes=['canonical','pc','pc-placebo','python-direct','go','node','c','cpp'] if prefix=='timing' else ['c','c-fresh-scratch','pc','pc-placebo']
d=collections.defaultdict(dict)
for x in rows:
 assert x['lane'] not in d[keys(x)]
 d[keys(x)][x['lane']]=x
assert all(set(v)==set(lanes) for v in d.values())
assert len(rows)==len(d)*len(lanes)
vns=lambda x:int(x['elapsed_ns'])/int(x['calls'])
print('Raw',len(rows),'retained',sum(len(v) for k,v in d.items() if k[-1]!='0'))
for g in dict.fromkeys(k[1:6] for k in d):
 vals=[(k[0],v) for k,v in d.items() if k[1:6]==g and k[-1]!='0']
 assert len(vals)==2*len(lanes),(g,len(vals))
 print('\n',*g)
 print('ns median:',', '.join(f'{l} {statistics.median(vns(v[l]) for _,v in vals):.1f}' for l in lanes))
 for l in lanes:
  if l=='pc':continue
  r=[vns(v[l])/vns(v['pc']) for _,v in vals]
  sess=[statistics.median(vns(v[l])/vns(v['pc']) for s,v in vals if s==str(i)) for i in (1,2)]
  print(f'{l}/PC latency median {statistics.median(r):.3f} (session {sess[0]:.3f}/{sess[1]:.3f}); PC wins {sum(z>1 for z in r)}/{len(r)}')
 for l in lanes:
  stats=[(float(v[l]['bytes_op']),float(v[l]['allocs_op'])) for _,v in vals if v[l]['bytes_op'] and v[l]['allocs_op']]
  if stats:print(l,'median B/op',statistics.median(a for a,b in stats),'allocs/op',statistics.median(b for a,b in stats))

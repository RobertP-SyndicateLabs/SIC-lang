import csv,sys,pathlib,statistics,collections
d=collections.defaultdict(dict)
for p in sorted(pathlib.Path(sys.argv[1]).glob('fresh-*.csv')):
 for r in csv.DictReader(p.open()):
  k=tuple(r[x] for x in ('session','name','n','block'));assert r['lane'] not in d[k];d[k][r['lane']]=r
assert len(d)==150 and all(len(v)==4 for v in d.values())
print('Raw',len(d)*4,'retained',sum(len(v) for k,v in d.items() if k[-1]!='0'))
for key in dict.fromkeys(k[1:3] for k in d):
 rows=[v for k,v in d.items() if k[1:3]==key and k[-1]!='0']
 med=lambda l:statistics.median(int(r[l]['elapsed_ns'])/int(r[l]['calls']) for r in rows)
 print(*key,*(f'{l} {med(l)/1000:.3f}us' for l in ('canonical-fresh','pc-fresh','pc-prepared','pc-fresh-placebo')))

import pathlib,sys,re,statistics,collections
d=collections.defaultdict(list)
p=pathlib.Path(sys.argv[1])
rx=re.compile(r'^BenchmarkR3C0bGuard/([^\s]+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$')
for f in sorted(p.glob('session-*.txt')):
 s=f.stem.split('-')[1]
 for l in f.read_text().splitlines():
  m=rx.match(l)
  if m:
   k,n,b,a=m.groups();d[k,s].append((float(n),int(b),int(a)))
assert len(d)==16 and all(len(v)==5 for v in d.values()),(len(d),[(k,len(v)) for k,v in d.items()])
print('80 observations (two sessions, five repeats per lane)')
for k in ('ordinary','inside','inside-noise','outside','equal-source-copy','admit','prepare','prepare-noise'):
 x,y=d[k,'1'],d[k,'2'];v=x+y
 print(k, 'median ns',round(statistics.median(a[0] for a in v),3),'session medians',round(statistics.median(a[0] for a in x),3),round(statistics.median(a[0] for a in y),3),'B/op',statistics.median(a[1] for a in v),'allocs/op',statistics.median(a[2] for a in v))

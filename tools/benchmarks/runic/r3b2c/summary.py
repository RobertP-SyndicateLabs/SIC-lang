import pathlib,sys,re,statistics,collections
p=pathlib.Path(sys.argv[1]);d=collections.defaultdict(list)
rx=re.compile(r'^BenchmarkR3B2cAdmission/([^/]+)/([^\s]+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$')
for f in sorted(p.glob('bench-*.txt')):
 cpu=f.name.split('-')[1].split('.')[0]
 for line in f.read_text().splitlines():
  m=rx.match(line)
  if m:
   shape,lane,ns,b,a=m.groups();d[shape,lane,cpu].append((float(ns),int(b),int(a)))
assert len(d)==4*13*2 and all(len(v)==5 for v in d.values()),(len(d),{k:len(v) for k,v in d.items() if len(v)!=5})
print('Measurements',sum(map(len,d.values())))
for shape in ('counter','conditional','nested','wide'):
 print('\n'+shape)
 for lane in ('fullExact','fullPreferred','check','count','countAndFill','genericLowerOnly','decode','independentRegenerate','compare','fidelity','structural','construct','verifyWhole'):
  v1=d[shape,lane,'4'];v2=d[shape,lane,'5'];v=v1+v2
  m=statistics.median([x[0] for x in v])/1000
  print(f'{lane:22s} {m:9.3f} us; sessions {statistics.median([x[0] for x in v1])/1000:.3f}/{statistics.median([x[0] for x in v2])/1000:.3f} us; {statistics.median([x[1] for x in v]):.0f} B/op; {statistics.median([x[2] for x in v]):.0f} alloc/op')

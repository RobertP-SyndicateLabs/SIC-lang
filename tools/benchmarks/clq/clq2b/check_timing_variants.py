import sys,json
from python import inputs,digest,run_raw as direct
from python_methods import run_raw as methods
specs={(r['Name'],r['N']):r for r in map(json.loads,open(sys.argv[1]))}
count=0
for x in map(json.loads,open(sys.argv[2])):
 s=specs[x['Name'],x['N']];p=inputs(s['Name'],s['N'])
 for run in (direct,methods):
  v=run(s,x['Budget'],x['At'],p,observe=False)
  assert list(v[:6])==[x[k] for k in ('Steps','Polls','Calls','Code','Cause','Span')]
  assert [digest(z) for z in v[6:9]]==[x[k] for k in ('LastA','LastB','Value')]
  assert v[9:] == (None,0,0)
 count+=1
print('Trace-free Python variants:',count,'rows each, projected exact outcome verified')

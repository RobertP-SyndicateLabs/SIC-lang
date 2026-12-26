import sys,json,time
from python import inputs,digest
if len(sys.argv)>3 and sys.argv[3]=='fast':from python import run_raw
else:from python_methods import run_raw
x=json.load(open(sys.argv[2]));s=next(r for r in map(json.loads,open(sys.argv[1])) if (r['Name'],r['N'])==(x['Name'],x['N']));prepared=inputs(s['Name'],s['N'])
want=run_raw(s,x['Budget'],x['At'],prepared)
assert list(want[:6])==[x[k] for k in ['Steps','Polls','Calls','Code','Cause','Span']]
assert [digest(v) for v in want[6:10]]==[x[k] for k in ['LastA','LastB','Value','Init']]
assert list(want[10:])==[x['Binds'],x['Clears']]
def call():return run_raw(s,x['Budget'],x['At'],prepared,observe=False)
def check(v):
 assert v[:6]==want[:6] and v[8]==want[8]
v=call();check(v);assert v[6:9]==want[6:9]
n=1
while True:
 t=time.perf_counter_ns()
 for _ in range(n):check(call())
 if time.perf_counter_ns()-t>=20_000_000:break
 n*=2
t=time.perf_counter_ns()
for _ in range(n):check(call())
print('CLQ2B_RESULT',n,time.perf_counter_ns()-t)

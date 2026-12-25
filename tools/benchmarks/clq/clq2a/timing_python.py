import sys,json,time
from python import inputs,digest
if len(sys.argv)>3 and sys.argv[3]=="fast":from python_fast import run
else:from python import run
s=next(x for x in map(json.loads,open(sys.argv[1])) if x['Name']==json.load(open(sys.argv[2]))['Name'])
x=json.load(open(sys.argv[2])); prepared=inputs(s['Name'])
def call():
 return run(s,x['Budget'],x['At'],prepared,True)
want=call()
assert [want[0],want[1],want[2],want[3],want[4],want[5]]==[x[k] for k in ['Steps','Polls','Calls','Code','Cause','Span']]
assert [digest(v) for v in want[6:]]==[x[k] for k in ['Last','Value','Init']]
def check(v):
 # Same timed checks as SIC: observable return/refusal, offset, logical steps,
 # numbered cancellation observations and call-depth restoration.
 assert v[:6]==want[:6] and v[7]==want[7]
n=1
while True:
 t=time.perf_counter_ns()
 for _ in range(n):check(call())
 if time.perf_counter_ns()-t>=25_000_000:break
 n*=2
t=time.perf_counter_ns()
for _ in range(n):check(call())
print('CLQ2_RESULT',n,time.perf_counter_ns()-t)

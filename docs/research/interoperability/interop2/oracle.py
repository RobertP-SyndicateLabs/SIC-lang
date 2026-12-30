"""Independent source-level governed schedule and mathematical oracle.
No numeric record interpretation, emitter, or target-runtime imports."""
import collections,sys
from pathlib import Path
from semantics import ast,parse,equal,FILE,ZERO,FIXTURES
class Refusal(Exception):pass
def run(works,values,budget,cutoff,trace=False):
 f=dict(value='',code='',cause='',source='',output='',span=ZERO,steps=0,polls=0,calls=0,returned=False)
 events=[]
 def event(kind,span):
  if trace:events.append({'kind':kind,'span':span})
 def refuse(code,cause,span):
  f.update(code=code,cause=cause,source=FILE if code else '',span=span);raise Refusal()
 def poll(span):
  f['polls']+=1;event('poll',span)
  if cutoff==f['polls']:refuse('C1-R018' if span!=ZERO else '','context canceled',span)
 def charge(span):
  poll(span)
  if budget==f['steps']:refuse('C1-R001','execution step limit exceeded',span)
  f['steps']+=1;event('charge',span)
 def calc(op,x,y,span):
  if op=='<':return x<y
  if op=='>':return x>y
  if op=='+':z=x+y
  elif op=='-':z=x-y
  elif op=='*':z=x*y
  else:
   if y==0:refuse('C1-R010','INTEGER division by zero',span)
   # Independent floor-to-truncation adjustment, unlike target abs/Quo algorithms.
   q,r=divmod(x,y)
   if r and (x<0)!=(y<0):q+=1
   z=q if op=='/' else x-y*q
  if abs(z)>=1<<65536:refuse('C1-R001','INTEGER resource ceiling exceeded',span)
  return z
 def e(x,frame):
  kind,span=x[:2];charge(span)
  if kind=='lit':return int(x[2])
  if kind=='ref':return frame[x[2]]
  return calc(x[2],e(x[3],frame),e(x[4],frame),span)
 def work(w,args,entry):
  charge(entry)
  env=dict(zip(w['params'],args))
  def branch(nodes):
   # Closed child-scope bindings, while existing-slot mutations propagate.
   inherited=set(env)
   seq(nodes)
   for v in set(env)-inherited:del env[v]
  def seq(nodes):
   for n in nodes:
    kind,span=n[:2];charge(span)
    if kind=='assign':
     x=n[3];poll(x[1]);z=e(x,env);poll(span);env[n[2]]=z
    elif kind=='call':
     _,_,target,cap,args=n
     values=[]
     for x in args:poll(x[1]);values.append(e(x,env))
     z=work(next(x for x in works if x['name']==target),values,span);poll(span);env[cap]=z
    elif kind=='choose':
     _,_,bs,os,g,y,no=n
     poll(bs);poll(bs);poll(g[1]);branch(y if e(g,env) else no)
    elif kind=='loop':
     _,_,g,b=n
     while True:
      charge(span);poll(span);poll(g[1])
      if not e(g,env):break
      branch(b)
    elif kind=='return':
     poll(span);x=n[2];poll(x[1]);v=e(x,env);poll(span);return v
    else:raise ValueError(kind)
  return seq(w['body'])
 root=works[0]['span']
 try:
  poll(ZERO);v=work(works[0],values,root);poll(root);f.update(value=str(v),returned=True)
 except Refusal:pass
 return (f,events) if trace else f
def main():
 rows=Path(sys.argv[1]);works={i:ast(s['source']) for i,s in FIXTURES.items()};counts=collections.Counter()
 legacy=0
 for n,l in enumerate(rows.open('rb'),1):
  r=parse(l);i=r['id'];args=list(map(int,FIXTURES[i]['inputs'][r['input_index']]))
  got=run(works[i],args,r['budget'],r['cancel_at'])
  assert equal(got,r['expected']) and equal(got,r['actual']),(n,i,got,r['actual'])
  counts[got['cause'] or 'success']+=1;legacy+=i<25
 print('INTEROP2_SOURCE_ORACLE',n,'LEGACY',legacy,'NEW',n-legacy,'OUTCOMES',sorted(counts.items()))
if __name__=='__main__':main()

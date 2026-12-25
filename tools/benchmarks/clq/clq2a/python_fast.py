"""Status comparator variant avoiding per-invocation nested function creation."""
import json,sys
from python import inputs,digest
class Engine:
 __slots__=('spec','budget','at','a','b','x','value','steps','polls','calls','code','cause','span','mode')
 def __init__(self,s,budget,at,prepared,mode=''):
  self.spec=s;self.budget=budget;self.at=at;self.a,self.b=prepared
  self.x=self.value=None;self.steps=self.polls=self.calls=0;self.code=self.cause='';self.span=[0,0];self.mode=mode
 def fail(self,c,d,k):
  self.code,self.cause,self.span=c,d,self.spec['Roles'][k];return False
 def poll(self,k):
  self.polls+=1
  return not(self.at and self.polls>=self.at) or self.fail('C1-R018','context canceled',k)
 def charge(self,k):
  if not self.poll(k):return False
  if self.steps>=self.budget:return self.fail('C1-R001','execution step limit exceeded',k)
  self.steps+=1;return True
 def root(self,k,l=None,r=None):
  return self.poll(k) and self.charge(k) and (l is None or self.charge(l) and self.charge(r))
 def number(self,v,k):return v.bit_length()<=65536 or self.fail('C1-R001','INTEGER resource ceiling exceeded',k)
 def mutate(self,k,e,l,r,mul=False):
  if not self.charge(k) or not self.root(e,l,r):return False
  v=self.a*self.b if mul else self.a+1
  if not self.number(v,e):return False
  if self.mode!='skip-mutation' and not self.poll(k):return False
  self.a=v;return True
 def body(self):
  n=self.spec['Name']
  if n.startswith('two'):
   if not self.mutate('s0','s0e','s0eL','s0eR') or not self.mutate('s1','s1e','s1eL','s1eR',True):return
   k,e='s2','s2e'
  elif n.startswith('loop'):
   if not self.charge('s0'):return
   while True:
    if not(self.mode=='skip-false' and self.a>=self.b) and not self.charge('s0'):return
    if not self.poll('s0') or not self.root('s0e','s0eL','s0eR'):return
    if self.a>=self.b:break
    if not self.mutate('s0b0','s0b0e','s0b0eL','s0b0eR'):return
   k,e='s1','s1e'
  else:
   if not self.charge('s0') or not self.root('s0e','s0eL','s0eR'):return
   v=self.a+self.b
   if not self.number(v,'s0e'):return
   self.x=v;k,e='s1','s1e'
  if self.charge(k) and self.poll(k) and self.root(e) and self.poll(k):
   self.value=self.x if n=='init' else self.a
 def run(self):
  if self.charge('work'):
   self.calls+=1
   try:self.body()
   finally:self.calls-=1
  return self.steps,self.polls,self.calls,self.code,self.cause,self.span,self.a,self.value,self.x
def run(s,budget,at,prepared=None,raw=False,mode=''):
 e=Engine(s,budget,at,inputs(s['Name']) if prepared is None else prepared,mode)
 v=e.run()
 if raw:return v
 return dict(Name=s['Name'],Budget=budget,At=at,Steps=v[0],Polls=v[1],Calls=v[2],Code=v[3],Cause=v[4],Span=v[5],Last=digest(v[6]),Value=digest(v[7]),Init=digest(v[8]))
if __name__=='__main__':
 for line in open(sys.argv[1]):
  s=json.loads(line);p=inputs(s['Name'])
  for budget in range(s['Steps']+2):
   for at in range(s['Polls']+2):print(json.dumps(run(s,budget,at,p,mode=sys.argv[2] if len(sys.argv)>2 else '')))

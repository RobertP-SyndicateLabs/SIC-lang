import sys,json
from python import inputs,digest,cases
class Engine:
 __slots__=('s','budget','at','a','b','steps','polls','code','cause','span','value','init','binds','clears','observe')
 def __init__(self,s,budget,at,p,observe):self.s=s;self.budget=budget;self.at=at;self.a,self.b=p;self.steps=self.polls=self.binds=self.clears=0;self.code=self.cause='';self.span=[0,0];self.value=self.init=None;self.observe=observe
 def fail(self,k,c,d):self.code,self.cause,self.span=c,d,self.s['Roles'][k];return False
 def poll(self,k):self.polls+=1;return not(self.at and self.polls>=self.at) or self.fail(k,'C1-R018','context canceled')
 def charge(self,k):
  if not self.poll(k):return False
  if self.steps>=self.budget:return self.fail(k,'C1-R001','execution step limit exceeded')
  self.steps+=1;return True
 def root(self,k,binary=True):return self.poll(k) and self.charge(k) and (not binary or self.charge(k+'L') and self.charge(k+'R'))
 def checked(self,z,k):return z.bit_length()<=65536 or self.fail(k,'C1-R001','INTEGER resource ceiling exceeded')
 def mutate(self,k,dest,delta,mul=False):
  if not self.charge(k) or not self.root(k+'e'):return False
  if dest=='b':z=self.b+delta
  else:z=self.a*delta if mul else self.a+delta
  if not self.checked(z,k+'e') or not self.poll(k):return False
  if dest=='a':self.a=z
  else:self.b=z
  return True
 def branch(self,k):return self.charge(k) and self.poll(k+'c0') and self.poll(k+'c0') and self.root(k+'c0e')
 def body(self):
  name=self.s['Name']
  if not self.charge('s0'):return
  while True:
   if not self.charge('s0') or not self.poll('s0') or not self.root('s0e'):return
   if self.b<=0:break
   if name=='ledger':
    if not self.mutate('s0b0','a',self.b) or not self.mutate('s0b1','b',-1):return
   elif name in ('wide','promotion'):
    if not self.mutate('s0b0','a',self.b) or not self.mutate('s0b1','a',-self.b) or not self.mutate('s0b2','b',-1):return
   elif name=='threshold':
    if not self.charge('s0b0') or not self.root('s0b0e'):return
    x=self.b+1
    if not self.checked(x,'s0b0e'):return
    if self.observe:self.init=x;self.binds+=1
    if not self.branch('s0b1'):return
    if x>50:
     if not self.branch('s0b1c0b0'):return
     if x>500:
      if not self.mutate('s0b1c0b0c0b0','a',x):return
     elif not self.mutate('s0b1c0b0c1b0','a',-x):return
    elif not self.mutate('s0b1c1b0','a',1):return
    if not self.mutate('s0b2','b',-1):return
    del x
    if self.observe:self.clears+=1
   else:
    if not self.mutate('s0b0','b',-1):return
  k='s1'
  if name=='ceiling':
   if not self.mutate('s1','a',1) or not self.mutate('s2','a',2,True):return
   k='s3'
  if self.charge(k) and self.poll(k) and self.root(k+'e',False) and self.poll(k):self.value=self.a
 def run(self):
  if self.charge('work'):self.body()
  return self.steps,self.polls,0,self.code,self.cause,self.span,self.a,self.b,self.value,self.init,self.binds,self.clears
def run_raw(s,budget,at,prepared=None,observe=True):return Engine(s,budget,at,inputs(s['Name'],s['N']) if prepared is None else prepared,observe).run()
def run(s,budget,at,prepared=None):
 v=run_raw(s,budget,at,prepared);return dict(Name=s['Name'],N=s['N'],Budget=budget,At=at,Steps=v[0],Polls=v[1],Calls=v[2],Code=v[3],Cause=v[4],Span=v[5],LastA=digest(v[6]),LastB=digest(v[7]),Value=digest(v[8]),Init=digest(v[9]),Binds=v[10],Clears=v[11])
if __name__=='__main__':
 for l in open(sys.argv[1]):
  s=json.loads(l);p=inputs(s['Name'],s['N'])
  for b,a in cases(s): print(json.dumps(run(s,b,a,p)))

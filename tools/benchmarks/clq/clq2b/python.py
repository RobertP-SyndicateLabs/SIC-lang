import json,sys,hashlib
sys.set_int_max_str_digits(0)
def inputs(name,n):return ((1<<1024)-1 if name=='wide' else (1<<63)-1 if name=='promotion' else (1<<65535)-1 if name=='ceiling' else 2,n)
def digest(v):return hashlib.sha256(str(v).encode()).hexdigest() if v is not None else ''
class Writer:
 def __init__(self,mode="",observe=True):self.lines=[];self.i=1;self.mode=mode;self.observe=observe
 def put(self,x): self.lines.append(' '*self.i+x)
 def fail(self,k,c,d):return 'return (steps,polls,0,%r,%r,r[%r],a,b,value,init,binds,clears)'%(c,d,k)
 def poll(self,k):self.put('polls+=1');self.put('if at and polls>=at:'+self.fail(k,'C1-R018','context canceled'))
 def charge(self,k):self.poll(k);self.put('if steps>=budget:'+self.fail(k,'C1-R001','execution step limit exceeded'));self.put('steps+=1')
 def root(self,k,binary=True):
  self.poll(k);self.charge(k)
  if binary:self.charge(k+'L');self.charge(k+'R')
 def checked(self,expr,k):self.put('z='+expr);self.put('if z.bit_length()>65536:'+self.fail(k,'C1-R001','INTEGER resource ceiling exceeded'))
 def mutate(self,k,dest,expr):
  self.charge(k);self.root(k+'e');self.checked(expr,k+'e')
  if self.mode!='skip-mutation':self.poll(k)
  self.put(dest+'=z')
 def branch(self,k,expr):self.charge(k);self.poll(k+'c0');self.poll(k+'c0');self.root(k+'c0e');self.put('if '+expr+':');self.i+=1
 def other(self):self.i-=1;self.put('else:');self.i+=1
 def done(self):self.i-=1
 def build(self,n):
  self.put('r=s["Roles"];a,b=prepared;steps=polls=binds=clears=0;value=init=None')
  self.charge('work');self.charge('s0');self.put('while True:');self.i+=1
  if self.mode=='skip-false':
   self.put('if b>0:');self.i+=1;self.charge('s0');self.i-=1
  else:self.charge('s0')
  self.poll('s0');self.root('s0e');self.put('if b<=0:break')
  if n=='ledger':self.mutate('s0b0','a','a+b');self.mutate('s0b1','b','b-1')
  elif n in ('wide','promotion'):self.mutate('s0b0','a','a+b');self.mutate('s0b1','a','a-b');self.mutate('s0b2','b','b-1')
  elif n=='threshold':
   self.charge('s0b0');self.root('s0b0e');self.checked('b+1','s0b0e');self.put('x=z')
   if self.observe:self.put('init=x;binds+=1')
   self.branch('s0b1','x>50');self.branch('s0b1c0b0','x>500');self.mutate('s0b1c0b0c0b0','a','a+x');self.other();self.mutate('s0b1c0b0c1b0','a','a-x');self.done();self.other();self.mutate('s0b1c1b0','a','a+1');self.done();self.mutate('s0b2','b','b-1');self.put('del x')
   if self.observe:self.put('clears+=1')
  else:self.mutate('s0b0','b','b-1')
  self.done();k='s1'
  if n=='ceiling':self.mutate('s1','a','a+1');self.mutate('s2','a','a*2');k='s3'
  self.charge(k);self.poll(k);self.root(k+'e',False);self.poll(k);self.put('value=a');self.put('return (steps,polls,0,"","",[0,0],a,b,value,init,binds,clears)')
  return 'def direct(s,budget,at,prepared):\n'+'\n'.join(self.lines)+'\n'
engines={}
for name in ('ledger','threshold','wide','ceiling','promotion'):
 for mode in ('','skip-mutation','skip-false'):
  for obs in (True,False):
   ns={};exec(Writer(mode,obs).build(name),ns);engines[name,mode,obs]=ns['direct']
def run_raw(s,budget,at,prepared=None,mode="",observe=True):
 if prepared is None:prepared=inputs(s['Name'],s['N'])
 return engines[s['Name'],mode,observe](s,budget,at,prepared)
def run(s,budget,at,prepared=None,mode=""):
 v=run_raw(s,budget,at,prepared,mode);return dict(Name=s['Name'],N=s['N'],Budget=budget,At=at,Steps=v[0],Polls=v[1],Calls=v[2],Code=v[3],Cause=v[4],Span=v[5],LastA=digest(v[6]),LastB=digest(v[7]),Value=digest(v[8]),Init=digest(v[9]),Binds=v[10],Clears=v[11])
def cases(s):
 S,P=s['Steps']+1,s['Polls']+1
 if s['N']<=1:return [(b,p) for b in range(S+1) for p in range(P+1)]
 return list(dict.fromkeys([(b,0) for b in (0,1,S//2,S-2,S-1,S)]+[(S,p) for p in (1,P//2,P-2,P-1,P)]+[(S//2,P//2),(S-2,P-2)]))
if __name__=='__main__':
 for l in open(sys.argv[1]):
  s=json.loads(l);p=inputs(s['Name'],s['N'])
  for b,a in cases(s):print(json.dumps(run(s,b,a,p,sys.argv[2] if len(sys.argv)>2 else "")))

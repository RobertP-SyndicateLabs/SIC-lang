import sys,json,hashlib
sys.set_int_max_str_digits(0)
mode=sys.argv[2] if __name__=='__main__' and len(sys.argv)>2 else ''
def digest(v):return hashlib.sha256(str(v).encode()).hexdigest() if v is not None else ''
def inputs(n):
 if n=='two-limit':return (1<<65535)-1,2
 if n.startswith('loop'):return 0,int(n=='loop-one')
 return 2,3
def run(s,budget,at,prepared=None,raw=False):
 n=s['Name']; roles=s['Roles']; a,b=inputs(n) if prepared is None else prepared
 x=None; value=None;steps=polls=calls=0;code=cause='';span=[0,0]
 def fail(c,d,k):
  nonlocal code,cause,span
  code,cause,span=c,d,roles[k];return False
 def poll(k):
  nonlocal polls
  polls+=1
  return not(at and polls>=at) or fail('C1-R018','context canceled',k)
 def charge(k):
  nonlocal steps
  if not poll(k):return False
  if steps>=budget:return fail('C1-R001','execution step limit exceeded',k)
  steps+=1;return True
 def root(k,binary):
  if not poll(k) or not charge(k):return False
  return not binary or (charge(k+'L') and charge(k+'R'))
 def number(v,k):return v.bit_length()<=65536 or fail('C1-R001','INTEGER resource ceiling exceeded',k)
 def mutate(k,op):
  nonlocal a
  if not charge(k) or not root(k+'e',True):return False
  v=a+1 if op=='inc' else a*b
  if not number(v,k+'e'):return False
  if mode!='skip-mutation' and not poll(k):return False
  a=v;return True
 def body():
  nonlocal x,value
  if n.startswith('two'):
   if not mutate('s0','inc') or not mutate('s1','mul'):return
   k='s2'
  elif n.startswith('loop'):
   if not charge('s0'):return
   while True:
    if not(mode=='skip-false' and a>=b) and not charge('s0'):return
    if not poll('s0') or not root('s0e',True):return
    if a>=b:break
    if not mutate('s0b0','inc'):return
   k='s1'
  else:
   if not charge('s0') or not root('s0e',True):return
   v=a+b
   if not number(v,'s0e'):return
   x=v;k='s1'
  if charge(k) and poll(k) and root(k+'e',False) and poll(k):value=x if n=='init' else a
 if charge('work'):
  calls+=1
  try:body()
  finally:calls-=1
 if raw:return (steps,polls,calls,code,cause,span,a,value,x)
 return dict(Name=n,Budget=budget,At=at,Steps=steps,Polls=polls,Calls=calls,Code=code,Cause=cause,Span=span,Last=digest(a),Value=digest(value),Init=digest(x))
if __name__=='__main__':
 for line in open(sys.argv[1]):
  s=json.loads(line)
  for budget in range(s['Steps']+2):
   for at in range(s['Polls']+2): print(json.dumps(run(s,budget,at)))

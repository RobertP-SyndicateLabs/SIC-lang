from pathlib import Path
import random,json
r=random.Random(91733)
raw=(Path(__file__).parent/'FirstLight.sic').read_bytes()
atoms=['capacity','demand','0','1','7','9']
def gen(d):
 if not d or r.randrange(4)==0:
  a=r.choice(atoms); return a,a
 if r.randrange(4)==0:
  s,x=gen(d-1); return '-'+s,'n,'+x
 a,x=gen(d-1);b,y=gen(d-1);o=r.choice('+-*');return '('+a+' '+o+' '+b+')',o+','+x+','+y
pairs={}
while len(pairs)<256:
 s,x=gen(r.randrange(2,6)); pairs[s]=x
for i,(s,x) in enumerate(sorted(pairs.items())):
 print(json.dumps(dict(id=str(i),shape=x,source=(raw[:206]+s.encode()+raw[223:]).hex(),admit=True),separators=(',',':')))

for i,(s,x) in enumerate([
 ('(capacity + demand)','+,capacity,demand'),
 ('(capacity - demand)','-,capacity,demand'),
 ('(capacity * demand)','*,capacity,demand'),
 ('((capacity + demand) - demand)','-,+,capacity,demand,demand'),
 ('-(capacity * demand)','n,*,capacity,demand')]):
 print(json.dumps(dict(id='W'+str(i),shape=x,source=(raw[:206]+s.encode()+raw[223:]).hex(),admit=True),separators=(',',':')))

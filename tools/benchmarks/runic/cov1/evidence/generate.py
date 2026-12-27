import gzip, json, random, pathlib, sys
sys.set_int_max_str_digits(0)
out=pathlib.Path(sys.argv[1])
out.mkdir(parents=True,exist_ok=True)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVArithmetic.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\n'
footer='\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n'
def source(s):return header+s+footer
for name,op in [('quotient','/'),('remainder','%')]:
 (out/(name+'.sic')).write_text(source('BESTOW a '+op+' b'))
maxi=(1<<65536)-1
vals=[0,1,2,3,(1<<63)-1,1<<63,(1<<63)+1,(1<<64)+1,maxi-1,maxi]
vals=vals+[-x for x in vals if x]
def row(group,a,b,ta=None,tb=None):
 if b==0:q=r=None
 else:
  q=abs(a)//abs(b)
  if (a<0)!=(b<0):q=-q
  r=a-b*q
  assert a==b*q+r and abs(r)<abs(b) and (r==0 or (r<0)==(a<0))
 return [group,str(a) if ta is None else ta,str(b) if tb is None else tb,None if q is None else str(q),None if r is None else str(r)]
rows=[row('matrix',a,b) for a in vals for b in vals]
rng=random.Random(0xC0A1D1)
widths=[1,2,7,31,62,63,64,65,127,128,256,1024,4096]
seen=set((r[1],r[2]) for r in rows)
i=0
while i<2048:
 w1,w2=rng.choice(widths),rng.choice(widths)
 if i%128==0:w1=65536
 if i%128==1:w2=65536
 a,b=rng.getrandbits(w1),rng.getrandbits(w2)
 if rng.getrandbits(1):a=-a
 if rng.getrandbits(1):b=-b
 if i%23==0:b=0
 if i%97==0:a=0
 ta,tb=str(a),str(b)
 if i%17==0:ta=('-' if a<0 else '')+'000'+str(abs(a))
 if i%19==0:tb=('-' if b<0 or b==0 else '')+'000'+str(abs(b))
 if (ta,tb) in seen: continue
 seen.add((ta,tb))
 rows.append(row('random',a,b,ta,tb));i+=1
with (out/'pairs.jsonl.gz').open('wb') as f:
 with gzip.GzipFile(filename='',mode='wb',fileobj=f,mtime=0,compresslevel=9) as z:
  for r in rows:z.write((json.dumps(r,separators=(',',':'))+'\n').encode())
# Expected results determined independently by hand before compilation.
pre=[
 ('quotient-positive','BESTOW a / b','7','3','2',''),
 ('remainder-negative','BESTOW a % b','-7','3','-1',''),
 ('zero-quotient','BESTOW a / b','7','0','','C1-R010'),
 ('zero-remainder','BESTOW a % b','0','0','','C1-R010'),
 ('machine-overflow','BESTOW a / b',str(-(1<<63)),'-1',str(1<<63),''),
 ('nested','BESTOW (a+b)/(b-1)','8','3','5',''),
 ('left-ceiling','BESTOW (a+1)/(b-b)',str(maxi),'0','','C1-R001'),
 ('right-failure','BESTOW a / (b / 0)','7','3','','C1-R010'),
 ('loop-guard','SIGIL i AS INTEGER BE 0\nREPEAT WHILE b > 0:\nDISCERN b % 2 == 0:\ni BECOMES i + a / b\nOTHERWISE:\ni BECOMES i + a % b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW i','9','4','6',''),
 ('late-mutation','SIGIL x AS INTEGER BE a\nREPEAT WHILE b > -1:\nx BECOMES x / b\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW x','24','3','','C1-R010'),
 ('zero-init','SIGIL x AS INTEGER BE a % b\nBESTOW x','24','0','','C1-R010'),
 ('local-guard','SIGIL x AS INTEGER BE a\nREPEAT WHILE b > 0:\nSIGIL local AS INTEGER BE x % b\nx BECOMES x / b + local\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW x','17','3','4',''),
 ('dead-arithmetic','BESTOW a\nBESTOW a / b','7','0','7',''),
]
# Verify compound hand expectations: 9/4+9%3+9/2+9%1=6; local: 17/3+17%3=7; 7/2+7%2=4; 4/1=4.
(out/'prefix.json').write_text(json.dumps([dict(name=n,source=source(body),args=[a,b],want=want,code=code) for n,body,a,b,want,code in pre],indent=2)+'\n')
print('pairs',len(rows),'matrix',len(vals)**2,'random',i,'zero divisors',sum(r[3] is None for r in rows),'prefix',len(pre))

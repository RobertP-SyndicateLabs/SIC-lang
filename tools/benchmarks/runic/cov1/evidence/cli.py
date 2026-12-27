import json,pathlib,subprocess,sys,tempfile,signal,time
sys.set_int_max_str_digits(0)
root=pathlib.Path(sys.argv[1]).resolve()
cand=(root/'candidate-cli').resolve();base=(root/'baseline-cli').resolve()
fixture=root/'repo/compiler/testdata/cov1'
records=[]
def invoke(binary,route,source,*args):
 p=subprocess.run([str(binary),route,str(source),*args],capture_output=True,timeout=20)
 return p.returncode,p.stdout.decode(),p.stderr.decode()
for name in ('quotient','remainder'):
 path=fixture/(name+'.sic')
 for a,b in [(7,3),(-7,3),(7,-3),(-7,-3),(0,-1),(-(1<<63),-1),((1<<65536)-1,3),(-((1<<65536)-1),-3),(7,0),(0,0)]:
  q=abs(a)//abs(b) if b else 0
  if b and (a<0)!=(b<0):q=-q
  r=a-b*q
  ac=invoke(cand,'runic',path,'Compute',str(a),str(b))
  bc=invoke(base,'runic',path,'Compute',str(a),str(b))
  assert bc[0]==1 and bc[1]=='' and 'unsupported: operator' in bc[2]
  if b==0:assert ac[0]==1 and ac[1]=='' and ':7:8: C1-R010: INTEGER division by zero' in ac[2],ac
  else:assert ac==(0,str(q if name=='quotient' else r)+'\n',''),ac
  records.append(dict(name=name,a_bits=abs(a).bit_length(),a_sign=(a>0)-(a<0),b=b,candidate_status=ac[0],baseline_status=bc[0],result_sha=__import__('hashlib').sha256(ac[1].encode()).hexdigest(),refusal=ac[2].split(': C1-')[-1] if ac[0] else ''))
# Canonical default workflow remains exact on separately authored source.
with tempfile.TemporaryDirectory() as d:
 p=pathlib.Path(d)/'workflow.sic';p.write_text('''LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL COVWhole.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
SAY: -7 / 3
SAY: -7 % 3
CEASE WORK.
''')
 assert invoke(cand,'run',p)==invoke(base,'run',p)==(0,'-2\n-1\n','')
 p.write_text('''LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL COVCancel.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
REPEAT WHILE b > 0:
a BECOMES a / 1
CEASE REPEAT
BESTOW a
CEASE WORK.
WORK MAIN:
CEASE WORK.
''')
 assert (res:=invoke(cand,'runic',p,'Compute','1','1'))[0]==1 and not res[1] and 'C1-R001' in res[2],res
 observed=False
 for delay in (.025,.015,.008):
  with subprocess.Popen([str(cand),'runic',str(p),'Compute',str(1<<16384),'1'],stdout=subprocess.PIPE,stderr=subprocess.PIPE) as proc:
   time.sleep(delay)
   if proc.poll() is None:proc.send_signal(signal.SIGINT)
   o,e=proc.communicate(timeout=20)
   if proc.returncode==130 and not o and b'C1-R018' in e:
    observed=True;break
   assert not o and proc.returncode in (1,130,-signal.SIGINT),(proc.returncode,o,e)
 assert observed,'asynchronous cancellation not observed'
print(json.dumps(records,indent=2))
print('COV1_CLI_PASS 20 new cases, 20 old subset refusals, canonical workflow parity, live quotient budget refusal, live quotient cancellation')

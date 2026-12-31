#!/usr/bin/env python3
import pathlib,subprocess,sys,tempfile,json
sic,base,repo,monitor=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
def go(bin,*args,stdin=None):return subprocess.run([str(bin),*map(str,args)],input=stdin,capture_output=True,timeout=30)
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Combined.\nMODE CHANT.\nPROFILE CIVIL.\n'
def admitted(p):
 r=go(sic,'analyze','--canonical',p);assert r.returncode==0,r
def refused(cmd,p,*args,stdin=None):
 r=go(sic,cmd,p,*args,stdin=stdin)
 assert r.returncode!=0 and not r.stdout,(cmd,r)
 return r
with tempfile.TemporaryDirectory() as td:
 d=pathlib.Path(td);p=d/'subject.sic'
 n=0
 # Typed arithmetic runner must never fallback into canonical data functionality.
 for expr in ('INTEGER(DECIMAL("1"))','UNPACKU8(PACKU8(1))','BYTECOUNT(OCTETS("00"))','COUNT (FIELD("x",1))'):
  p.write_text(head+'WORK Parent MUST YIELD INTEGER:\nBESTOW '+expr+'\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n')
  admitted(p)
  for route in ('runic','runic-nested','runic-typed-research'):
   refused(route,p,'Parent');n+=1
 # Both streaming profiles refuse byte operations before consuming malformed rows.
 source=(repo/'examples/stream_sum.sic').read_text()
 for expr in ('BYTECOUNT(OCTETS("00"))','COUNT (FIELD("wire",HEXTEXT(OCTETS("00"))))'):
  p.write_text(source.replace('SIGIL sum BE EXTRACT','SIGIL unused BE '+expr+'\nSIGIL sum BE EXTRACT',1));admitted(p)
  for route in ('stream','stream-data-preview'):
   q=refused(route,p,stdin=b'invalid json\n')
   assert b'excludes WORK Accumulate' in q.stderr,q;n+=1
 # No extension of the renewal subset through ordinary data/byte execution.
 for expr in ('BYTECOUNT(OCTETS("00"))','COUNT (FIELD("x",1))'):
  p.write_text(monitor.read_text().replace('SIGIL threshold BE 300000','SIGIL unused BE '+expr+'\nSIGIL threshold BE 300000'))
  # CHECK can refuse profile; ordinary execution and both explicit renewal
  # routes must have zero observations, accepted events or journal effects.
  for route in ('run','renewal-preview'):
   q=go(sic,route,p);assert q.returncode and b'free memory' not in q.stdout and b'STARTING BIG JOB' not in q.stdout,q;n+=1
  j=d/('journal'+str(n));q=go(sic,'renewal-convergence-research',p,j,'16')
  assert q.returncode and not j.exists() and b'free memory' not in q.stdout and b'STARTING BIG JOB' not in q.stdout,q;n+=1
 # Both current streaming routes preserve existing ordinary stream behavior.
 p.write_text(source);expected=go(base,'stream',p,stdin=b'{"amount":2}\n{"amount":3}\n')
 assert expected.returncode==0 and expected.stdout==b'5\n'
 for route in ('stream','stream-data-preview'):
  q=go(sic,route,p,stdin=b'{"amount":2}\n{"amount":3}\n')
  assert q.returncode==0 and q.stdout==expected.stdout and not q.stderr,q
 print('COMBINED_CROSS_ROUTE_PASS',n,'required refusals and 2 preserved stream successes')

#!/usr/bin/env python3
"""Independent exact Python oracle for the actual SIC CLI; no SIC algorithm imitation."""
import pathlib,sys,subprocess,tempfile,random,json,hashlib
sic=pathlib.Path(sys.argv[1]).resolve(); base=pathlib.Path(sys.argv[2]).resolve()
root=pathlib.Path(sys.argv[3]).resolve()
root.mkdir(exist_ok=False)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Systems.\nMODE CHANT.\nPROFILE CIVIL.\n'
rows=[]
def run(body,want=None,code=None,old=False):
 p=root/'probe.sic'
 p.write_text(header+'WORK MAIN:\n'+body+'\nCEASE WORK.\n')
 r=subprocess.run([sic,'run',p],capture_output=True)
 if code is None: assert r.returncode==0 and r.stdout.decode()==want,(body[:160],r.returncode,r.stderr,r.stdout[:200],want[:200])
 else: assert r.returncode and not r.stdout and code.encode() in r.stderr,(body[:160],r.returncode,r.stdout,r.stderr)
 if old:
  prior=subprocess.run([base,'run',p],capture_output=True)
  assert (r.returncode,r.stdout,r.stderr)==(prior.returncode,prior.stdout,prior.stderr),(body[:100],prior.stderr,r.stderr)
 rows.append({'source_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'status':r.returncode,'stdout_sha256':hashlib.sha256(r.stdout).hexdigest(),'expected_code':code})
 return r
rng=random.Random(527);count=0
for width in (8,16,32,64):
 for signed in (False,True):
  lo=-(1<<(width-1)) if signed else 0
  hi=(1<<(width-1))-1 if signed else (1<<width)-1
  for order in ('big','little') if width!=8 else ('big',):
   suffix=('I' if signed else 'U')+str(width)+('BE' if order=='big' else 'LE')*(width!=8)
   values=[lo,lo+1,-1 if signed else 1,0,1,hi-1,hi]+[rng.randint(lo,hi) for _ in range(121)]
   lines=[];expected=[]
   for n in values:
    wire=n.to_bytes(width//8,order,signed=signed)
    lines.extend((f'SAY: HEXTEXT(PACK{suffix}({n}))',f'SAY: UNPACK{suffix}(OCTETS("{wire.hex()}"))'))
    expected.extend((wire.hex(),str(int.from_bytes(wire,order,signed=signed))))
   run('\n'.join(lines),'\n'.join(expected)+'\n');count+=len(expected)
   for n in (lo-1,hi+1):
    run(f'SAY: HEXTEXT(PACK{suffix}({n}))',code='C1-R003')
   for size in (width//8-1,width//8+1):
    run(f'SAY: UNPACK{suffix}(OCTETS("{bytes(size).hex()}"))',code='C1-R003')
print('SYS1_CLI_NUMERIC_ORACLE_PASS',count,'conversions; 56 width/range refusals')
lines=[];expected=[]
for _ in range(256):
 v=rng.randbytes(rng.randint(0,96)); w=rng.randbytes(rng.randint(0,24)); cut=rng.randint(0,len(v))
 for expr,ans in [(f'HEXTEXT(TAKEBYTES(OCTETS("{v.hex()}"),{cut}))',v[:cut].hex()),(f'HEXTEXT(DROPBYTES(OCTETS("{v.hex()}"),{cut}))',v[cut:].hex()),(f'HEXTEXT(JOINBYTES(OCTETS("{v.hex()}"),OCTETS("{w.hex()}")))',(v+w).hex()),(f'BYTECOUNT(OCTETS("{v.hex()}"))',str(len(v))),(f'BYTEEQUAL(OCTETS("{v.hex()}"),OCTETS("{w.hex()}"))', str(v==w).lower())]:
  lines.append('SAY: '+expr);expected.append(ans)
run('\n'.join(lines),'\n'.join(expected)+'\n')
print('SYS1_CLI_COLLECTION_ORACLE_PASS',len(expected))
for invalid in ('0','0g',' 0','0x','a\u0660','😀','AA 0','xx'):
 run(f'SAY: BYTECOUNT(OCTETS("{invalid}"))',code='C1-R003')
for i in (-1,3,2**70):
 run(f'SAY: BYTECOUNT(TAKEBYTES(OCTETS("ff00"),{i}))',code='C1-R003')
run('SAY: BYTECOUNT(OCTETS("'+'ab'*65536+'"))','65536\n')
run('SAY: BYTECOUNT(OCTETS("'+'ab'*65537+'"))',code='C1-R001')
run('SAY: BYTECOUNT(JOINBYTES(OCTETS("'+'00'*65536+'"),OCTETS("ff")))',code='C1-R001')
print('SYS1_CLI_RESOURCE_AND_INVALID_PASS 14')
for name in ('bytes','octets','hextext','bytecount','takebytes','dropbytes','joinbytes','byteequal','packu8','unpacki8','packi64be','unpacku32le'):
 for n in (name,name.upper()):
  run(f'SIGIL {n} BE 3\n{n} BECOMES 7\nSAY: {n}', '7\n',old=True)
print('SYS1_CLI_CONTEXTUAL_PARITY_PASS 24')
# A benign sample record: ASCII magic M1, 16-bit big-endian sensor identifier,
# signed 32-bit little-endian temperature delta, unsigned 64-bit cumulative count.
# No external hardware or actuators. Host supplies a literal synthetic frame.
p=root/'binary-record.sic';p.write_text((pathlib.Path(__file__).parent/'binary-record.sic').read_text())
r=subprocess.run([sic,'run',p],capture_output=True)
assert r.returncode==0 and not r.stderr and r.stdout==b'4d31\n42\n-2\n100\n4d31002afeffffff0000000000000064\n4d3100\n16\ntrue\nfalse\n',r
# Both named Runic routes must refuse a BYTES-containing selected WORK.
for route in ('runic','runic-nested'):
 r=subprocess.run([sic,route,p,'ParseTemp','1'],capture_output=True)
 assert r.returncode and not r.stdout,r
print('SYS1_CLI_BINARY_RECORD_AND_RUNIC_REFUSAL_PASS')
(root/'rows.jsonl').write_text(''.join(json.dumps(x,separators=(',',':'))+'\n' for x in rows))
print('SYS1_CLI_ORACLE_PASS',len(rows),hashlib.sha256((root/'rows.jsonl').read_bytes()).hexdigest())

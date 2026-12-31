#!/usr/bin/env python3
"""Exhaustive 8-bit wire/value correspondence in both sign domains."""
import pathlib,sys,subprocess
sic=pathlib.Path(sys.argv[1]).resolve();p=pathlib.Path(sys.argv[2]).resolve()
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL OctetsFullDomain.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'
lines=[];expected=[]
for signed in (False,True):
 suffix='I8' if signed else 'U8'
 for i in range(256):
  wire=bytes([i]);value=int.from_bytes(wire,'big',signed=signed)
  lines.extend((f'SAY: UNPACK{suffix}(OCTETS("{wire.hex()}"))', f'SAY: HEXTEXT(PACK{suffix}({value}))'))
  expected.extend((str(value), value.to_bytes(1,'big',signed=signed).hex()))
p.write_text(header+'\n'.join(lines)+'\nCEASE WORK.\n')
r=subprocess.run([sic,'run',p],capture_output=True)
assert r.returncode==0 and not r.stderr and r.stdout.decode()=='\n'.join(expected)+'\n',r.stderr
print('SYS1_FULL_OCTET_DOMAIN_PASS',len(expected))

#!/usr/bin/env python3
"""Verify the CLI control distinguishes omitted manuscript obligations."""
import json,pathlib,subprocess,sys,tempfile
exe,source,data=map(pathlib.Path,sys.argv[1:])
exe,source,data=exe.resolve(),source.resolve(),data.resolve()
first=json.loads(data.open('rb').readline())
def run(source,row):
 p=subprocess.run([str(exe),'stream',str(source)],input=json.dumps(row).encode()+b'\n',capture_output=True,timeout=30)
 assert p.returncode==1 and p.stdout==b'',p
 return p.stderr
with tempfile.TemporaryDirectory() as d:
 path=pathlib.Path(d)/'mutant.sic'
 a=first.copy();a['extra']=0
 assert b'unexpected_member' in run(source,a)
 path.write_text(source.read_text().replace('DISCERN rebuilt DOES NOT EQUAL row:', 'DISCERN FALSE:'))
 assert b'missing_case' in run(path,a)
 print('MUTANT omitted-row-shape detected')
 b=json.loads(json.dumps(first));b['expected']['span']['Start']['Line']=888
 assert b'outcome_mismatch' in run(source,b)
 path.write_text(source.read_text().replace('DISCERN actual DOES NOT EQUAL expected:', 'DISCERN FALSE:'))
 assert b'missing_case' in run(path,b)
 print('MUTANT omitted-outcome-agreement detected')
print('APP2_MUTANTS_PASS 2')

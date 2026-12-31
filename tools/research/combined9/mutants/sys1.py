#!/usr/bin/env python3
import json,pathlib,subprocess,sys
repo,out=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
out.mkdir()
test_file=repo/'compiler/sys1_supplement_test.go'
supplement=pathlib.Path(__file__).parent/'supplement_test.go.in'
mutants=[
 ('signed-lower-bound','compiler/canonical_bytes.go','n.Cmp(lower) < 0','n.Cmp(lower) <= 0','WidthAndBoundary|BinaryRecord'),
 ('signed-decode','compiler/canonical_bytes.go','if spec.Signed && wire[0]&0x80 != 0 {','if false && spec.Signed && wire[0]&0x80 != 0 {','WidthAndBoundary|BinaryRecord'),
 ('little-endian-decode','compiler/canonical_bytes.go','if spec.Little {\n\t\treverseByteWire(wire)\n\t}\n\tn :=','if false && spec.Little {\n\t\treverseByteWire(wire)\n\t}\n\tn :=','BinaryRecord'),
 ('byte-ceiling','compiler/canonical_bytes.go','const canonicalMaxBytes = 65536','const canonicalMaxBytes = 65535','SupplementOwnershipAndMetadata'),
 ('skip-bulk-polls','compiler/canonical_bytes.go','\t\t\tcheck()\n\t\t\tend := min(i+bytePollStride, len(a.s))','\t\t\tend := min(i+bytePollStride, len(a.s))','ResourcesAndCancellation'),
 ('skip-protected-precheck','compiler/canonical_consequence_admission.go',' ||\n\t\texpression.Kind == canonical.ByteOperationExpression','','ProtectionAndObservation'),
 ('retain-slice-alias','compiler/canonical_bytes.go','valueFromBytes(cloneByteParts(check, part))','valueFromBytes(part)','SupplementOwnershipAndMetadata'),
 ('omit-observation-consequence','compiler/observation_resource_consequence.go',', canonical.ByteOperationExpression','', 'SupplementOwnershipAndMetadata'),
]
for name,path,old,new,witness in mutants:
 src=repo/path;s=src.read_text();assert s.count(old)==1,(name,s.count(old))
 replacement=out/(name+'.go');replacement.write_text(s.replace(old,new))
 overlay=out/(name+'.json');overlay.write_text(json.dumps({'Replace':{str(src):str(replacement),str(test_file):str(supplement.resolve())}}))
 p=subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v','-run','^TestSYS1('+witness+')$','./compiler'],cwd=repo,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=110)
 (out/(name+'.log')).write_text(p.stdout)
 assert p.returncode==1 and '--- FAIL: TestSYS1' in p.stdout and '[build failed]' not in p.stdout,(name,p.returncode,p.stdout)
 replacement.unlink();overlay.unlink()
 print('SYS1_MUTANT_CAUGHT',name,flush=True)
print('SYS1_MUTANTS_PASS',len(mutants))

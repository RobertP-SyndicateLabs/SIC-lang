#!/usr/bin/env python3
import pathlib,sys,json,subprocess
repo,out=map(lambda p:pathlib.Path(p).resolve(),sys.argv[1:])
out.mkdir()
M=[
 ('and-polarity','cov4_evaluator.go','if !isTrue(v) {','if isTrue(v) {','TestCOV4Mixed'),
 ('or-polarity','cov4_evaluator.go','if isTrue(v) {','if !isTrue(v) {','TestCOV4TypedShapes'),
 ('not-identity','cov4_evaluator.go','valueFromBoolean(!isTrue(pop()))','valueFromBoolean(isTrue(pop()))','TestCOV4Mixed'),
 ('equality-invert','cov4_evaluator.go','equal == (op.Kind == 18)','equal != (op.Kind == 18)','TestCOV4TypedShapes'),
 ('false-literal','cov4_evaluator.go','valueFromBoolean(false)','valueFromBoolean(true)','TestCOV4TypedShapes'),
 ('mutation-poll','cov4_evaluator.go','if err := e.lifetime.err(); err != nil {\n\t\t\t\te.fail("C1-R018", span, err)\n\t\t\t}','// omit mutation lifetime checkpoint','TestCOV4Mixed'),
 ('post-call-poll','cov4_evaluator.go','e.checkLifetime(span)\n\t\t\tpending.phase = 3','pending.phase = 3','TestCOV4Mixed'),
 ('wrong-capture','cov4_evaluator.go','bind(int(pending.capture-1), pending.result.typedValue())','bind(int(pending.capture-1), valueFromBoolean(false))','TestCOV4Mixed'),
 ('typed-join','cov4_records.go','if !reflect.DeepEqual(*old, s) {','if false && !reflect.DeepEqual(*old, s) {','TestCOV4FlowMutants'),
]
for name,file,old,new,pattern in M:
 src=repo/'compiler'/file;data=src.read_text();assert data.count(old)==1,(name,data.count(old));path=out/(name+'.go');path.write_text(data.replace(old,new,1));over=out/(name+'.json');over.write_text(json.dumps({'Replace':{str(src):str(path)}}))
 p=subprocess.run(['go','test','-vet=off','-overlay',str(over),'-count=1','-run','^'+pattern+'$','./compiler'],cwd=repo,capture_output=True,text=True,timeout=240)
 log=p.stdout+p.stderr
 (out/(name+'.log')).write_text(log)
 assert p.returncode!=0 and '--- FAIL: '+pattern in log and '[build failed]' not in log,(name,log[:1000])
 print('COV4_EXECUTED_MUTANT_CAUGHT',name,flush=True)
print('COV4_MUTANTS_PASS',len(M))

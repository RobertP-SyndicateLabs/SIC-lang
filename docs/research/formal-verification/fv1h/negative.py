#!/usr/bin/env python3
"""Mutate only disposable files; require real theorem/test failure, not build failure."""
import os,pathlib,subprocess,sys
mode=sys.argv[1];work=pathlib.Path(sys.argv[2]).resolve();out=pathlib.Path(sys.argv[3]).resolve()
if mode=='lean':
 src=(work/'FV1h.lean').read_text()
 pre,body=src.split('def recordStmt (cap',1);body,tail=body.split('theorem statement_correspondence',1)
 variants={
  'mutation-poll':('bindRun (poll (some s)) fun _ =>\n      pureRun (some (store f p v))','bindRun (pureRun ()) fun _ =>\n      pureRun (some (store f p v))'),
  'branch-choice':('if c then recordStmt cap n yes f else recordStmt cap n no f','if c then recordStmt cap n no f else recordStmt cap n yes f'),
  'loop-guard-charge':('| n+1, .loopCheck s g x, f =>\n      bindRun (charge s) fun _ =>','| n+1, .loopCheck s g x, f =>\n      bindRun (pureRun ()) fun _ =>'),
 }
 for label,(a,b) in variants.items():
  assert body.count(a)==1
  path=work/'Broken.lean';path.write_text(pre+'def recordStmt (cap'+body.replace(a,b)+'theorem statement_correspondence'+tail)
  try:
   r=subprocess.run(['lean','Broken.lean'],cwd=work,capture_output=True,text=True)
   log=r.stdout+r.stderr;(out/f'negative-lean-{label}.log').write_text(log)
   assert r.returncode!=0 and 'error:' in log and ('unsolved goals' in log or 'Tactic' in log or 'Type mismatch' in log),log
   print('FV1H_PROOF_MUTANT_CAUGHT',label)
  finally:path.unlink(missing_ok=True)
elif mode=='go':
 path=work/'compiler'/'cov2c_evaluator.go';src=path.read_text()
 variants={
  'mutation-poll':('if err := e.lifetime.err(); err != nil {\n\t\t\t\te.fail("C1-R018", span, err)\n\t\t\t}', ''),
  'branch-choice':('if !condition {\n\t\t\t\tpc = int(op.B) - 1','if condition {\n\t\t\t\tpc = int(op.B) - 1'),
  'loop-guard-charge':('case 9: // r2Back\n\t\t\tpc = int(op.B) - 1','case 9: // r2Back\n\t\t\tpc = int(op.B)'),
 }
 for label,(a,b) in variants.items():
  assert src.count(a)==1
  path.write_text(src.replace(a,b))
  env=os.environ|{'FV1H_RECORDS':str(out/'mutation-records.jsonl'),'FV1H_OUTCOMES':str(out/'mutation-outcomes.jsonl')}
  try:
   r=subprocess.run(['go','test','-buildvcs=false','-pgo=off','-count=1','-run','^TestFV1hWitness$','-v','./compiler'],cwd=work,env=env,capture_output=True,text=True)
   log=r.stdout+r.stderr;(out/f'negative-go-{label}.log').write_text(log)
   assert r.returncode!=0 and '--- FAIL: TestFV1hWitness' in log and '[build failed]' not in log,log
   print('FV1H_RUNTIME_MUTANT_CAUGHT',label)
  finally:path.write_text(src)
else:raise AssertionError(mode)

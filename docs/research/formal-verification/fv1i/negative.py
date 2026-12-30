#!/usr/bin/env python3
"""Deliberate changes to disposable proof/evaluator files; require real failed proof/test, restore sources."""
import os,pathlib,subprocess,sys
mode=sys.argv[1];work=pathlib.Path(sys.argv[2]).resolve();out=pathlib.Path(sys.argv[3]).resolve()
if mode=='lean':
 src=(work/'FV1i.lean').read_text()
 pre,body=src.split('def recordStmt (cap',1);body,tail=body.split('theorem statement_correspondence',1)
 variants={
 'mutation-poll':('bindRun (poll (some s)) fun _ =>\n      pureRun (some (store f p v))','bindRun (pureRun ()) fun _ =>\n      pureRun (some (store f p v))'),
 'branch-choice':('if c then recordStmt cap n yes f else recordStmt cap n no f','if c then recordStmt cap n no f else recordStmt cap n yes f'),
 'loop-guard-charge':('| n+1, .loopCheck s g x, f =>\n      bindRun (charge s) fun _ =>','| n+1, .loopCheck s g x, f =>\n      bindRun (pureRun ()) fun _ =>'),
 'swap-arguments':('thenFrame (recordStmt cap n child (l,r))','thenFrame (recordStmt cap n child (r,l))'),
 'omit-post-poll':('bindRun (poll (some sp)) fun _ =>\n        bindRun (emit (.captured sp v))','bindRun (pureRun ()) fun _ =>\n        bindRun (emit (.captured sp v))'),
 }
 for label,(a,b) in variants.items():
  assert body.count(a)==1,(label,body.count(a))
  path=work/'Broken.lean';path.write_text(pre+'def recordStmt (cap'+body.replace(a,b)+'theorem statement_correspondence'+tail)
  try:
   r=subprocess.run(['lean','Broken.lean'],cwd=work,capture_output=True,text=True)
   log=r.stdout+r.stderr;(out/f'negative-lean-{label}.log').write_text(log)
   assert r.returncode!=0 and 'error:' in log and ('unsolved goals' in log or 'Tactic' in log or 'Type mismatch' in log),log
   print('FV1I_PROOF_MUTANT_CAUGHT',label)
  finally:path.unlink(missing_ok=True)
elif mode=='go':
 path=work/'compiler'/'cov2c_evaluator.go';src=path.read_text()
 variants={
 'mutation-poll':('if err := e.lifetime.err(); err != nil {\n\t\t\t\te.fail("C1-R018", span, err)\n\t\t\t}', ''),
 'branch-choice':('if !condition {\n\t\t\t\tpc = int(op.B) - 1\n\t\t\t}\n\t\tcase 30:', 'if condition {\n\t\t\t\tpc = int(op.B) - 1\n\t\t\t}\n\t\tcase 30:'),
 'loop-guard-charge':('case 9: // r2Back\n\t\t\tpc = int(op.B) - 1','case 9: // r2Back\n\t\t\tpc = int(op.B)'),
 'swap-arguments':('pending.result = e.invokeWithContext(target, pending.args, span, frame, nil, false)','pending.args[0], pending.args[1] = pending.args[1], pending.args[0]\n\t\t\tpending.result = e.invokeWithContext(target, pending.args, span, frame, nil, false)'),
 'omit-post-poll':('e.checkLifetime(span)\n\t\t\tpending.phase = 3','pending.phase = 3'),
 }
 for label,(a,b) in variants.items():
  assert src.count(a)==1,(label,src.count(a))
  path.write_text(src.replace(a,b))
  env=os.environ|{'FV1I_RECORDS':str(out/'mutation-records.jsonl'),'FV1I_OUTCOMES':str(out/'mutation-outcomes.jsonl')}
  try:
   r=subprocess.run(['go','test','-buildvcs=false','-pgo=off','-count=1','-run','^TestFV1iWitness$','-v','./compiler'],cwd=work,env=env,capture_output=True,text=True,timeout=180)
   log=r.stdout+r.stderr;(out/f'negative-go-{label}.log').write_text(log)
   assert r.returncode!=0 and '--- FAIL: TestFV1iWitness' in log and '[build failed]' not in log and 'panic:' not in log,log
   print('FV1I_RUNTIME_MUTANT_CAUGHT',label)
  finally:path.write_text(src)
else:raise AssertionError(mode)

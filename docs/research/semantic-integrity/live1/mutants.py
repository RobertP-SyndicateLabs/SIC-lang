#!/usr/bin/env python3
"""Run executable one-fault controls on a throwaway clone of exact LIVE.1.
No changes made to candidate. Exits STOP on unexpected build errors/timeouts.
"""
import pathlib, subprocess, sys, os
root=pathlib.Path(sys.argv[1]).resolve();out=pathlib.Path(sys.argv[2]).resolve();out.mkdir(parents=True,exist_ok=True)
packet=pathlib.Path(__file__).resolve().parent
paths={'live':root/'compiler/renewal_live.go','preview':root/'compiler/renewal_preview.go','cli':root/'cli/renewal_live.go'}
orig={k:p.read_text() for k,p in paths.items()}
overlay=root/'compiler/live_wakeup_overlay_test.go';assert not overlay.exists();overlay.write_bytes((packet/'wakeup_test.go.in').read_bytes())
controls=[
 ('ignore-retirement','live','case a.Generation != s.generation:', 'case false:', './compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('ignore-deadline','live','case now.Before(a.Accepted) || now.After(*a.Deadline):','case now.Before(a.Accepted):','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('ignore-future','live','case now.Before(a.Accepted) || now.After(*a.Deadline):','case now.After(*a.Deadline):','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('repeat-cursor','live','s.cursor++','s.cursor += 0','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('alias-claim-deadline','live','Deadline: cloneRenewalTime(a.Deadline)','Deadline: a.Deadline','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('alias-wait-deadline','live','r.Events[j].Deadline = cloneRenewalTime(r.Events[j].Deadline)','_ = r.Events[j].Deadline','./compiler','^TestLIVE1ProviderRefusalAndNoConsumer$'),
 ('skip-original-lifetime','live','s.ctx.Err(); err != nil','s.ctx.Err(); false','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('skip-reader-lifetime','live','ctx.Err(); err != nil','ctx.Err(); false','./compiler','^TestLIVE1ConsumerClockLifetimeAndCopy$'),
 ('omit-accept-lock','preview','if s.live != nil {\n\t\ts.live.mu.Lock()\n\t\tdefer s.live.mu.Unlock()\n\t}\n\te.checkLifetime(span)', 'e.checkLifetime(span)', './compiler','^TestLIVE1LockDelayExpiresAndCancel/expire$'),
 ('omit-accept-notification','preview','s.live.notifyLocked()','// notification omitted','./compiler','^TestLIVE1SupplementalWakeup$'),
 ('omit-generation-publication','preview','s.live.generation = s.report.Generations','// generation omitted','./compiler','^TestLIVE1ExactHistoricalBudget$'),
 ('ignore-short-write','cli','if n != len(data) {','if n < 0 {','./cli','^TestLIVE1TelemetryNoRetry/short-nil$'),
 ('retry-partial-write','cli','if err != nil {\n\t\treturn err\n\t}\n\tif n != len(data)', 'if err != nil {\n\t\t_, _ = stdout.Write(data)\n\t\treturn err\n\t}\n\tif n != len(data)', './cli','^TestLIVE1TelemetryNoRetry/partial-error$'),
]
try:
 selected=controls if len(sys.argv)==3 else [c for c in controls if c[0]==sys.argv[3]]
 assert selected
 for name,key,a,b,pkg,test in selected:
  src=orig[key];assert a in src,(name,a)
  # Cancel mutants remove both redundant checks; want proof of the logical predicate as a whole.
  if name=='skip-reader-lifetime':
   # Do not match the suffix of s.ctx.Err.
   changed=src.replace('if err := ctx.Err(); err != nil','if err := ctx.Err(); false')
   assert changed!=src
  else:
   changed=src.replace(a,b)
  paths[key].write_text(changed)
  try:
   run=subprocess.run(['go','test','-count=1','-v','-timeout=15s','-run',test,pkg],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=120)
   (out/(name+'.log')).write_bytes(run.stdout)
   assert run.returncode!=0 and b'--- FAIL: TestLIVE1' in run.stdout and b'[build failed]' not in run.stdout and b'panic: test timed out' not in run.stdout, (name,run.stdout.decode(errors='replace'))
   print('LIVE1_MUTANT_CAUGHT',name,flush=True)
  finally:
   paths[key].write_text(orig[key])
 print('LIVE1_MUTANTS_PASS' if len(sys.argv)==3 else 'LIVE1_SUPPLEMENTAL_MUTANT_PASS',len(selected),flush=True)
finally:
 for key,p in paths.items():p.write_text(orig[key])
 overlay.unlink()

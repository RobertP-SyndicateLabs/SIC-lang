#!/usr/bin/env python3
import pathlib,sys,subprocess,json
repo=pathlib.Path(sys.argv[1]).resolve();out=pathlib.Path(sys.argv[2]).resolve();out.mkdir()
supp=pathlib.Path(__file__).with_name('convergence_overlay_test.go.in').resolve()
# Overlay never modifies exact tree; each separately compiled fault must fail tested behavior.
cases=[
('final-claims-discarded','renewal_convergence.go','s.finalBase, s.finalPending = start, unread','s.finalBase, s.finalPending = start, nil; _ = unread; s.cursor = s.buffer.retired','FinalClaims'),
('final-retired-authority','renewal_convergence.go','case e.Generation != s.generation:','case false:','FinalClaims'),
('final-expired-authority','renewal_convergence.go','case now.Before(e.Accepted) || now.After(*e.Deadline):','case false:','FinalClaims'),
('visible-only-reservation','renewal_convergence.go','if len(b.pending) == cap(b.pending) {','if !s.visible {return true}; if len(b.pending) == cap(b.pending) {','LogicalSchedules'),
('visible-only-retirement','renewal_convergence.go','copy(b.pending, b.pending[n:])','nvisible:=0;for _,s:=range b.pending[:n]{if s.visible{nvisible++}};n=nvisible;copy(b.pending,b.pending[n:])','LogicalSchedules'),
('dependent-transfer-failure','renewal_convergence.go','if j.failAt == j.chunks+1 {','if j.failAt == j.chunks+1 && b.pending[0].visible {','ScheduledOptionalTransfer'),
('variable-width','renewal_convergence.go','_, err = writer.Write(buf)','_, err = writer.Write(buf[:convergenceTextOffset+len(b.pending[i].event.Text)])','ActualPairs'),
('omit-gap-count','renewal_convergence.go','s.gapVisible += visible','s.gapVisible += 0','OwnedClaims'),
('leak-silent-tail','renewal_preview.go','event.Text = ""','event.Text = strings.TrimSuffix(text,"\\n")','ScheduledOptionalTransfer'),
('ignore-expired-claim','renewal_convergence.go','case now.Before(e.Accepted) || now.After(*e.Deadline):','case false:','ClaimPredicates'),
('claim-refunds-capacity','renewal_convergence.go','s.advanceCursor(s.cursor + 1)\n\t\t\ts.mu.Unlock()','s.advanceCursor(s.cursor + 1)\n s.buffer.retire(1)\n\t\t\ts.mu.Unlock()','ClaimPredicates'),
('omit-final-drain','renewal_convergence.go','if s.journal.failure == nil && s.buffer.accepted > 0 {','if false {','BudgetAndLong'),
('ignore-transfer-failure','renewal_preview.go','e.fail("C1-R001", span, err)','_ = err','ActualPairs'),
]
if len(sys.argv)>3:cases=[x for x in cases if x[0]==sys.argv[3]];assert len(cases)==1
for name,fn,old,new,test in cases:
 p=repo/'compiler'/fn;src=p.read_text();assert src.count(old)==1,(name,src.count(old))
 c=out/(name+'.go');c.write_text(src.replace(old,new))
 ov=out/(name+'.json');ov.write_text(json.dumps({'Replace':{str(p):str(c),str(repo/'compiler/convergence_overlay_test.go'):str(supp)}}))
 log=out/(name+'.log')
 q=subprocess.run(['go','test','-overlay',str(ov),'-count=1','-v','-run','^TestCONVERGENCE'+test+'$','./compiler'],cwd=repo,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=90)
 log.write_bytes(q.stdout)
 caught=('--- FAIL: TestCONVERGENCE'+test).encode() in q.stdout
 if name=='ignore-transfer-failure':caught= caught or (b'=== RUN   TestCONVERGENCEActualPairs' in q.stdout and b'panic: logical slot unavailable after retirement' in q.stdout)
 assert q.returncode!=0 and caught and b'[build failed]' not in q.stdout,(name,q.returncode,q.stdout[-700:])
 print('CONVERGENCE_MUTANT_CAUGHT',name,test,flush=True)
print('CONVERGENCE_MUTANTS_PASS',len(cases))

"""Single-source overlays; successful compiling test failure is a detected fault.
No production source is edited. Keep every command exit/log and report."""
import json, pathlib, subprocess, sys, tempfile, re
root=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve();out.mkdir(parents=True,exist_ok=True)
controls=[
 ('per-site-clause','canonical/parser.go','result.RenewObservations = true','result.RenewObservations = false','TestFRESH7ContextualAndOrdinary'),
 ('omit-static-retirement','canonical/renewal.go','b[k] = renewalRetired','b[k] = renewalObserved','TestFRESH7StaticAdmission'),
 ('allow-unequal-branches','canonical/renewal.go','if !slices.Equal(l, r) {','if !slices.Equal(l, r) && false {','TestFRESH7StaticAdmission'),
 ('allow-zero-divisor','canonical/renewal.go','x.Operator == OpDivide && n.Sign() != 0','x.Operator == OpDivide','TestFRESH7StaticAdmission'),
 ('ordinary-fallback','compiler/canonical_bridge.go','if canonical.HasRenewal(manuscript) {','if false && canonical.HasRenewal(manuscript) {','TestFRESH7NoOrdinaryFallback'),
 ('implicit-site-renewal','compiler/renewal_preview.go','if i.RenewObservations {','if true {','TestFRESH7MixedSitesAndTotality'),
 ('omit-scope-renewal','compiler/renewal_preview.go','s.newScope()\n\t}','_ = s // omitted renewal\n\t}','TestFRESH7MixedSitesAndTotality'),
 ('reset-budget','compiler/renewal_preview.go','e.observation = nil','e.steps = 0\n\t\te.observation = nil','TestFRESH7Budget'),
 ('omit-capacity','compiler/renewal_preview.go','len(s.report.Events) >= RenewalMaxEvents ||','false ||','TestFRESH7LifetimeAndCapacity'),
]
p='compiler/renewal_preview.go'
def run(name, file, replacements,test):
    original=(root/file).read_text();s=original
    for a,b in replacements:
        assert a in s,(name,a)
        s=s.replace(a,b,1)
    path=out/(name+'.go');path.write_text(s)
    ov=out/(name+'.json');ov.write_text(json.dumps({'Replace':{str(root/file):str(path)}}))
    r=subprocess.run(['go','test','-count=1','-short','-v','-overlay',str(ov),'-run','^'+test+'$','./compiler'],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (out/(name+'.log')).write_text(r.stdout)
    if r.returncode==0:return 'SURVIVED'
    if re.search(r'--- FAIL: '+test+r'\s',r.stdout) and not re.search(r'panic:|\[build failed\]',r.stdout):return 'CAUGHT'
    return 'INVALID'
results=[]
for name,file,a,b,test in controls:
    status=run(name,file,[(a,b)],test)
    results.append((name,status));print(name,status,flush=True)
orig=(root/p).read_text()
start=orig.index('func (s *renewalExecution) accept(');end=orig.index('func (s *renewalExecution) scopeValid()',start)
accept=orig[start:end]
for name,new in [
 ('omit-final-cancel', accept.replace('e.checkLifetime(span)','// omitted final cancellation')),
 ('omit-final-expiry',accept.replace('if err := observationPublicationError(e.lifetime.ctx); err != nil {','if err := observationPublicationError(e.lifetime.ctx); err != nil && false {').replace('if err := e.observation.freshnessAt(now); err != nil {','if err := e.observation.freshnessAt(now); err != nil && false {'))
]:
    status=run(name,p,[(accept,new)],'TestFRESH7LifetimeAndCapacity')
    results.append((name,status));print(name,status,flush=True)
assert all(s=='CAUGHT' for _,s in results),results
print('FRESH7_MUTANTS_PASS',len(results))

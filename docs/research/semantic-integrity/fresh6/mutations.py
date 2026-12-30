#!/usr/bin/env python3
import concurrent.futures,os,shutil,subprocess,sys,tempfile,re
from pathlib import Path
base,overlay,out=map(lambda x:Path(x).resolve(),sys.argv[1:4]);out.mkdir(parents=True,exist_ok=True);source=overlay.read_text()
M=[]
def add(n,t,o,v,c=1):M.append((n,t,[(o,v,c)]))
def direct(n,o,v):add(n,'TestFRESH6DirectAdmission/'+n,o,v)
def runtime(n,o,v):add('runtime-'+n,'TestFRESH6RuntimeGuards/'+n,o,v)
def inp(n,o,v):add('input-'+n,'TestFRESH6InputGuards/'+n,o,v)
direct('sealed',' || w.Sealed','')
direct('broad',' || w.BroadContext','')
direct('context',' || len(w.Context) != 0','')
direct('required-context',' || len(w.RequiredContext) != 0','')
direct('return-domain','\tif w.ReturnType != "" && !fresh6Type(w.ReturnType) {\n\t\treturn false\n\t}\n','')
direct('parameter-alter','p.ToAlter || ','')
direct('parameter-domain',' || !fresh6Type(p.Type)','')
add('first-observe','TestFRESH6Admission/no-observe',' && i.Expression.Kind == canonical.ObservationExpression','')
direct('protected-start',' && !i.Invisible','')
direct('ephemeral-start',' && !i.Ephemeral','')
direct('protected-body',' || ins.Invisible','')
direct('ephemeral-body','ins.Ephemeral || ','')
direct('unsupported-effect','case canonical.Establishment, canonical.Mutation, canonical.Communication, canonical.Suspension:','case canonical.Establishment, canonical.Mutation, canonical.Communication, canonical.Suspension, canonical.DiagnosticObservation:')
direct('identity-observation','case "memory.total", "memory.available",','case "source", "memory.total", "memory.available",')
direct('target-disabled',' || !targets[i.Name]','')
direct('invocation-seal',' || i.Seal != nil','')
direct('invocation-broad',' || i.BroadContext','')
direct('invocation-context',' || len(i.Context) != 0','')
direct('invocation-hidden',' || i.Invisible','')
direct('invocation-ephemeral',' || i.Ephemeral','')
direct('loop-capture',' || (loop && i.Capture != "")','')
direct('argument-count',' || len(i.Arguments) != len(w.Parameters)','')
direct('argument-expression','\t\tif !fresh6Expression(x) {\n\t\t\treturn false\n\t\t}\n','\t\t_ = x\n')
direct('loop-no-call','if calls != 1 {','if calls > 1 {')
direct('loop-two-calls','if calls != 1 {','if calls == 0 {')
direct('loop-local-binding','b.Kind != canonical.Mutation ||','(b.Kind != canonical.Mutation && b.Kind != canonical.Establishment) ||')
direct('loop-bad-guard','\t\t\tif !fresh6Expression(i.Expression) {\n\t\t\t\treturn 0, false\n\t\t\t}\n','')
direct('main-return','!permitReturn || ','')
direct('unknown-expression','\treturn false\n}\n\nfunc fresh6Body','\treturn true\n}\n\nfunc fresh6Body')
direct('main-nested-call','\t\tdefault:\n\t\t\treturn false','\t\tdefault:\n\t\t\tcontinue')

inp('age',' || auth.maximumAge <= 0','')
inp('provenance',' || (auth.provenance != "SIMULATED" && auth.provenance != "MEASURED")','')
inp('negative-limit',' || limit < 0','')
inp('oversize-limit',' || limit > canonicalMaxSteps','')
inp('no-invocation','return n, n > 0','return n, true')
runtime('not-attempted',' || !scope.attempted','')
runtime('no-acquisition',' || scope.acquired == 0','')
runtime('generation',' || scope.generation != s.generations','')
runtime('persistent-failure','\tif scope.failure != nil && scope.failure != errObservationStale {\n\t\treturn false\n\t}\n','')
runtime('missing-start','!start.IsZero() && ','')
runtime('missing-completion','!end.IsZero() && ','')
runtime('inverted-completion','!end.Before(start) && ','')
runtime('late-completion','!end.After(start.Add(scope.authorization.maximumAge)) && ','')
runtime('failed-memory',' && v.memoryFailure == nil','')
runtime('failed-thermal',' && v.thermalFailure == nil','')
runtime('active-control',' || e.controlObservation != nil','')
runtime('reachability',' || e.reachabilityObservation != nil','')
runtime('wrong-self','s.self != s || ','')
add('old-argument','TestFRESH6BoundedLoopAndArgument',' && v.observation == nil','')
add('scope-reuse','TestFRESH6RetiredReturn','requestObservationLifetime(e.lifetime, &s.auth)','e.lifetime')
add('budget-reset','TestFRESH6Loop','steps: e.steps','steps: 0')
add('renewal-cap','TestFRESH6BoundedLoopAndArgument','if s.renewals >= fresh6MaxRenewals {','if s.renewals > fresh6MaxRenewals {')
add('owner','TestFRESH6OwnershipAndAction',' || owner != s.owner','')
add('single-use','TestFRESH6ReturnAndFailure',' || s.consumed','')
add('old-frame-transfer','TestFRESH6RetiredReturn','!fresh6Independent(*entry.canonical, isInvisibleSigil(snapshot, name))','!fresh6Ordinary(*entry.canonical) || isInvisibleSigil(snapshot, name)')
add('totality-nonzero','TestFRESH6Dependencies/arithmetic-unsafe','n.sign() == 0','n.sign() >= 0')
add('totality-text-bound','TestFRESH6TotalDomainProof',' && len(x.Left.Value) <= canonicalMaxTextBytes-(sicIntegerMaxDecimalDigits+1)','')
add('totality-hidden','TestFRESH6TotalDomainProof','!isInvisibleSigil(owner.sigils, x.Value)','owner != nil')
add('erase-prior-reachability','TestFRESH6Dependencies/prior-reachability-survives','e.reachabilityObservation = before','e.reachabilityObservation = func(*observationMetadata)*observationMetadata{return nil}(before)')
add('omit-display-discharge','TestFRESH6Loop','if fresh6TotalDisplayWork(w) {','if false && fresh6TotalDisplayWork(w) {')
add('skip-loop-guard-charge','TestFRESH6Loop','\t\t\t\te.tick(i.Span)\n','')
M.append(('action-expiry','TestFRESH6OwnershipAndAction/expiry',[
 ('\tif err := e.observation.freshnessAt(now); err != nil {\n\t\treturn 0, err\n\t}\n','',-1),
 ('\tif err := observationPublicationError(e.lifetime.ctx); err != nil {\n\t\treturn 0, err\n\t}\n','',1)]))
M.append(('action-cancel','TestFRESH6OwnershipAndAction/cancel',[
 ('\te.checkLifetime(canonical.Span{})\n','',1),('\tif err := e.lifetime.err(); err != nil {\n\t\treturn 0, err\n\t}\n','',1)]))
if len(sys.argv)>4:
 labels=set(sys.argv[4:]);M=[m for m in M if m[0] in labels];assert {m[0] for m in M}==labels
def run(m):
 name,test,changes=m;mutated=source
 for old,new,count in changes:
  if old not in mutated:return name,'INVALID_EDIT',old
  mutated=mutated.replace(old,new,count)
 with tempfile.TemporaryDirectory(prefix='fresh6-mut-') as tmp:
  work=Path(tmp)/'work';shutil.copytree(base,work);(work/'compiler/fresh6_candidate_test.go').write_text(mutated)
  tests=test.split('/');pattern='^'+tests[0]+'$'+('/^'+tests[1]+'$' if len(tests)>1 else '')
  cmd=['go','test','-count=1']
  if name in ('skip-loop-guard-charge','budget-reset'):cmd+=['-v']
  p=subprocess.run(cmd+['-run',pattern,'./compiler'],cwd=work,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=os.environ)
  (out/(name+'.log')).write_text(p.stdout)
  if p.returncode==0:
   if name in ('skip-loop-guard-charge','budget-reset') and 'FRESH6_LOOP reads=5 generation=5 steps=78 events=6' not in p.stdout:
    return name,'CAUGHT_ORACLE','independent fixed schedule disagreed'
   return name,'SURVIVED',''
  if '--- FAIL: TestFRESH6' in p.stdout and 'panic:' not in p.stdout and 'build failed' not in p.stdout:return name,'CAUGHT',''
  return name,'INVALID_OR_PANIC',p.stdout[-300:].replace('\n',' ')
results=[]
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
 for f in concurrent.futures.as_completed([pool.submit(run,m) for m in M]):
  name,status,detail=f.result();results.append((name,status));print('FRESH6_MUTANT',name,status,detail,flush=True)
print('FRESH6_MUTATIONS attempted=%d assertion_caught=%d oracle_caught=%d survived=%d invalid=%d'%(len(results),sum(s=='CAUGHT' for _,s in results),sum(s=='CAUGHT_ORACLE' for _,s in results),sum(s=='SURVIVED' for _,s in results),sum(s.startswith('INVALID') for _,s in results)),flush=True)
if any(s.startswith('INVALID') for _,s in results):raise SystemExit(1)

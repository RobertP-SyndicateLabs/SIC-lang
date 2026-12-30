#!/usr/bin/env python3
"""Run independently modified research overlays; never touch the maintained tree."""
import concurrent.futures, os, pathlib, re, shutil, subprocess, sys, tempfile
from pathlib import Path
base, overlay, output = map(lambda x: Path(x).resolve(),sys.argv[1:4])
output.mkdir(parents=True,exist_ok=True)
original=overlay.read_text()
def only(old,new):
    return (old,new)
action_observation='\tif err := e.observation.freshnessAt(now); err != nil {\n\t\treturn 0, err\n\t}\n'
action_scope='\tif err := observationPublicationError(e.lifetime.ctx); err != nil {\n\t\treturn 0, err\n\t}\n'
mutants=[
 ("argument-dependency", "TestFRESH5Dependencies/alias-argument", [only(" && v.observation == nil","")]),
 ("argument-protection","TestFRESH5IsolatedGuards/protected-argument",[only(" && !tainted","")]),
 ("active-control","TestFRESH5IsolatedGuards/active-control-only",[only("\tif e.controlObservation != nil {\n\t\treturn errFresh5\n\t}\n","")]),
 ("reachability","TestFRESH5Dependencies/converged-control",[only("\tif e.reachabilityObservation != nil {\n\t\treturn errFresh5\n\t}\n","")]),
 ("old-expiry","TestFRESH5EarlyFailure",[only(" || !time.Now().After(deadline)","")]),
 ("old-generation","TestFRESH5IsolatedGuards/old-generation",[only(" || s.generation != 1","")]),
 ("old-completion","TestFRESH5IsolatedGuards/old-incomplete",[only(" || completed.IsZero() || completed.Before(started)","")]),
 ("old-provider","TestFRESH5IsolatedGuards/old-provider-failure",[only("\tif v.memoryFailure != nil || v.thermalFailure != nil {\n\t\treturn errFresh5\n\t}\n","")]),
 ("owner","TestFRESH5Ownership",[only(" || owner != c.owner","")]),
 ("single-use","TestFRESH5EarlyFailure",[only(" || c.consumed","")]),
 ("budget-reset","TestFRESH5Budget",[only("steps: e.steps","steps: 0")]),
 ("old-frame-transfer","TestFRESH5Dependencies/old-publication",[only("!fresh5Independent(*entry.canonical, isInvisibleSigil(snapshot, name))","!fresh5Ordinary(*entry.canonical) || isInvisibleSigil(snapshot, name)")]),
 ("reuse-scope","TestFRESH5Matrix",[only("requestObservationLifetime(e.lifetime, &c.auth)","e.lifetime")]),
 ("action-expiry","TestFRESH5ActionTime/expire-at-action",[only(action_observation,""),only(action_scope,"")]),
 ("action-cancel","TestFRESH5ActionTime/cancel-at-action",[only("\te.checkLifetime(canonical.Span{})\n",""),only("\tif err := e.lifetime.err(); err != nil {\n\t\treturn 0, err\n\t}\n","")]),
 ("prefix-single-use","TestFRESH5Budget",[only("\t\tc.consumed = true\n\t\treturn c, err","\t\treturn c, err")]),
 ("source-effect","TestFRESH5Admission/unsupported-scribe",[only("case canonical.Establishment, canonical.Mutation, canonical.Communication, canonical.Suspension:", "case canonical.Establishment, canonical.Mutation, canonical.Communication, canonical.Suspension, canonical.DiagnosticObservation:")]),
]
def run(item):
    label,test,changes=item
    mutated=original
    for old,new in changes:
        assert old in mutated,(label,old)
        # Reachability is checked twice independently; remove only the
        # earlier gate to demonstrate refusal before evaluating arguments.
        # Action-expiry removes all three equivalent checks as one fault
        # family, not three independent detected omissions.
        mutated=mutated.replace(old,new, -1 if label=="action-expiry" else 1)
    with tempfile.TemporaryDirectory(prefix="fresh5-mut-") as tmp:
        candidate=Path(tmp)/"work";shutil.copytree(base,candidate)
        path=candidate/"compiler/fresh5_candidate_test.go"
        path.write_text(mutated)
        p=subprocess.run(["go","test","-count=1","-run","^"+test.split('/')[0]+"$"+("/^"+test.split('/')[1]+"$" if '/' in test else ""), "./compiler"],cwd=candidate,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=os.environ)
        (output/(label+".log")).write_text(p.stdout)
        # Compilation errors or unhandled implementation panics do not
        # qualify as an intentionally caught semantic defect.
        if p.returncode==0 or "--- FAIL: TestFRESH5" not in p.stdout or "build failed" in p.stdout or "panic:" in p.stdout:
            raise RuntimeError(f"{label} not detected by ordinary test assertion: {p.stdout[-800:]}")
    return label
if len(sys.argv)>4:
    labels=set(sys.argv[4:])
    mutants=[m for m in mutants if m[0] in labels]
    assert {m[0] for m in mutants}==labels
results=[]
failures=[]
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
    tasks={pool.submit(run,item):item[0] for item in mutants}
    for f in concurrent.futures.as_completed(tasks):
        name=tasks[f]
        try:
            results.append(f.result())
            print("FRESH5_MUTANT_CAUGHT",name,flush=True)
        except Exception as e:
            failures.append(name)
            print("FRESH5_MUTANT_UNQUALIFIED",name,str(e),flush=True)
if failures:
    raise SystemExit("Unqualified mutants: "+", ".join(sorted(failures)))
print("FRESH5_MUTATION_PASS",len(results))

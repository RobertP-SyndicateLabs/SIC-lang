#!/usr/bin/env python3
import subprocess, pathlib, sys
overlay=pathlib.Path(sys.argv[1]).resolve()
repo=pathlib.Path(sys.argv[2]).resolve()
out=pathlib.Path(sys.argv[3]).resolve()
target=repo/'compiler/fresh4_candidate_test.go'
out.mkdir(exist_ok=True,parents=True)
base=overlay.read_text()
# Each substitution uniquely targets a guard or state-transfer defect.
mutants=[
 ("old-control"," || e.controlObservation != nil","", "TestFresh4CutNegatives/old-control"),
 ("old-value"," || entry.canonical.observation != nil","", "TestFresh4CutNegatives/old-value"),
 ("retired-history","c.parent.steps = child.steps","c.parent.steps = child.steps; c.parent.observation = nil","TestFresh4ActualFreshDecision"),
 ("budget-reset","steps: c.parent.steps, output: output","steps: 0, output: output","TestFresh4FailuresAndCumulativeBudget/7"),
 ("replay","if c.self != c || c.consumed {","if c.self != c {","TestFresh4FailuresAndCumulativeBudget/unexpired"),
 ("cancel-handoff","child.checkObservationPublication(checked.Works[0].Span)","", "TestFresh4HandoffAndSourceAdmission/cancel-handoff"),
 ("expiry-handoff","child.checkObservationPublication(checked.Works[0].Span)","", "TestFresh4HandoffAndSourceAdmission/expiry-handoff"),
 ("owner","c.self != c || ","", "TestFresh4HandoffAndSourceAdmission/foreign-owner"),
 ("ast"," || !reflect.DeepEqual(checked, c.manuscript)","", "TestFresh4CutNegatives/ast"),
]
try:
 for name,a,b,test in mutants:
    assert base.count(a)==1,(name,base.count(a))
    target.write_text(base.replace(a,b))
    p=subprocess.run(["go","test","-count=1","-v","-run", "^"+test+"$", "./compiler"],cwd=repo,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (out/(name+".log")).write_text(p.stdout)
    # A compilation or infrastructure failure is not a caught mutant.
    assert p.returncode!=0 and "--- FAIL:" in p.stdout and "[build failed]" not in p.stdout,(name,p.returncode,p.stdout)
    print("FRESH4_MUTANT_CAUGHT",name,flush=True)
finally:
 target.write_text(base)
assert target.read_bytes()==overlay.read_bytes()
print("FRESH4_MUTANT_RESTORATION_PASS")

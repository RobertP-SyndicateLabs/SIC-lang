#!/usr/bin/env python3
"""Executed one-change mutants; none modify checked repository files."""
import json,pathlib,subprocess,sys
repo,evidence=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
evidence.mkdir(parents=True,exist_ok=True)
mutants=[
 ("skip-silent-accounting","compiler/canonical_bridge.go","e.passage(branch.Body, newCanonicalFrame(frame))\n\t\t\t\t}()","// skip silent branch entirely\n\t\t\t\t}()","Budget"),
 ("leak-suppressed-text","compiler/renewal_preview.go","if !s.suppressDecisionActions {","if true {","Budget"),
 ("count-visible-not-slots","compiler/renewal_preview.go","if s.slots >= RenewalMaxEvents","if len(s.report.Events) >= RenewalMaxEvents","LifetimeCapacityAndProvider"),
 ("omit-silent-final-gates","compiler/renewal_preview.go","if s.beforeAccept != nil {","if s.suppressDecisionActions { s.slots++; return }; if s.beforeAccept != nil {","LifetimeCapacityAndProvider"),
 ("omit-restore-suppression","compiler/canonical_bridge.go","defer func() { w.s.suppressDecisionActions = previous }()","_ = previous // omit restoration","Budget"),
 ("admit-unsafe-displays","canonical/renewal.go","if !renewalOrdinary(i) || i.Kind != Communication || !renewalDisplay(i.Expression, b) {","if !renewalOrdinary(i) || i.Kind != Communication {","MultipleActionsAndMixedSites"),
]
for name,filename,old,new,test in mutants:
    src=repo/filename
    text=src.read_text()
    assert text.count(old)==1,(name,text.count(old))
    path=evidence/(name+".go")
    path.write_text(text.replace(old,new))
    overlay=evidence/(name+".json")
    overlay.write_text(json.dumps({"Replace":{str(src):str(path)}}))
    run=subprocess.run(["go","test","-overlay",str(overlay),"-count=1","-v","-run","^TestFRESH8"+test+"$","./compiler"],cwd=repo,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=90)
    (evidence/(name+".log")).write_text(run.stdout)
    assert run.returncode==1 and ("--- FAIL: TestFRESH8"+test) in run.stdout and "[build failed]" not in run.stdout,(name,run.returncode,run.stdout)
    print("FRESH8_MUTANT_CAUGHT",name,test,flush=True)
    path.unlink();overlay.unlink()
print("FRESH8_MUTANTS_PASS",len(mutants))

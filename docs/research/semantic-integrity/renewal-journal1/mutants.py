#!/usr/bin/env python3
"""Source mutants; require an isolated clean candidate checkout."""
import pathlib,sys,subprocess
root=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve()
out.mkdir(exist_ok=True,parents=True)
assert not subprocess.check_output(["git","status","--porcelain"],cwd=root)
mutants=[
 ("retain-payload","compiler/renewal_journal.go","clear(*events)","// clear omitted","TestRenewalJournalOldRouteParity"),
 ("lose-prefix-count","compiler/renewal_journal.go","j.committed += len(*events)","j.committed += 0","TestRenewalJournalOldRouteParity"),
 ("wrong-previous-hash","compiler/renewal_journal.go","j.head, events}","strings.Repeat(\"0\",64), events}","TestRenewalJournalLong"),
 ("reset-quota","compiler/renewal_preview.go","s.journal.committed+len(s.report.Events) >= s.journal.options.maxEvents","len(s.report.Events) >= s.journal.options.maxEvents","TestRenewalJournalExactCutoffs"),
 ("ignore-transfer-failure","compiler/renewal_preview.go","panic(renewalJournalAbort{err})","_ = err","TestRenewalJournalFinalBoundary"),
 ("discard-tail-on-failure","compiler/renewal_journal.go",'j.failure = fmt.Errorf("renewal journal transfer: %w", err)','clear(*events)\n        *events=(*events)[:0]\n        j.failure = fmt.Errorf("renewal journal transfer: %w", err)',"TestRenewalJournalFinalBoundary"),
 ("omit-final-drain","compiler/renewal_preview.go","if journal != nil && journal.failure == nil {","if false && journal != nil && journal.failure == nil {","TestRenewalJournalOldRouteParity"),
 ("omit-chunk-drain","compiler/renewal_preview.go","if s.journal != nil && len(s.report.Events) == RenewalJournalChunkEvents {","if false && s.journal != nil && len(s.report.Events) == RenewalJournalChunkEvents {","TestRenewalJournalLong"),
 ("lose-exclusive-ownership","compiler/renewal_journal.go","os.Mkdir(options.directory, 0700)","os.MkdirAll(options.directory, 0700)","TestRenewalJournalAdmissionOwnership"),
 ("omit-final-lifetime","compiler/renewal_preview.go","e.checkLifetime(span)\n\tvar deadline","// omitted lifetime\n\tvar deadline","TestRenewalJournalFinalBoundary"),
]
# Lifetime has a redundant final check, so mutate BOTH checks inside accept
# as the contract is that cancellation after transfer but before acceptance
# must never append the next event.
mutants.append(("omit-final-freshness","compiler/renewal_preview.go",
 "if err := observationPublicationError(e.lifetime.ctx); err != nil {\n\t\t\te.fail(\"C1-R020\", span, err)\n\t\t}",
 "// omitted final scope publication check","TestRenewalJournalFinalBoundary"))
if len(sys.argv)>3: mutants=[m for m in mutants if m[0] in sys.argv[3:]]
for name,path,before,after,test in mutants:
    p=root/path
    original=p.read_text()
    assert original.count(before)==1,(name,before,original.count(before))
    modified=original.replace(before,after,1)
    if name=="omit-final-lifetime":
        target="e.checkLifetime(span)\n\ts.report.Events = append"
        assert modified.count(target)==1
        modified=modified.replace(target,"// omitted final lifetime\n\ts.report.Events = append")
    try:
        if name=="omit-final-freshness":
            target='if err := e.observation.freshnessAt(now); err != nil {\n\t\t\te.fail("C1-R020", span, err)\n\t\t}'
            assert modified.count(target)==1
            modified=modified.replace(target,"// omitted final timestamp check")
        p.write_text(modified)
        run=subprocess.run(["go","test","-count=1","-run",f"^{test}$","./compiler"],cwd=root,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
        (out/f"{name}.log").write_text(run.stdout)
        assert run.returncode!=0 and f"--- FAIL: {test}" in run.stdout and "build failed" not in run.stdout,(name,run.returncode,run.stdout[-1000:])
        print("MUTANT_EXECUTED_CAUGHT",name,flush=True)
    finally:p.write_text(original)
assert not subprocess.check_output(["git","status","--porcelain"],cwd=root)
print("RENEWAL_JOURNAL_MUTATIONS_PASS",len(mutants))

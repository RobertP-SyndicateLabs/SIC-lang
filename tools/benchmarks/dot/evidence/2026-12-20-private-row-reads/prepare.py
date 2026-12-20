from pathlib import Path
import subprocess,sys
here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
lane=sys.argv[2]
subprocess.run([sys.executable,"-B","-O",str(here.parent/"2026-12-19-prepared-compound-guard/prepare.py"),str(root),"overlay"],check=True)
if lane=="clean":sys.exit()
def patch(file,a,b):
    p=root/"compiler"/file
    s=p.read_text()
    if s.count(a)!=1:raise RuntimeError((file,a,s.count(a)))
    p.write_text(s.replace(a,b))
for name in ("private","private_test"):
    (root/"compiler"/("dot_row_"+name+".go")).write_bytes((here/(name+".go.txt")).read_bytes())
patch("storage.go","markerFree bool","markerFree bool\n dotOwnedRow bool // set at fresh row-frame construction, before passage executes")
patch("storage.go","""sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	sigils.mu.RUnlock()

	return entry, exists""","""if sigils.dotOwnedRow && sigils.markerFree {
        return sigils.lookupLocked(name)
    }
    sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	sigils.mu.RUnlock()

	return entry, exists""")
patch("storage.go","""sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	protected := false""","""if sigils.dotOwnedRow && sigils.markerFree {
        entry,exists:=sigils.lookupLocked(name)
        return entry,exists,false
    }
    sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	protected := false""")
patch("canonical_bridge.go","compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)",
      """compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
        dotPrivate := dotPrivateReads && needsFrame && !compactCapture && dotPrivateBody(instruction.Body)""")
patch("canonical_bridge.go","canonicalIterationStorage(frame, needsFrame, compactCapture),",
      "dotIterationStorage(frame, needsFrame, compactCapture, dotPrivate),")
if lane=="count":
    # Counters never enter timed builds.
    p=root/"compiler"/"storage.go"
    s=p.read_text()
    # The test uses a single executor. Count under a single guarded test
    # invocation; this disposable build is not for concurrent suites.
    a="return sigils.lookupLocked(name)"
    if s.count(a)!=1:raise RuntimeError("capture anchor")
    s=s.replace(a,"dotPrivateCaptures++\n "+a)
    a="entry,exists:=sigils.lookupLocked(name)"
    if s.count(a)!=1:raise RuntimeError("read anchor")
    s=s.replace(a,"dotPrivateVisibilityReads++\n "+a)
    # Counters have to be defined in the normal compiler package.
    p.write_text(s+"\nvar dotPrivateCaptures, dotPrivateVisibilityReads int\n")
    test=(here/"count_test.go.txt").read_text().replace("var dotPrivateCaptures, dotPrivateVisibilityReads int\n","")
    (root/"compiler"/"dot_private_count_test.go").write_text(test)

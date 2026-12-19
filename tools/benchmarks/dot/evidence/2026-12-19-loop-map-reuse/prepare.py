from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
clean,overlay=(Path(x).resolve(strict=True) for x in sys.argv[1:])
subprocess.run([sys.executable,str(here.parent/"2026-12-19-slots-clean-control/prepare.py"),
                str(clean),str(overlay)],check=True)
subprocess.run(["git","restore","--","compiler"],cwd=overlay,check=True)
p=overlay/"compiler"
for name in ("dot_slots.go","dot_slots_test.go"):
    (p/name).unlink()
q=p/"canonical_bridge.go"
s=q.read_text()
def patch(a,b):
    global s
    if s.count(a)!=1:raise SystemExit(f"unexpected loop anchor: {a!r}")
    s=s.replace(a,b)
patch("""compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
		for {""","""compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
        maybeReuse := dotSlotProbe && needsFrame && !compactCapture
        seen := 0
        reuse := false
        var reclaimed map[string]sigilEntry
		for {""")
patch("""result := e.passage(
				instruction.Body,
				canonicalIterationStorage(frame, needsFrame, compactCapture),
			)""","""if maybeReuse && seen<=16 {
                if seen==16 {reuse=dotLocalMapReusable(instruction.Body)}
                seen++
            }
            var active *canonicalFrame
            if reuse {
                active=dotLocalMapFrame(frame,reclaimed)
                reclaimed=nil
            } else { active=canonicalIterationStorage(frame,needsFrame,compactCapture) }
            result:=e.passage(instruction.Body, active)
            if reuse && !result.returned { reclaimed=dotReclaimLocalMap(active) }""")
q.write_text(s)
(p/"dot_map_reuse.go").write_bytes((here/"reuse.go.txt").read_bytes())

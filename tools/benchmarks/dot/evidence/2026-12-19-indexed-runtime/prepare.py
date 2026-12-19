from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
base,overlay=(Path(x).resolve(strict=True) for x in sys.argv[1:])
subprocess.run([sys.executable,str(here.parent/"2026-12-19-packed-slot-pairs/prepare.py"),
                str(base),str(overlay)],check=True)
p=overlay/"compiler"
def patch(file,a,b):
    q=p/file
    s=q.read_text()
    if s.count(a)!=1: raise SystemExit(f"unexpected {file} anchor: {a!r}")
    q.write_text(s.replace(a,b))

patch("canonical_bridge.go","type canonicalFrame struct {","type canonicalFrame struct {\n dotRowPlan *dotRowSlotPlan")
patch("canonical_bridge.go","smallLocals := dotSlotProbe && needsFrame && dotSmallLocalLoop(instruction.Body)",
"""var rowPlan *dotRowSlotPlan
        preparedRows := 0
        maybeIndex := dotSlotProbe && needsFrame && !compactCapture""")
patch("canonical_bridge.go","""result := e.passage(
				instruction.Body,
				dotIterationStorage(frame, needsFrame, compactCapture, smallLocals),
			)""","""if maybeIndex && preparedRows<=16 {
                if preparedRows==16 { rowPlan=dotPlanRowSlots(instruction.Body) }
                preparedRows++
            }
            var active *canonicalFrame
            if rowPlan!=nil {active=dotIndexedFrame(frame,rowPlan)} else {
                active=canonicalIterationStorage(frame,needsFrame,compactCapture)
            }
            result:=e.passage(instruction.Body,active)""")
patch("canonical_bridge.go","entry, exists, protected := readSigilBinding(current.sigils, expression.Value)",
      "entry, exists, protected := dotReadIndexedRef(current, expression)")
patch("canonical_control_admission.go","""_, exists, protected := readSigilBinding(
				current.sigils,
				expression.Value,
			)""","_, exists, protected := dotReadIndexedRef(current, expression)")
patch("storage_compact.go","used  uint8","used  uint8\n named bool")
patch("storage_compact.go","""var free *compactSigilPair""","""if table.compact.named {
            for p:=table.compact;p!=nil;p=p.next {
                for i:=range p.slots {
                    if key!="" && p.slots[i].name==key {
                        p.slots[i].value=entry
                        p.used|=1<<i
                        return
                    }
                }
            }
            table.materializeLocked()
            table.entries[key]=entry
            return
        }
        var free *compactSigilPair""")
(p/"dot_index.go").write_bytes((here/"index.go.txt").read_bytes())

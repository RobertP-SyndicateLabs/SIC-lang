from pathlib import Path
import sys

src = Path(sys.argv[1]).resolve(strict=True)/"compiler"
p = src/"canonical_bridge.go"
s = p.read_text()
anchor = "privateReads := e.ownsCheckedTree && needsFrame && !compactCapture && privateIterationBody(instruction.Body)"
if s.count(anchor)!=1:
    raise ValueError("private iteration setup changed")
s = s.replace(anchor, anchor+"""
        rowSlots := privateReads && privateCompactRowEligible(instruction.Body)
""")
anchor = "privateIterationStorage(frame, needsFrame, compactCapture, privateReads)"
if s.count(anchor)!=1:
    raise ValueError("iteration storage call changed")
p.write_text(s.replace(anchor,"dotIterationStorage(frame, needsFrame, compactCapture, privateReads, rowSlots)"))

p = src/"canonical_private_iteration.go"
s=p.read_text()
anchor="return &canonicalFrame{parent: parent, sigils: newCompactIterationSigilTable()}"
if s.count(anchor)!=1:
    raise ValueError("private compact table placement changed")
p.write_text(s.replace(anchor,"""f := canonicalIterationStorage(parent, needs, compact)
        f.sigils.privateIteration = true
        return f""")+"""
// Keep the no-local and tiny cases on maintained storage. The private
// allow-list is evaluated separately, before this sizing choice.
func privateCompactRowEligible(body []canonical.Instruction) bool {
    count := 0
    for i := range body {
        if body[i].Kind == canonical.Establishment {
            count++
        }
    }
    return count >= 3 && count <= 5
}

func dotIterationStorage(frame *canonicalFrame, needs, compact, private, rowSlots bool) *canonicalFrame {
    if rowSlots {
        return &canonicalFrame{parent: frame, sigils: newCompactIterationSigilTable()}
    }
    return privateIterationStorage(frame, needs, compact, private)
}
""")
p=src/"dot_private_compact_test.go"
s=p.read_text().replace("privateIterationStorage(parent, true, false, true)", "dotIterationStorage(parent, true, false, true, true)")
p.write_text(s)

from pathlib import Path
import sys

here = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve(strict=True)
compiler = root / "compiler"
review = here.parent / "2026-12-19-small-int-dispatch"

def replace(p, old, new):
    s = p.read_text()
    if s.count(old) != 1:
        raise SystemExit(f"unexpected anchor in {p.name}: {old!r}")
    p.write_text(s.replace(old, new))

# Keep both timed modes in the same explicit-slot layout. The base mode
# retains the normal fresh map-backed iteration frame selection.
replace(compiler / "storage.go", "compact    *[2]compactSigilSlot", "compact    []compactSigilSlot")
replace(compiler / "storage_compact.go", "table.env.compact = &table.slots", "table.env.compact = table.slots[:]")
p = compiler / "canonical_bridge.go"
replace(p, "compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)",
        """compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
        smallLocals := dotSlotProbe && needsFrame && dotSmallLocalLoop(instruction.Body)""")
replace(p, "canonicalIterationStorage(frame, needsFrame, compactCapture),",
        "dotIterationStorage(frame, needsFrame, compactCapture, smallLocals),")
(compiler/"dot_slots.go").write_bytes((here/"slots.go.txt").read_bytes())
(compiler/"dot_slots_test.go").write_bytes((here/"slots_test.go.txt").read_bytes())

# Re-use the integer campaign's end-to-end bounded/lifetime comparator,
# not its integer fast path or unit test.
s=(review/"small_int_test.go.txt").read_text()
start=s.index("func TestDotSmallIntBoundaries(")
end=s.index("type smallExecution", start)
s=(s[:start]+s[end:]).replace('\n\t"math"','').replace('\n\t"math/rand"','')
s=s.replace("dotSmallIntProbe","dotSlotProbe").replace("SIC_SMALL_MODE","SIC_SLOT_MODE")
s=s.replace("TestDotSmallIntExecutionParity","TestDotSlotExecutionParity")
(compiler/"dot_slots_execution_test.go").write_text(s)
for d, name in [("2026-12-19-capacity-profile","dot_capacity_profile_test"),("2026-12-19-policy-row-profile","row_profile_test")]:
    (compiler/(name+".go")).write_bytes((here.parent/d/(name+".go.txt")).read_bytes())

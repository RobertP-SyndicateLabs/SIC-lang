from pathlib import Path
import subprocess
import sys

here = Path(__file__).resolve().parent
clean, overlay = (Path(v).resolve(strict=True) for v in sys.argv[1:])
subprocess.run([sys.executable, str(here.parent/"2026-12-19-slots-clean-control/prepare.py"),
                str(clean), str(overlay)], check=True)

def replace(name, old, new):
    p = overlay/"compiler"/name
    s = p.read_text()
    if s.count(old) != 1:
        raise SystemExit(f"unexpected anchor in {p.name}: {old!r}")
    p.write_text(s.replace(old, new))

replace("storage.go", "compact    []compactSigilSlot", "compact    *compactSigilPair")
replace("storage.go", """snapshot := newSigilTableWithCapacity(len(sigils.compact))
		snapshot.markerFree = sigils.markerFree
		for _, slot := range sigils.compact {
			if slot.used {
				snapshot.entries[slot.name] = slot.value
			}
		}""", """snapshot := newSigilTableWithCapacity(sigils.compact.count())
		snapshot.markerFree = sigils.markerFree
		sigils.compact.copyTo(snapshot.entries, false)""")
replace("storage.go", """for _, slot := range sigils.compact {
			if slot.used {
				count++
			}
		}""", "count = sigils.compact.count()")
replace("storage_compact_test.go", "compact.compact[0].used || compact.compact[1].used", "compact.compact.used != 0")
replace("dot_slots.go", "slots [6]compactSigilSlot", "pairs [3]compactSigilPair")
replace("dot_slots.go", "t.env.compact = t.slots[:]", """t.pairs[0].next = &t.pairs[1]
	t.pairs[1].next = &t.pairs[2]
	t.env.compact = &t.pairs[0]""")
(overlay/"compiler/storage_compact.go").write_bytes((here/"storage_compact.go.txt").read_bytes())
for root in (clean,overlay):
    (root/"compiler/dot_layout_size_test.go").write_bytes((here/"layout_size_test.go.txt").read_bytes())
(overlay/"compiler/dot_pair_test.go").write_bytes((here/"pair_test.go.txt").read_bytes())

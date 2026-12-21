from pathlib import Path
import sys
root = Path(sys.argv[1]).resolve(strict=True)/"compiler"
here = Path(__file__).resolve().parent

def replace(file, a, b, n=1):
    p=root/file
    s=p.read_text()
    if s.count(a)!=n:
        raise ValueError((file,a,s.count(a),n))
    p.write_text(s.replace(a,b))

(root/"storage_compact.go").write_bytes((here/"compact.go.txt").read_bytes())
replace("storage.go", "compact    []compactSigilSlot", "compact    *compactSigilSlots")
replace("storage.go", "len(sigils.compact)", "sigils.compact.count()")
replace("storage.go", "for _, slot := range sigils.compact {", "for i, n := 0, sigils.compact.count(); i < n; i++ {\n            slot := sigils.compact.at(i)", 2)
replace("storage.go", "snapshot.entries[slot.name] = slot.value", "snapshot.entries[slot.name] = slot.entry()")
replace("storage_compact_test.go", "compact.compact[0].used || compact.compact[1].used", "compact.compact.at(0).used || compact.compact.at(1).used")
replace("dot_private_compact_test.go", "len(sigil.compact)", "sigil.compact.count()")

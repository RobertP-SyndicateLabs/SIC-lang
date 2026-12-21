from pathlib import Path
import sys

root = Path(sys.argv[1]).resolve(strict=True)
lane = sys.argv[2]
if lane not in {"layout", "private"}:
    raise ValueError(lane)

def replace(name, old, new):
    p = root/"compiler"/name
    s = p.read_text()
    if s.count(old) != 1:
        raise RuntimeError((name, old))
    p.write_text(s.replace(old, new))

replace("storage.go", "compact    *[2]compactSigilSlot", "compact    []compactSigilSlot")
replace("storage_compact.go", "table.env.compact = &table.slots", "table.env.compact = table.slots[:]")
if lane == "private":
    replace("storage_compact.go", "// lookupLocked requires", """// Scratch trial: five in-object slots for private synchronous rows.
type compactIterationSigilEnvironment struct {
    env sigilEnvironment
    slots [5]compactSigilSlot
}

func newCompactIterationSigilTable() sigilTable {
    table := new(compactIterationSigilEnvironment)
    table.env.compact = table.slots[:]
    table.env.markerFree = true
    table.env.privateIteration = true
    return &table.env
}

// lookupLocked requires""")
    replace("canonical_private_iteration.go", "\tf := canonicalIterationStorage(parent, needs, compact)\n"
            "\t// Never reclassify a parent or a capture frame as private.\n"
            "\tif private && needs && !compact {\n"
            "\t\tf.sigils.privateIteration = true\n"
            "\t}\n\treturn f",
            "\tif private && needs && !compact {\n"
            "\t\treturn &canonicalFrame{parent: parent, sigils: newCompactIterationSigilTable()}\n"
            "\t}\n\treturn canonicalIterationStorage(parent, needs, compact)")

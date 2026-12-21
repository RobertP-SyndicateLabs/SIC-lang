from pathlib import Path
import re
import sys

d=Path(sys.argv[1]).resolve(strict=True)/"compiler"
def update(name, old, new, count=1):
    path=d/name
    data=path.read_text()
    if data.count(old)!=count:
        raise ValueError((name,old,data.count(old),count))
    path.write_text(data.replace(old,new))

update("storage.go", "compact    []compactSigilSlot", "compact    *[]compactSigilSlot")
update("storage.go", "len(sigils.compact)", "len(*sigils.compact)")
update("storage.go", "range sigils.compact", "range *sigils.compact", 2)
for old in ("slots [2]compactSigilSlot","slots [5]compactSigilSlot"):
    update("storage_compact.go", old, old+"\n    view []compactSigilSlot")
update("storage_compact.go", "table.env.compact = table.slots[:]",
       "table.view = table.slots[:]\n    table.env.compact = &table.view", 2)
update("storage_compact.go", "range table.compact", "range *table.compact", 3)
update("storage_compact.go", "table.compact[", "(*table.compact)[", 4)
update("dot_private_compact_test.go", "len(sigil.compact)", "len(*sigil.compact)")
update("storage_compact_test.go", "compact.compact[", "(*compact.compact)[", 2)

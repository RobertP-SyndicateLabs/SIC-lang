import sys
from pathlib import Path
p=Path("compiler/conf3_test.go");s=p.read_text()
if sys.argv[1]=="stale": old="o.table.generation.Load() != o.generation || e.lifetime.err() != nil";new="e.lifetime.err() != nil"
elif sys.argv[1]=="replay": old="!o.live || o.consumed ||";new="!o.live ||"
else: raise SystemExit(1)
assert s.count(old)==1;p.write_text(s.replace(old,new))

from pathlib import Path
p=Path("compiler/canonical_bridge.go")
s=p.read_text()
n="\t\tvar result canonicalResult\n\t\tif e.runicNested != nil {"
assert s.count(n)==1
p.write_text(s.replace(n,"\t\tdefer conf3ObserveInvocation(e, work, frame)()\n\n"+n))

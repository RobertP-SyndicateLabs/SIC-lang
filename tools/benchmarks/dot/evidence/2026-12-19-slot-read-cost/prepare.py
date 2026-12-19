from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
clean,overlay=(Path(x).resolve(strict=True) for x in sys.argv[1:])
subprocess.run([sys.executable,str(here.parent/"2026-12-19-indexed-runtime/prepare.py"),
                str(clean),str(overlay)],check=True)
p=overlay/"compiler"
f=p/"dot_index.go"
s=f.read_text()
a=s.index("func dotReadIndexedRef")
b=s.index("t := frame.sigils",a)
c=s.index("\n\t\t}\n\t}\n\treturn readSigilBinding(frame.sigils",b)
inner=s[b:c].replace("\n\t\t\t","\n\t")
s=s[:a]+"""func dotReadIndexedRef(frame *canonicalFrame, x *canonical.Expression) (sigilEntry,bool,bool) {
    if p:=frame.dotRowPlan; p!=nil {
        if ordinal,hint:=p.sites[x];hint {
            return dotReadPreindexedRef(frame,x,ordinal)
        }
    }
    return readSigilBinding(frame.sigils,x.Value)
}

func dotReadPreindexedRef(frame *canonicalFrame, x *canonical.Expression, ordinal uint8) (sigilEntry,bool,bool) {
    """+inner+"""
    return readSigilBinding(frame.sigils,x.Value)
}
"""
f.write_text(s)
(p/"dot_slot_read_cost_test.go").write_bytes((here/"read_test.go.txt").read_bytes())
(p/"dot_index_behavior_test.go").write_bytes((here.parent/"2026-12-19-indexed-runtime/behavior_test.go.txt").read_bytes())

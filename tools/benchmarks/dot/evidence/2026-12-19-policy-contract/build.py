from pathlib import Path
import subprocess
import sys

d = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve(strict=True)
work = Path(sys.argv[2]).resolve(strict=True)
historical = d.parent / "2026-12-19-capacity-policy"
# Reuse the independently reviewed resident probe in disposable source files.
subprocess.run([sys.executable, str(historical / "build_probe.py"), str(root), str(work)], check=True)

def replace(s, old, new):
    if s.count(old) != 1:
        raise SystemExit(f"unexpected source anchor: {old!r}")
    return s.replace(old, new)

p = work / "capacity-main.go"
s = p.read_text()
s = replace(s, "Poll              int", "Poll              int\n\tRowLimit          int")
s = replace(s, "func releaseScaled(raw []byte)", "func releaseScaled(raw []byte, rowLimit int)")
s = replace(s, "for i := 1; i <= int(count); i++ {", """for i := 1; i <= int(count); i++ {
        if i > rowLimit {
            return "", "row_work_budget"
        }""")
s = replace(s, "releaseScaled(raw)", "releaseScaled(raw, c.RowLimit)")
p.write_text(s)
subprocess.run(["go", "build", "-buildvcs=false", "-o", str(work/"contract-probe"), str(p), str(work/"capacity-reference.go")], cwd=root, check=True)

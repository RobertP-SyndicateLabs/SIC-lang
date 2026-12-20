from pathlib import Path
import subprocess
import sys
here = Path(__file__).resolve().parent
root = Path(sys.argv[1])
mode = sys.argv[2]
prior = here.parent / "2026-12-19-operand-cost" / "prepare.py"
subprocess.run([sys.executable, "-B", "-O", str(prior), str(root), "count" if mode in ("count", "count-fast") else "clean"], check=True)
p = root / "compiler"
x = p / "canonical_consequence_admission.go"
src = x.read_text()

def replace_one(s, a, b):
    if s.count(a) != 1:
        raise RuntimeError(a)
    return s.replace(a, b)

anchor = "if canonicalUnsupportedProtectedLogical(expression, frame) {"
if mode == "overlay":
    x.write_text(replace_one(src, anchor, "if (!dotCompoundMode || !dotOrdinaryCompoundGuard(expression, frame)) && canonicalUnsupportedProtectedLogical(expression, frame) {"))
    for name in ("guard.go", "guard_test.go"):
        (p / ("dot_compound_" + name)).write_bytes((here / (name + ".txt")).read_bytes())
elif mode in ("count", "count-fast"):
    x.write_text(replace_one(src, anchor, "dotOperands.inLogical = true\n\t"+anchor))
    if mode == "count-fast":
        x.write_text(replace_one(x.read_text(), anchor, "if !dotOrdinaryCompoundGuard(expression, frame) && canonicalUnsupportedProtectedLogical(expression, frame) {"))
        (p / "dot_compound_guard.go").write_bytes((here / "guard.go.txt").read_bytes())
    t = p / "dot_operand_counts_test.go"
    c = t.read_text()
    c = replace_one(c, "type dotOperandCounts struct {", """type dotOperandCounts struct {
    inLogical bool
    logicalSearches, logicalRepeats int
""")
    c = replace_one(c, "c.active = false", "c.active = false\n\tc.inLogical = false")
    c = replace_one(c, "c.protectionRootSearches++", """c.protectionRootSearches++
        if c.inLogical {
            c.logicalSearches++
            if c.p[name] { c.logicalRepeats++ }
        }""")
    c = replace_one(c, "c := dotOperands\n", """c := dotOperands
        if c.logicalSearches > c.protectionRootSearches || c.logicalRepeats > c.protectionRepeats {
            t.Fatal("bad logical attribution")
        }
        t.Logf("%s logical_searches=%d logical_repeats=%d", key, c.logicalSearches, c.logicalRepeats)
""")
    t.write_text(c)
elif mode != "clean":
    raise RuntimeError(mode)

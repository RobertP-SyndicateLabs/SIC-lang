from pathlib import Path
import sys

here = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve(strict=True)
compiler = root / "compiler"
p = compiler / "canonical_bridge.go"
s = p.read_text()
old = """right := e.expressionValue(expression.Right, frame, tainted)

	if left.kind == valueFraction || right.kind == valueFraction {"""
new = """right := e.expressionValue(expression.Right, frame, tainted)

    if dotSmallIntProbe && !*tainted && left.kind == valueInteger &&
        right.kind == valueInteger && left.i.large == nil && right.i.large == nil {
        if v, ok := dotSmallIntBinary(op, left.i.small, right.i.small); ok {
            return v
        }
    }

	if left.kind == valueFraction || right.kind == valueFraction {"""
if s.count(old) != 1:
    raise SystemExit("unexpected binary evaluator anchor")
p.write_text(s.replace(old, new))
for source, target in [
    (here / "small_int.go.txt", "dot_small_int.go"),
    (here / "small_int_test.go.txt", "dot_small_int_test.go"),
    (here.parent / "2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt", "dot_capacity_profile_test.go"),
    (here.parent / "2026-12-19-policy-row-profile/row_profile_test.go.txt", "dot_row_profile_test.go"),
]:
    (compiler / target).write_bytes(source.read_bytes())

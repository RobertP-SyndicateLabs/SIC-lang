from pathlib import Path
import sys

root = Path(sys.argv[1])
lane = sys.argv[2]
def patch(path, old, new):
    p = root / path
    s = p.read_text()
    if s.count(old) != 1:
        raise RuntimeError("wrong baseline in " + path)
    p.write_text(s.replace(old, new))

patch("canonical/ast.go", "consequenceRoute uint8", "consequenceRoute uint8\n\tintegerArithmeticChunk bool")
patch("canonical/validate.go",
    'v.requireType(right, "INTEGER", e.Right.Span)\n\t\t\treturn "BOOLEAN"\n\n\t\tcase OpAnd',
    '''v.requireType(right, "INTEGER", e.Right.Span)
            if depth == 0 && left == "INTEGER" && right == "INTEGER" && e.Operator == OpGreaterEqual {
                e.integerArithmeticChunk = isIntegerArithmeticChunk(e)
            }
            return "BOOLEAN"

        case OpAnd''')
p = root/"canonical/ast.go"
with p.open("a") as f:
    f.write("""
    // HasIntegerArithmeticChunk is a fact about this tree at validation.
    // It is not authority to execute code from a caller-owned tree.
    func (e *Expression) HasIntegerArithmeticChunk() bool {
        return e.integerArithmeticChunk
    }

    func isIntegerArithmeticChunk(root *Expression) bool {
        atom := func(e *Expression) bool {
            return e != nil && (e.Kind == ReferenceExpression || e.Kind == IntegerExpression)
        }
        sub := root.Left
        if sub == nil || sub.Kind != BinaryExpression || sub.Operator != OpSubtract {
            return false
        }
        mul := sub.Left
        return mul != nil && mul.Kind == BinaryExpression && mul.Operator == OpMultiply &&
            atom(mul.Left) && atom(mul.Right) && atom(sub.Right) && atom(root.Right)
    }
""")
if lane != "plan":
    p = root/"compiler/canonical_bridge.go"
    baseline = p.read_text()
    patch("compiler/canonical_bridge.go",
        "outcome.value = e.expressionValue(expression, frame, &outcome.tainted)",
        """if e.ownsCheckedTree && expression.HasIntegerArithmeticChunk() {
            outcome.value = e.evalOwnedArithmeticChunk(expression, frame, &outcome.tainted)
        } else {
            outcome.value = e.expressionValue(expression, frame, &outcome.tainted)
        }""")
    extra = Path(__file__).with_name("chunk.go.txt").read_text()
    if lane == "audit":
        extra = extra.replace("// dot-hit", "dotChunkHits++") + "\nvar dotChunkHits int\n"
    result = p.read_text() + extra
    start = "func (e *canonicalExecutor) expressionValue("
    end = "// protectedPassage separates"
    if baseline.split(start)[1].split(end)[0] != result.split(start)[1].split(end)[0]:
        raise RuntimeError("shared walk changed")
    p.write_text(result)

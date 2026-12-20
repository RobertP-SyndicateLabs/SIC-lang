from pathlib import Path
import sys

p = Path(sys.argv[1]) / "compiler/canonical_bridge.go"
lane = sys.argv[2]
s = p.read_text()
def replace(old, new):
    global s
    if s.count(old) != 1:
        raise RuntimeError("unexpected baseline source: " + old[:70])
    s = s.replace(old, new)
replace(
    "right := e.expressionValue(expression.Right, frame, tainted)\n\n\tif left.kind",
    """right := e.expressionValue(expression.Right, frame, tainted)
    return e.binaryOperands(expression, left, right, tainted)
}

func (e *canonicalExecutor) binaryOperands(expression *canonical.Expression, left, right sicValue, tainted *bool) sicValue {
    op := expression.Operator
    if left.kind""",
)
if lane in ("chunk", "audit"):
    replace(
        "case canonical.BinaryExpression:\n\t\treturn e.binary(expression, frame, tainted)",
        """case canonical.BinaryExpression:
        if expression.Operator == canonical.OpGreaterEqual && e.ownsCheckedTree {
            if sub, mul := chunkShape(expression); sub != nil {
                return e.evalArithmeticChunk(expression, sub, mul, frame, tainted)
            }
        }
        return e.binary(expression, frame, tainted)""",
    )
    extra = Path(__file__).with_name("chunk.go.txt").read_text()
    if lane == "audit":
        extra = extra.replace("// dot-hit", "dotChunkHits++")
        extra += "\nvar dotChunkHits int\n"
    s += extra
p.write_text(s)

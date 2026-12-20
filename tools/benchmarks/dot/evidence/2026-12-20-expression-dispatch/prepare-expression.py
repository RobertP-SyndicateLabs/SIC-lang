"""Keep short-circuit protection inspection in the logical operator path."""
from pathlib import Path
import sys

p=Path(sys.argv[1])/"compiler/canonical_bridge.go"
s=p.read_text()
before="""	fixedProtectedLogical := canonicalProtectedLogical(expression, frame)
	left := e.expressionValue(expression.Left, frame, tainted)
"""
after="""	// Only AND and OR can take the fixed protected short-circuit path.
	// For logical operators, inspect the same live dependency before
	// evaluating either operand, just as in the reference path.
	var fixedProtectedLogical bool
	if op := expression.Operator; op == canonical.OpAnd || op == canonical.OpOr {
		fixedProtectedLogical = canonicalProtectedLogical(expression, frame)
	}
	left := e.expressionValue(expression.Left, frame, tainted)
"""
if s.count(before)!=1:
    raise RuntimeError("expected exactly one binary dispatch site")
p.write_text(s.replace(before,after))

"""No runtime edits outside the disposable experiment."""
import sys
from pathlib import Path

p = Path(sys.argv[1])/"compiler/canonical_bridge.go"
s = p.read_text()
old = """		e.expressionObservation = combineObservationMetadata(parent, e.expressionObservation)
	}()

	value := e.expressionValueCore(expression, frame, tainted)
	e.retainExpressionConsequence(expression, e.expressionObservation)
"""
new = """		child := e.expressionObservation
		if child == nil {
			e.expressionObservation = parent
			return
		}
		e.expressionObservation = combineObservationMetadata(parent, child)
	}()

	value := e.expressionValueCore(expression, frame, tainted)
	// Nil means no dependency. For this identity case we have no
	// continuation metadata to retain and no publication state to update.
	// The enclosing accumulator is still restored by the defer.
	if e.expressionObservation == nil && value.observation == nil {
		return value
	}
	e.retainExpressionConsequence(expression, e.expressionObservation)
"""
if s.count(old) != 1:
    raise RuntimeError("expected unique expression accumulator")
p.write_text(s.replace(old,new))

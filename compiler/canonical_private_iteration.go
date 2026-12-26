package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// Only isolated synchronous bodies use the private read lane. This is
// an allow-list, not an inference that arbitrary WORK cannot escape.
func privateIterationBody(body []canonical.Instruction) bool {
	left := 192
	return privateIterationPassage(body, 4, &left)
}
func privateIterationPassage(body []canonical.Instruction, depth int, remaining *int) bool {
	if depth == 0 {
		return false
	}
	for i := range body {
		x := &body[i]
		*remaining--
		if *remaining < 0 || x.Invisible || x.Ephemeral || x.BroadContext ||
			x.Seal != nil || x.Altar != nil || len(x.Arguments) != 0 || len(x.Context) != 0 ||
			len(x.Body) != 0 || len(x.Recovery) != 0 || x.Capture != "" {
			return false
		}
		switch x.Kind {
		case canonical.Establishment, canonical.Mutation, canonical.Failure:
			if len(x.Branches) != 0 || !privateIterationExpression(x.Expression, 16, remaining) {
				return false
			}
		case canonical.Conditional:
			for _, b := range x.Branches {
				*remaining--
				if *remaining < 0 || (b.Condition != nil && !privateIterationExpression(b.Condition, 16, remaining)) ||
					!privateIterationPassage(b.Body, depth-1, remaining) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}
func privateIterationExpression(x *canonical.Expression, depth int, remaining *int) bool {
	if x == nil || depth == 0 {
		return false
	}
	*remaining--
	if *remaining < 0 {
		return false
	}
	switch x.Kind {
	case canonical.IntegerExpression, canonical.TextExpression, canonical.BooleanExpression, canonical.ReferenceExpression:
		return x.Left == nil && x.Right == nil
	case canonical.StructuredExtractionExpression:
		return privateIterationExpression(x.Left, depth-1, remaining) && privateIterationExpression(x.Right, depth-1, remaining)
	case canonical.BinaryExpression:
		switch x.Operator {
		case canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply, canonical.OpDivide, canonical.OpRemainder,
			canonical.OpEqual, canonical.OpNotEqual, canonical.OpLess, canonical.OpLessEqual, canonical.OpGreater, canonical.OpGreaterEqual,
			canonical.OpAnd, canonical.OpOr:
			return privateIterationExpression(x.Left, depth-1, remaining) && privateIterationExpression(x.Right, depth-1, remaining)
		}
	}
	return false
}
func privateIterationStorage(parent *canonicalFrame, needs, compact, private bool) *canonicalFrame {
	f := canonicalIterationStorage(parent, needs, compact)
	// Never reclassify a parent or a capture frame as private.
	if private && needs && !compact {
		f.sigils.privateIteration = true
	}
	return f
}

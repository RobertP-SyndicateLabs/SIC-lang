package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// Conservatively identify admitted expressions whose success
// may determine continuation. This is not a totality or timing proof.
func observationExpressionCanAffectContinuation(expression *canonical.Expression) bool {
	if expression == nil {
		return false
	}
	switch expression.Kind {
	case canonical.FractionExpression,
		canonical.ExactIntegerExpression,
		canonical.TextRealizationExpression,
		canonical.TextOperationExpression,
		canonical.JSONRefinementExpression,
		canonical.JSONInterpretationExpression,
		canonical.JSONInscriptionExpression,
		canonical.StructuredExtractionExpression, canonical.CollectionCountExpression, canonical.CollectionKeysExpression, canonical.CollectionMergeExpression, canonical.NativeDataExpression, canonical.ByteOperationExpression:
		return true
	case canonical.UnaryExpression:
		return expression.Operator == canonical.OpNegate
	case canonical.BinaryExpression:
		switch expression.Operator {
		case canonical.OpAdd, canonical.OpSubtract,
			canonical.OpMultiply, canonical.OpDivide, canonical.OpRemainder:
			return true
		}
	}
	return false
}

// Retain only evaluated operand dependencies, without renewing
// metadata or altering independent value identity.
func (e *canonicalExecutor) retainExpressionConsequence(
	expression *canonical.Expression, dependency *observationMetadata,
) {
	if dependency == nil {
		return
	}
	if observationExpressionCanAffectContinuation(expression) {
		e.retainObservationReachability(dependency)
	}
}

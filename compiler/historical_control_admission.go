package compiler

import "errors"

// Historical and canonical control share the protection metadata and
// the policy of rejecting unproved protected decisions before evaluation.
// Historical token inspection is intentionally conservative: it is not
// an AST, a totality proof, or a transitive invocation-effect analysis.
var errProtectedHistoricalControl = errors.New("protected control requires governed admission")

func historicalProtectedControlDependency(tokens []Token, sigils sigilTable) bool {
	for _, token := range tokens {
		if token.Type != TOK_IDENT {
			continue
		}
		binding := captureSigilBinding(sigils, token.Lexeme)
		if binding.existed && binding.hadInvisible {
			return true
		}
	}
	return false
}

// This initial compatibility guard conservatively rejects an expression
// containing division or remainder and a protected binding reference.
// It runs before operand evaluation, including both legacy policies.
// Public arithmetic and protected expressions without these operators
// retain their existing semantics.
var errProtectedHistoricalArithmetic = errors.New("protected arithmetic requires governed admission")

func historicalProtectedArithmeticDependency(tokens []Token, sigils sigilTable) bool {
	for _, token := range tokens {
		if token.Type == TOK_SLASH || token.Type == TOK_PERCENT {
			return historicalProtectedControlDependency(tokens, sigils)
		}
	}
	return false
}

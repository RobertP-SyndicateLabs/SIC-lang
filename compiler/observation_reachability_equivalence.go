package compiler

import (
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// observationEmptyConditionalEquivalent recognizes only
// a narrow candidate for logical continuation equivalence.
//
// The predicate is evaluated exactly once. All possible
// alternatives contain no executable instructions.
//
// This is a structural candidate, not an independent
// proof of successful predicate evaluation, host timing
// equivalence or publication authority.
func observationEmptyConditionalEquivalent(
	instruction canonical.Instruction,
) bool {
	if instruction.Kind != canonical.Conditional {
		return false
	}

	branches := instruction.Branches

	if len(branches) == 0 || len(branches) > 2 {
		return false
	}

	first := branches[0]

	if first.Condition == nil ||
		first.Condition.Kind != canonical.ReferenceExpression ||
		first.Condition.Value == "" ||
		len(first.Body) != 0 {
		return false
	}

	if len(branches) == 2 {
		alternative := branches[1]

		if alternative.Condition != nil ||
			len(alternative.Body) != 0 {
			return false
		}
	}

	return true
}

// observationReachabilityDischargeCandidate derives a
// possible post-convergence obligation without modifying
// the enforced reachability accumulator.
//
// The caller must establish actual normal completion,
// successful BOOLEAN evaluation, and applicable logical
// resource equivalence before supplying qualified=true.
//
// This function is intentionally not a runtime bypass.
func observationReachabilityDischargeCandidate(
	incoming *observationMetadata,
	retained *observationMetadata,
	qualified bool,
) *observationMetadata {
	if qualified {
		return incoming
	}

	return combineObservationMetadata(
		incoming,
		retained,
	)
}

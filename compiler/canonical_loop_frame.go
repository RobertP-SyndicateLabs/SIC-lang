package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// canonicalLoopNeedsFrame proves only that the body cannot use its own
// lexical frame. Mutation resolves an existing binding and writes through
// its owner; it never creates a local binding, lifetime, or context. Empty
// bodies also need no frame, but still use the normal iteration checkpoints.
// Any other instruction retains a newly allocated child on each iteration.
func canonicalLoopNeedsFrame(body []canonical.Instruction) bool {
	for i := range body {
		if body[i].Kind != canonical.Mutation {
			return true
		}
	}
	return false
}

func canonicalIterationFrame(parent *canonicalFrame, needsFrame bool) *canonicalFrame {
	if needsFrame {
		return newCanonicalFrame(parent)
	}
	return parent
}

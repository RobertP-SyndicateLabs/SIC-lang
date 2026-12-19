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

// A loop that captures one WORK result and otherwise only mutates existing
// bindings can use the existing compact table for its fresh local scope.
// The payload and even a later protection marker fit the slot budget;
// the normal spill and snapshot mechanisms remain available.
func canonicalCompactCaptureLoop(body []canonical.Instruction) bool {
	if len(body) < 2 || body[0].Kind != canonical.Invocation || body[0].Capture == "" {
		return false
	}
	for i := 1; i < len(body); i++ {
		if body[i].Kind != canonical.Mutation {
			return false
		}
	}
	return true
}

func canonicalIterationStorage(parent *canonicalFrame, needsFrame, compact bool) *canonicalFrame {
	if compact {
		return &canonicalFrame{parent: parent, sigils: newCompactSigilTable()}
	}
	return canonicalIterationFrame(parent, needsFrame)
}

package compiler

import (
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// realizeInvocationContext installs selected immutable representations
// into an independent invocation environment. The caller is consulted
// only after invocation admission; no caller ownership or lifetime
// state is installed in the destination.
func (e *canonicalExecutor) realizeInvocationContext(
	dst, caller *canonicalFrame,
	work *canonical.Undertaking,
	selections []canonical.ContextReference,
	span canonical.Span,
) {
	if len(selections) != len(work.Context) {
		e.fail("C1-R005", span, fmt.Errorf("context selection count mismatch"))
	}
	if len(selections) == 0 {
		return
	}
	if caller == nil {
		e.fail("C1-R005", span, fmt.Errorf("missing contextual caller"))
	}

	required := make(map[string]string, len(work.Context))
	for _, dependency := range work.Context {
		if _, exists := required[dependency.Name]; exists {
			e.fail("C1-R002", dependency.Span, fmt.Errorf("duplicate contextual dependency"))
		}
		required[dependency.Name] = dependency.Type
	}
	dst.context = make(map[string]bool, len(selections))

	for _, selection := range selections {
		kind, exists := required[selection.Name]
		if !exists {
			e.fail("C1-R005", selection.Span, fmt.Errorf("undeclared or duplicate contextual selection"))
		}
		if _, _, exists := dst.resolve(selection.Name); exists {
			e.fail("C1-R002", selection.Span, fmt.Errorf("duplicate contextual binding"))
		}

		// Resolve lexical identity and capture representation plus
		// protection coherently at the owning storage boundary.
		var binding bindingSnapshot
		for current := caller; current != nil; current = current.parent {
			binding = captureSigilBinding(current.sigils, selection.Name)
			if binding.existed {
				break
			}
		}
		if !binding.existed || binding.entry.canonical == nil {
			e.fail("C1-R004", selection.Span, fmt.Errorf("missing typed contextual binding"))
		}
		if !canonicalValueMatches(*binding.entry.canonical, kind) {
			e.fail("C1-R003", selection.Span, fmt.Errorf("contextual binding type mismatch"))
		}

		bindInvocationParameter(
			dst.sigils, selection.Name, binding.entry, binding.hadInvisible,
		)
		dst.context[selection.Name] = true
		delete(required, selection.Name)
	}
}

// canonicalContextSnapshot preserves contextual read-only classification
// when CHAMBER or CHOIR materializes a detached lexical environment.
func canonicalContextSnapshot(frame *canonicalFrame) map[string]bool {
	var result map[string]bool
	for current := frame; current != nil; current = current.parent {
		for name := range current.context {
			if owner, _, exists := frame.resolve(name); exists && owner == current {
				if result == nil {
					result = make(map[string]bool)
				}
				result[name] = true
			}
		}
	}
	return result
}

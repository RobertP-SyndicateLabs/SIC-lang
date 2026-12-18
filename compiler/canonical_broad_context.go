package compiler

import (
	"fmt"
	"strings"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// broadInvocationContext constructs a detached candidate environment.
// The caller's lexical chain must be exclusively computationally owned.
// Each storage snapshot captures payloads and markers coherently.
// This helper characterizes full lexical acquisition before typed admission.
func broadInvocationContext(caller *canonicalFrame) *canonicalFrame {
	dst := newCanonicalFrame(nil)
	seen := make(map[string]bool)
	for current := caller; current != nil; current = current.parent {
		snapshot := snapshotSigilEntries(current.sigils)
		rangeSigilRepresentations(snapshot, func(name string, entry sigilEntry) {
			if strings.HasPrefix(strings.ToUpper(name), "__SIC_") ||
				strings.HasPrefix(name, sicInvisibleMetaPrefix) || seen[name] {
				return
			}
			// Record lexical precedence before filtering protection.
			seen[name] = true
			if !visibleEntryName(snapshot.entries, name) {
				return
			}
			bindInvocationParameter(dst.sigils, name, entry, false)
			if current.context[name] {
				if dst.context == nil {
					dst.context = make(map[string]bool)
				}
				dst.context[name] = true
			}
		})
	}
	return dst
}

// validateBroadDependencies verifies the declared typed interface
// before the environment can be used by an invoked WORK.
// Static validation remains a separate obligation.
func validateBroadDependencies(
	frame *canonicalFrame,
	required []canonical.Parameter,
) error {
	seen := make(map[string]bool, len(required))
	for _, dependency := range required {
		if seen[dependency.Name] {
			return fmt.Errorf("duplicate contextual dependency")
		}
		seen[dependency.Name] = true
		binding := captureSigilBinding(frame.sigils, dependency.Name)
		if !binding.existed || binding.hadInvisible || binding.entry.canonical == nil {
			return fmt.Errorf("missing visible typed contextual dependency")
		}
		if !canonicalValueMatches(*binding.entry.canonical, dependency.Type) {
			return fmt.Errorf("contextual dependency type mismatch")
		}
		if dependency.ToAlter && frame.context[dependency.Name] {
			return fmt.Errorf("TO ALTER requires a writable contextual source")
		}
	}
	return nil
}

// realizeBroadDependencies acquires only the declared typed interface.
// A nearer protected binding blocks acquisition rather than exposing a
// farther binding. Charge each lexical lookup before touching storage.
func (e *canonicalExecutor) realizeBroadDependencies(
	dst, caller *canonicalFrame,
	required []canonical.Parameter,
	span canonical.Span,
) {
	for _, dependency := range required {
		name := dependency.Name
		if strings.HasPrefix(strings.ToUpper(name), "__SIC_") ||
			strings.HasPrefix(name, sicInvisibleMetaPrefix) {
			e.fail("C1-R005", span, fmt.Errorf("invalid contextual dependency"))
		}
		if captureSigilBinding(dst.sigils, name).existed {
			e.fail("C1-R005", span, fmt.Errorf("duplicate contextual dependency"))
		}
		var binding bindingSnapshot
		var owner *canonicalFrame
		for current := caller; current != nil; current = current.parent {
			e.tick(span)
			binding = captureSigilBinding(current.sigils, name)
			if binding.existed {
				owner = current
				break
			}
		}
		if owner == nil || binding.hadInvisible || binding.entry.canonical == nil {
			e.fail("C1-R005", span, fmt.Errorf("missing visible typed contextual dependency"))
		}
		if !canonicalValueMatches(*binding.entry.canonical, dependency.Type) {
			e.fail("C1-R005", span, fmt.Errorf("contextual dependency type mismatch"))
		}
		if dependency.ToAlter && owner.context[name] {
			e.fail("C1-R005", span, fmt.Errorf("TO ALTER requires a writable contextual source"))
		}
		bindInvocationParameter(dst.sigils, name, binding.entry, false)
		if !dependency.ToAlter {
			if dst.context == nil {
				dst.context = make(map[string]bool)
			}
			dst.context[name] = true
		}
	}
	e.checkLifetime(span)
}

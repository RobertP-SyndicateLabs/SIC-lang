package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// canonicalEffectDestination identifies storage, not just spelling.
// The snapshot is retained without rendering or reconstructing the value.
type canonicalEffectDestination struct {
	owner sigilTable
	name  string
}

type canonicalProtectedEffectPlan struct {
	cost         int
	destinations []canonicalEffectDestination
	predecessors map[canonicalEffectDestination]bindingSnapshot
}

// canonicalPendingRestoration inspects active lexical lifetime ledgers.
// Promotion of an existing public temporary binding requires a separate
// restoration contract and is deliberately not admitted here.
func canonicalPendingRestoration(frame *canonicalFrame, destination canonicalEffectDestination) bool {
	for current := frame; current != nil; current = current.parent {
		if _, exists := current.temporary[destination.owner][destination.name]; exists {
			return true
		}
	}
	return false
}

func canonicalPlanProtectedMutation(instruction canonical.Instruction, frame *canonicalFrame) (canonicalEffectDestination, bindingSnapshot, int, bool) {
	invalid := canonicalEffectDestination{}
	empty := bindingSnapshot{}
	if instruction.Kind != canonical.Mutation || instruction.Expression == nil || instruction.Name == "" {
		return invalid, empty, 0, false
	}
	owner, previous, exists := frame.resolve(instruction.Name)
	if !exists || previous.canonical == nil || owner.context[instruction.Name] {
		return invalid, empty, 0, false
	}
	destination := canonicalEffectDestination{owner.sigils, instruction.Name}
	binding := captureSigilBinding(destination.owner, destination.name)
	if !binding.existed || binding.entry != previous {
		return invalid, empty, 0, false
	}
	// Do not change the protection contract of response-eligible bindings
	// or bindings whose public predecessors may be restored.
	if !binding.hadInvisible && (binding.entry.responseEligible || canonicalPendingRestoration(frame, destination)) {
		return invalid, empty, 0, false
	}
	bound, ok := canonicalBoundedExpression(instruction.Expression, frame)
	if !ok || previous.canonical.kind != bound.kind {
		return invalid, empty, 0, false
	}
	cost, ok := canonicalFixedExpressionCost(instruction.Expression)
	if !ok {
		return invalid, empty, 0, false
	}
	return destination, binding, canonicalInstructionCharge + cost, true
}

func canonicalProtectedMutationCost(instruction canonical.Instruction, frame *canonicalFrame) (int, bool) {
	_, _, cost, ok := canonicalPlanProtectedMutation(instruction, frame)
	return cost, ok
}

// canonicalPlanProtectedConditional admits only bounded mutation passages.
// Destination collection is source ordered and deduplicated by storage
// identity. No payload or protection metadata is changed during planning.
func canonicalPlanProtectedConditional(instruction canonical.Instruction, frame *canonicalFrame) (canonicalProtectedEffectPlan, bool) {
	invalid := canonicalProtectedEffectPlan{}
	if instruction.Kind != canonical.Conditional || len(instruction.Branches) != 2 ||
		instruction.Branches[0].Condition == nil || instruction.Branches[1].Condition != nil {
		return invalid, false
	}
	conditionCost, ok := canonicalTotalCondition(instruction.Branches[0].Condition, frame)
	if !ok {
		return invalid, false
	}
	plan := canonicalProtectedEffectPlan{predecessors: make(map[canonicalEffectDestination]bindingSnapshot)}
	counts := [2]int{}
	for index, branch := range instruction.Branches {
		if len(branch.Body) > 64 {
			return invalid, false
		}
		for _, operation := range branch.Body {
			destination, binding, cost, ok := canonicalPlanProtectedMutation(operation, frame)
			if !ok {
				return invalid, false
			}
			if previous, exists := plan.predecessors[destination]; exists {
				if previous != binding {
					return invalid, false
				}
			} else {
				plan.destinations = append(plan.destinations, destination)
				plan.predecessors[destination] = binding
			}
			counts[index] += cost
		}
	}
	if counts[0] != counts[1] {
		return invalid, false
	}
	plan.cost = conditionCost + counts[0]
	return plan, true
}

// promote operates under the existing single computational writer
// contract. Revalidate every snapshot before any publication, then use
// common storage publication to establish protection while retaining
// the exact payload and response metadata. No secret is read to choose
// the promoted set. Existing protected bindings are not rewritten.
//
// This is not a cross-environment atomic transaction for external
// observers. Cancellation and restoration semantics remain separate.
func (plan canonicalProtectedEffectPlan) promote() bool {
	for _, destination := range plan.destinations {
		if captureSigilBinding(destination.owner, destination.name) != plan.predecessors[destination] {
			return false
		}
	}
	for _, destination := range plan.destinations {
		previous := plan.predecessors[destination]
		if !previous.hadInvisible {
			storeSigilBinding(destination.owner, destination.name, previous.entry, true)
		}
	}
	return true
}

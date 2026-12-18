package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// canonicalEffectDestination identifies storage, not just spelling.
// The snapshot is retained without rendering or reconstructing the value.
type canonicalEffectDestination struct {
	owner sigilTable
	name  string
}

type canonicalEffectPredecessor struct {
	destination canonicalEffectDestination
	binding     bindingSnapshot
}

type canonicalProtectedEffectPlan struct {
	cost    int
	first   canonicalEffectPredecessor
	rest    []canonicalEffectPredecessor
	indices map[canonicalEffectDestination]int
}

func (plan *canonicalProtectedEffectPlan) destinationCount() int {
	if plan.first.destination.owner == nil {
		return 0
	}
	return 1 + len(plan.rest)
}

// Keep a single live predecessor inline. Spill only on a second distinct
// destination; the slice still determines publication order.
func (plan *canonicalProtectedEffectPlan) remember(
	destination canonicalEffectDestination,
	binding bindingSnapshot,
) bool {
	if plan.first.destination.owner == nil {
		plan.first = canonicalEffectPredecessor{destination, binding}
		return true
	}
	if destination == plan.first.destination {
		return plan.first.binding == binding
	}
	if index, exists := plan.indices[destination]; exists {
		return plan.rest[index].binding == binding
	}
	if plan.indices == nil {
		plan.indices = make(map[canonicalEffectDestination]int)
	}
	plan.indices[destination] = len(plan.rest)
	plan.rest = append(plan.rest, canonicalEffectPredecessor{destination, binding})
	return true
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
	// Existing temporary ledgers restore the earlier payload and
	// metadata, not the promoted temporary value. Response authority
	// remains a separate obligation.
	if !binding.hadInvisible && binding.entry.responseEligible {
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
	plan := canonicalProtectedEffectPlan{}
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
			if !plan.remember(destination, binding) {
				return invalid, false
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
	if plan.first.destination.owner == nil {
		return true
	}
	if !plan.first.current() {
		return false
	}
	for _, predecessor := range plan.rest {
		if !predecessor.current() {
			return false
		}
	}

	plan.first.publish()
	for _, predecessor := range plan.rest {
		predecessor.publish()
	}
	return true
}

func (predecessor canonicalEffectPredecessor) current() bool {
	d := predecessor.destination
	return captureSigilBinding(d.owner, d.name) == predecessor.binding
}

func (predecessor canonicalEffectPredecessor) publish() {
	if !predecessor.binding.hadInvisible {
		d := predecessor.destination
		storeSigilBinding(d.owner, d.name, predecessor.binding.entry, true)
	}
}

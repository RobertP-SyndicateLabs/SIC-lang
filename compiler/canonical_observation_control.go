package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// Mark existing destinations of possible writes, including skipped writes.
// Lexical shadowing may conservatively overmark an outer name; isolated
// CHAMBER and WORK environments cannot mutate the caller's bindings.
// No payload is rendered and no alternative is executed.
func markObservationDestinations(frame *canonicalFrame, body []canonical.Instruction, metadata *observationMetadata) {
	if metadata == nil {
		return
	}
	for _, instruction := range body {
		switch instruction.Kind {
		case canonical.ChamberBlock, canonical.Invocation, canonical.ChoirBlock:
			continue
		case canonical.Mutation, canonical.Establishment:
			if instruction.Kind == canonical.Establishment && !instruction.Ephemeral {
				continue
			}
			owner, entry, exists := frame.resolve(instruction.Name)
			if exists && entry.canonical != nil {
				combined := combineObservationMetadata(entry.canonical.observation, metadata)
				if combined != entry.canonical.observation {
					value := *entry.canonical
					value.observation = combined
					entry.canonical = &value
					storeSigilBinding(owner.sigils, instruction.Name, entry, false)
				}
			}
		}
		markObservationDestinations(frame, instruction.Body, metadata)
		markObservationDestinations(frame, instruction.Recovery, metadata)
		for _, branch := range instruction.Branches {
			markObservationDestinations(frame, branch.Body, metadata)
		}
	}
}

// observationPassageConverges recognizes a deliberately narrow structured
// subset without non-local return or named consequence effects. Ordinary
// runtime aborts are not normal convergence. Unknown instruction kinds,
// invocation, coordination, recovery and isolated passages retain control.
func observationPassageConverges(body []canonical.Instruction) bool {
	return observationLocalPassage(body, false)
}

// A WORK return is local to its invocation boundary, but a return inside
// an ordinary DISCERN or REPEAT remains a non-local continuation effect.
func observationLocalPassage(body []canonical.Instruction, allowReturn bool) bool {
	for _, instruction := range body {
		switch instruction.Kind {
		case canonical.Establishment, canonical.Mutation:
			if instruction.Ephemeral {
				return false
			}
		case canonical.Return:
			if !allowReturn {
				return false
			}
		case canonical.Conditional:
			for _, branch := range instruction.Branches {
				if !observationLocalPassage(branch.Body, allowReturn) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func observationBranchesConverge(branches []canonical.Branch) bool {
	for _, branch := range branches {
		if !observationPassageConverges(branch.Body) {
			return false
		}
	}
	return true
}

// observationWorkConverges admits only isolated, unsealed undertakings with
// no contextual acquisition and no structurally possible escaping named
// consequence. Unknown or effectful operations remain conservative.
func observationWorkConverges(work *canonical.Undertaking) bool {
	return work != nil && !work.Sealed && !work.BroadContext &&
		len(work.Context) == 0 && len(work.RequiredContext) == 0 &&
		observationLocalPassage(work.Body, true)
}

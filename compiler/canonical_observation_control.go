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

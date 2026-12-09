package compiler

// claimCoreOwnership applies the established R4
// duplicate-ownership rule to an explicit frame.
//
// The caller owns the frame and must not concurrently
// mutate the same map without synchronization.
func claimCoreOwnership(
	frame map[string]bool,
	name string,
) bool {
	if frame == nil || frame[name] {
		return false
	}

	frame[name] = true
	return true
}

// releaseCoreOwnership applies the established R4
// requirement that the active frame owns the core.
func releaseCoreOwnership(
	frame map[string]bool,
	name string,
) bool {
	if !frame[name] {
		return false
	}

	delete(frame, name)
	return true
}

// coreOwnershipComplete preserves the original
// CHAMBER completion rule.
func coreOwnershipComplete(
	frame map[string]bool,
) bool {
	return len(frame) == 0
}

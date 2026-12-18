package compiler

import (
	"fmt"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// checkChoirPublication validates all requested captures
// at a common logical publication instant.
//
// No binding is modified here. The existing CHOIR engine
// retains responsibility for collective commitment.
func (e *canonicalExecutor) checkChoirPublication(
	instruction canonical.Instruction,
	outcomes []canonicalChoirOutcome,
	now time.Time,
) {
	if len(outcomes) != len(instruction.Body) {
		e.fail(
			"C1-R009",
			instruction.Span,
			fmt.Errorf("invalid collective publication inventory"),
		)
	}

	for index, undertaking := range instruction.Body {
		if undertaking.Capture == "" {
			continue
		}

		outcome := outcomes[index]

		if !outcome.present ||
			outcome.result.canonical == nil {
			e.fail(
				"C1-R006",
				undertaking.Span,
				fmt.Errorf("CHOIR result missing"),
			)
		}

		if err := e.valueObservationPublicationError(
			*outcome.result.canonical,
			now,
		); err != nil {
			e.fail("C1-R020", undertaking.Span, err)
		}
	}
}

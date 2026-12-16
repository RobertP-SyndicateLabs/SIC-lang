package compiler

import (
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const canonicalChoirWorkers = 4

// Synchronize writer calls within one coordinated
// execution without promising source-ordered effects.
type canonicalSynchronizedWriter struct {
	mu     sync.Mutex
	target io.Writer
}

func (w *canonicalSynchronizedWriter) Write(
	data []byte,
) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.target.Write(data)
}

func (e *canonicalExecutor) executionStepLimit() int {
	if e.boundedSteps {
		return e.stepAllowance
	}

	return canonicalMaxSteps
}

type canonicalChoirOutcome struct {
	steps        int
	result       sigilEntry
	present      bool
	aborted      any
	observation  *observationMetadata
	control      *observationMetadata
	reachability *observationMetadata
}

func (e *canonicalExecutor) choir(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) {
	count := len(instruction.Body)

	if count == 0 ||
		count > canonical.MaxChoirUndertakings {
		e.fail(
			"C1-R009",
			instruction.Span,
			fmt.Errorf("invalid CHOIR undertaking count"),
		)
	}

	destinations := make(map[string]bool)

	// Charge preparation and validate the complete
	// publication boundary before dispatch.
	for _, undertaking := range instruction.Body {
		e.tick(undertaking.Span)

		if undertaking.Kind != canonical.Invocation {
			e.fail(
				"C1-R009",
				undertaking.Span,
				fmt.Errorf("invalid CHOIR undertaking"),
			)
		}

		name := undertaking.Capture

		if name == "" {
			continue
		}

		_, _, exists := frame.resolve(name)

		if exists || destinations[name] {
			e.fail(
				"C1-R002",
				undertaking.Span,
				fmt.Errorf("duplicate CHOIR capture"),
			)
		}

		destinations[name] = true
	}

	// Shared read-only retained-value snapshot.
	// No caller ownership or lifetime ledger is
	// inherited by a task.
	snapshot := &canonicalFrame{
		sigils:  canonicalChamberSnapshot(frame),
		context: canonicalContextSnapshot(frame),
	}

	remaining := e.executionStepLimit() - e.steps

	quota := remaining / count
	remainder := remaining % count

	output := e.output

	if _, ok := output.(*canonicalSynchronizedWriter); !ok {
		output = &canonicalSynchronizedWriter{
			target: output,
		}
	}

	outcomes := make([]canonicalChoirOutcome, count)

	undertake := func(index int) {
		undertaking := instruction.Body[index]

		allowance := quota

		if index < remainder {
			allowance++
		}

		child := &canonicalExecutor{
			lifetime:                e.lifetime,
			name:                    e.name,
			output:                  output,
			works:                   e.works,
			calls:                   e.calls,
			boundedSteps:            true,
			stepAllowance:           allowance,
			choirDepth:              e.choirDepth + 1,
			observation:             e.observation,
			controlObservation:      e.controlObservation,
			reachabilityObservation: e.reachabilityObservation,
		}

		private := newCanonicalFrame(snapshot)

		defer func() {
			outcomes[index].steps = child.steps
			outcomes[index].observation = child.observation
			outcomes[index].control = child.controlObservation
			outcomes[index].reachability = child.reachabilityObservation

			// Preserve worker failures and panics for
			// propagation after collective completion.
			outcomes[index].aborted = recover()
		}()

		// Reuse the existing SUMMON WORK execution
		// contract, including its governance checks.
		child.passage(
			[]canonical.Instruction{undertaking},
			private,
		)

		if undertaking.Capture != "" {
			entry, exists := captureSigilEntry(
				private.sigils,
				undertaking.Capture,
			)

			if !exists || entry.canonical == nil {
				child.fail(
					"C1-R006",
					undertaking.Span,
					fmt.Errorf("CHOIR result missing"),
				)
			}

			outcomes[index].result = entry
			outcomes[index].present = true
		}
	}

	if e.choirDepth > 0 {
		// Nested coordination is deliberately serial.
		// Do not create another worker pool.
		for index := 0; index < count; index++ {
			undertake(index)
		}
	} else {
		runIndexedUndertakings(
			count,
			canonicalChoirWorkers,
			undertake,
		)
	}

	// Charge actual consumption even on failed groups.
	for _, outcome := range outcomes {
		e.steps += outcome.steps
		e.observation = combineObservationMetadata(e.observation, outcome.observation)
		e.controlObservation = combineObservationMetadata(e.controlObservation, outcome.control)
		e.retainObservationReachability(outcome.reachability)
	}

	if e.steps > e.executionStepLimit() {
		panic("CHOIR exceeded aggregate execution budget")
	}

	// Unexpected implementation defects take priority.
	for _, outcome := range outcomes {
		if outcome.aborted != nil {
			if _, ok := outcome.aborted.(canonicalAbort); !ok {
				panic(outcome.aborted)
			}
		}
	}

	// Host cancellation takes precedence over ordinary
	// computational failures after collective completion.
	// Unexpected implementation defects were handled above.
	e.checkLifetime(instruction.Span)

	for _, outcome := range outcomes {
		if aborted, ok := outcome.aborted.(canonicalAbort); ok {
			if aborted.err.Code == "C1-R018" {
				panic(e.associateCollectiveFailure(aborted))
			}
		}
	}

	// Resource exhaustion must not be concealed by
	// a source-earlier recoverable named consequence.
	for _, outcome := range outcomes {
		if aborted, ok := outcome.aborted.(canonicalAbort); ok {
			if aborted.err.Code == "C1-R001" {
				panic(e.associateCollectiveFailure(aborted))
			}
		}
	}

	// Other language failures retain source order.
	for _, outcome := range outcomes {
		if aborted, ok := outcome.aborted.(canonicalAbort); ok {
			panic(e.associateCollectiveFailure(aborted))
		}
	}

	// Validate every requested result before publishing
	// any capture into the enclosing lexical frame.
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

		target := e.works[undertaking.Name]
		value := *outcome.result.canonical

		if target == nil ||
			!canonicalValueMatches(
				value, target.ReturnType,
			) {
			e.fail(
				"C1-R003",
				undertaking.Span,
				fmt.Errorf("CHOIR result type mismatch"),
			)
		}
	}

	// Observe cancellation before beginning collective
	// publication, not between individual captures.
	e.checkLifetime(instruction.Span)

	e.checkObservationPublication(instruction.Span)
	e.checkChoirPublication(instruction, outcomes, time.Now())

	// All workers and their lifetime cleanup have
	// completed. Publish collectively in source order.
	for index, undertaking := range instruction.Body {
		if undertaking.Capture == "" {
			continue
		}

		e.establish(
			frame,
			undertaking.Capture,
			*outcomes[index].result.canonical,
			undertaking.Span,
			false,
		)
	}
}

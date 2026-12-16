package compiler

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// canonicalRouteComputation executes one independent
// route undertaking without inheriting mutable executor
// accounting, invocation authority or ownership.
func canonicalRouteComputation(
	executor *canonicalExecutor,
	route canonical.AltarRoute,
	environment sigilTable,
) (string, error) {
	body, _, err := canonicalRouteComputationAssociated(executor, route, environment)
	return body, err
}

func canonicalRouteComputationAssociated(
	executor *canonicalExecutor,
	route canonical.AltarRoute,
	environment sigilTable,
) (body string, dependency *observationMetadata, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(canonicalAbort); ok {
				body = ""
				dependency = failure.err.observation
				err = failure.err
				return
			}

			// Unexpected defects retain their identity.
			panic(recovered)
		}
	}()

	executor.checkLifetime(route.Span)

	if route.Answer != nil {
		frame := newCanonicalFrame(nil)
		frame.sigils = environment

		value, tainted := executor.evaluate(
			route.Answer, frame,
		)

		if tainted {
			executor.fail(
				"C1-R012",
				route.Span,
				fmt.Errorf("protected external ANSWER"),
			)
		}

		text, ok := value.asText()

		if !ok {
			executor.fail(
				"C1-R003",
				route.Span,
				fmt.Errorf("ANSWER requires TEXT"),
			)
		}

		executor.checkLifetime(route.Span)

		return text, executor.valuePublicationDependency(value), nil
	}

	work := executor.works[route.Work]

	if work == nil ||
		route.Work == "MAIN" ||
		work.Sealed ||
		len(work.Parameters) != 0 ||
		len(work.Context) != 0 ||
		work.BroadContext || len(work.RequiredContext) != 0 ||
		work.ReturnType != "TEXT" {
		executor.fail(
			"C1-R005",
			route.Span,
			fmt.Errorf("invalid routed WORK"),
		)
	}

	result := executor.invoke(
		work, nil, route.Span,
	)

	if !result.returned {
		executor.fail(
			"C1-R006",
			route.Span,
			fmt.Errorf("missing routed result"),
		)
	}

	text, ok := result.typedValue().asText()

	if !ok {
		executor.fail(
			"C1-R003",
			route.Span,
			fmt.Errorf("routed WORK requires TEXT"),
		)
	}

	executor.checkLifetime(route.Span)

	return text, executor.valuePublicationDependency(result.typedValue()), nil
}

// newCanonicalRouteHandler captures only immutable
// definitions and the independently owned registration
// environment.
//
// Every request acquires fresh computational state.
// Routed WORK continues to use its ordinary isolated
// lexical invocation root.
func newCanonicalRouteHandler(
	sourceName string,
	works map[string]*canonical.Undertaking,
	route canonical.AltarRoute,
	parent sigilTable,
	authorizations ...*observationAuthorization,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		request *http.Request,
	) {
		// Reuse the existing request lifetime boundary.
		requestProgram, cancel :=
			newAltarExecutionProgram(
				&Program{}, request,
			)

		defer cancel()

		lifetime := requestProgram.lifetime

		if len(authorizations) == 1 {
			lifetime = requestObservationLifetime(
				lifetime, authorizations[0],
			)
		}

		if altarLifetimeTerminated(
			w, request, lifetime, nil,
		) {
			return
		}

		// Canonical request-data declarations are not yet
		// implemented. Do not inject legacy raw bindings
		// into the typed lexical environment.
		environment := newVisibleSigilSnapshot(parent)
		excludeInheritedResponseControls(environment)

		// The initial canonical route adapter does not
		// expose legacy raw request bindings as typed
		// canonical SIGILs.
		executor := &canonicalExecutor{
			lifetime: lifetime,
			name:     sourceName,
			output:   io.Discard,
			works:    works,
		}

		body, dependency, err := canonicalRouteComputationAssociated(
			executor, route, environment,
		)

		if altarLifetimeTerminated(
			w, request, lifetime, err,
		) {
			return
		}

		if err != nil {
			http.Error(
				w,
				"internal error",
				http.StatusInternalServerError,
			)

			return
		}

		publicationDependency := combineObservationMetadata(executor.observation, dependency)
		publicationErr := publicationDependency.freshnessAt(time.Now())
		if publicationErr == nil {
			publicationErr = observationPublicationError(lifetime.ctx)
		}
		if err := publicationErr; err != nil {
			if !altarLifetimeTerminated(
				w, request, lifetime, err,
			) {
				http.Error(
					w, "internal error",
					http.StatusInternalServerError,
				)
			}
			return
		}

		deliverGovernedAltarResponse(
			w, request, lifetime,
			body, environment, publicationDependency,
		)
	}
}

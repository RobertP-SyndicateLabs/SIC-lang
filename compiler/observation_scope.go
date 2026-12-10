package compiler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const observationMaximumAge = 5 * time.Second

var errObservationStale = errors.New(
	"observation freshness exceeded",
)

type observationAuthorization struct {
	provider   observationProvider
	provenance string
	maximumAge time.Duration
}

type observationScopeKey struct{}

// One scope belongs to one computational execution.
// CHOIR workers share this scope. Independent requests
// receive independent scopes.
type observationScope struct {
	authorization *observationAuthorization

	mu          sync.Mutex
	attempted   bool
	observation *canonicalObservation
	failure     error
}

func withObservationScope(
	ctx context.Context,
	authorization *observationAuthorization,
) context.Context {
	if authorization == nil {
		return ctx
	}

	return context.WithValue(
		ctx,
		observationScopeKey{},
		&observationScope{
			authorization: authorization,
		},
	)
}

func activeObservationScope(
	ctx context.Context,
) *observationScope {
	if ctx == nil {
		return nil
	}

	scope, _ := ctx.Value(
		observationScopeKey{},
	).(*observationScope)

	return scope
}

func observationAuthority(
	ctx context.Context,
) *observationAuthorization {
	scope := activeObservationScope(ctx)

	if scope == nil {
		return nil
	}

	return scope.authorization
}

func (s *observationScope) freshnessLocked() error {
	if s.failure != nil {
		return s.failure
	}

	if s.observation == nil {
		return nil
	}

	started := s.observation.snapshot.started
	age := time.Since(started)

	if started.IsZero() ||
		age < 0 ||
		s.authorization.maximumAge <= 0 ||
		age > s.authorization.maximumAge {

		s.failure = errObservationStale
		return s.failure
	}

	return nil
}

func (s *observationScope) freshness() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.freshnessLocked()
}

func (s *observationScope) obtain(
	ctx context.Context,
) (*canonicalObservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !s.attempted {
		s.attempted = true

		authorization := s.authorization

		if authorization.provenance != "MEASURED" &&
			authorization.provenance != "SIMULATED" {

			s.failure = errObservationInvalid
		} else {
			snapshot, err :=
				authorization.provider.acquirePartial(ctx)

			if err != nil {
				s.failure = err
			} else {
				s.observation = &canonicalObservation{
					snapshot:       snapshot.snapshot,
					memoryFailure:  snapshot.memory.failure,
					thermalFailure: snapshot.thermal.failure,
					provenance:     authorization.provenance,
				}
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := s.freshnessLocked(); err != nil {
		return nil, err
	}

	if s.observation == nil {
		return nil, errObservationUnavailable
	}

	return s.observation, nil
}

func observationPublicationError(
	ctx context.Context,
) error {
	if scope := activeObservationScope(ctx); scope != nil {
		return scope.freshness()
	}

	return nil
}

func (e *canonicalExecutor) checkObservationPublication(
	span canonical.Span,
) {
	e.checkLifetime(span)

	if err := observationPublicationError(
		e.lifetime.ctx,
	); err != nil {
		e.fail("C1-R020", span, err)
	}
}

// Only the authorization is transferred to a new
// request. Never transfer MAIN's accepted snapshot.
func requestObservationLifetime(
	lifetime executionLifetime,
	authorization *observationAuthorization,
) executionLifetime {
	if authorization == nil {
		return lifetime
	}

	if lifetime.ctx == nil {
		panic(fmt.Errorf(
			"observed request requires lifetime",
		))
	}

	return newExecutionLifetime(
		withObservationScope(
			lifetime.ctx,
			authorization,
		),
	)
}

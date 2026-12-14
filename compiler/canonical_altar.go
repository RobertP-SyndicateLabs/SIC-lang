package compiler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// CanonicalAltarService is an explicit host-owned handle
// to the existing SIC ALTAR service.
//
// It introduces no independent networking engine.
type CanonicalAltarService struct {
	service            *altarServer
	sustainInterrupted bool
}

// ExecuteCanonicalWithAltar validates and executes MAIN,
// permitting one host-owned ALTAR activation.
//
// MAIN completion does not terminate the service.
// If execution fails after successful activation,
// the returned handle still belongs to the caller,
// which must perform shutdown.
func ExecuteCanonicalWithAltar(
	ctx context.Context,
	source, name string,
	output io.Writer,
) (*CanonicalAltarService, error) {
	owner := &CanonicalAltarService{}

	err := executeCanonicalWithOwner(
		ctx, source, name, output, owner,
	)

	if owner.service == nil {
		return nil, err
	}

	return owner, err
}

// BoundAddress reports the address of the actual
// listener, including an automatically assigned port.
func (a *CanonicalAltarService) BoundAddress() string {
	if a == nil || a.service == nil {
		return ""
	}

	return a.service.boundAddress()
}

// Shutdown delegates graceful termination to the
// existing shared service lifecycle.
func (a *CanonicalAltarService) Shutdown(
	ctx context.Context,
) error {
	if a == nil || a.service == nil {
		return nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	return a.service.shutdown(ctx)
}

// activateCanonicalAltar prepares a complete candidate
// and publishes it through the existing route registry.
func (e *canonicalExecutor) activateCanonicalAltar(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) {
	e.checkLifetime(instruction.Span)

	if e.altarOwner == nil ||
		e.altarOwner.service != nil ||
		e.calls != 1 ||
		frame.parent != nil ||
		instruction.Altar == nil {
		e.fail(
			"C1-R019",
			instruction.Span,
			fmt.Errorf("invalid ALTAR ownership or placement"),
		)
	}

	declaration := instruction.Altar

	// Freeze visible registration state independently
	// of subsequent MAIN mutation or restoration.
	parent := newVisibleSigilSnapshot(frame.sigils)

	excludeInheritedResponseControls(parent)

	// Preserve registration-time dependencies even for values selected
	// through an earlier public control decision. No acquisition scope
	// or provider authority is retained with the value.
	rangeSigilRepresentations(parent, func(name string, entry sigilEntry) {
		if entry.canonical == nil || e.observation == nil {
			return
		}
		value := *entry.canonical
		value.observation = combineObservationMetadata(value.observation, e.observation)
		entry.canonical = &value
		storeSigilBinding(parent, name, entry, false)
	})

	routes := make(
		[]altarRoute,
		0, len(declaration.Routes),
	)

	for _, route := range declaration.Routes {
		e.tick(route.Span)

		routes = append(
			routes,
			altarRoute{
				method: route.Method,
				path:   route.Path,
				handler: newCanonicalRouteHandler(
					e.name, e.works, route, parent,
					observationAuthority(e.lifetime.ctx),
				),
			},
		)
	}

	service := &altarServer{
		addr: declaration.Address,
		mux:  http.NewServeMux(),
	}

	e.checkLifetime(instruction.Span)

	if err := service.publishAltarRoutes(
		routes,
	); err != nil {
		e.fail(
			"C1-R019",
			instruction.Span,
			err,
		)
	}

	// Successful activation transfers ownership to
	// the host before any further manuscript executes.
	e.altarOwner.service = service

	e.checkLifetime(instruction.Span)
}

// sustainCanonicalAltar observes the existing service
// lifecycle without creating another service or a
// detached computational undertaking.
func (e *canonicalExecutor) sustainCanonicalAltar(
	instruction canonical.Instruction,
) {
	e.checkLifetime(instruction.Span)

	if e.altarOwner == nil ||
		e.altarOwner.service == nil ||
		e.calls != 1 {
		e.fail(
			"C1-R019",
			instruction.Span,
			fmt.Errorf("SUSTAIN requires an owned ALTAR"),
		)
	}

	service := e.altarOwner.service

	service.lifecycleMu.Lock()
	done := service.terminated
	service.lifecycleMu.Unlock()

	if done == nil {
		e.fail(
			"C1-R019",
			instruction.Span,
			fmt.Errorf("ALTAR is not active"),
		)
	}

	var cancellation <-chan struct{}

	if e.lifetime.ctx != nil {
		cancellation = e.lifetime.ctx.Done()
	}

	select {
	case <-cancellation:
		e.altarOwner.sustainInterrupted = true
		// Preserve the established cancellation
		// diagnostic and exact underlying cause.
		e.checkLifetime(instruction.Span)

	case <-done:
		if e.lifetime.err() != nil {
			e.altarOwner.sustainInterrupted = true
		}
		// Prefer observed host cancellation over
		// simultaneous ordinary service termination.
		e.checkLifetime(instruction.Span)

		service.lifecycleMu.Lock()
		err := service.serveErr
		service.lifecycleMu.Unlock()

		if err != nil {
			e.fail(
				"C1-R019",
				instruction.Span,
				err,
			)
		}
	}
}

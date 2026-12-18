package compiler

import (
	"context"
	"fmt"
	"io"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

type canonicalObservationKey struct{}

type canonicalObservation struct {
	memoryFailure  error
	thermalFailure error
	snapshot       observationSnapshot
	provenance     string
}

// executeCanonicalObserved establishes a finite
// host-authorized observation computation.
//
// Provider provenance is asserted by the trusted host.
// It is not inferred from the filesystem contents.
func executeCanonicalObserved(
	ctx context.Context,
	source, name string,
	output io.Writer,
	provider observationProvider,
	provenance string,
) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if provenance != "MEASURED" &&
		provenance != "SIMULATED" {
		return fmt.Errorf(
			"%w: unsupported provenance",
			errObservationInvalid,
		)
	}

	// Invalid manuscripts cannot initiate acquisition.
	if _, err := canonical.Check(
		source, name,
	); err != nil {
		return err
	}

	ctx = withObservationScope(
		ctx,
		&observationAuthorization{
			provider:   provider,
			provenance: provenance,
			maximumAge: observationMaximumAge,
		},
	)

	return ExecuteCanonicalContext(
		ctx, source, name, output,
	)
}

func (e *canonicalExecutor) observationValue(
	expression *canonical.Expression,
) sicValue {
	e.checkLifetime(expression.Span)

	var authorized *canonicalObservation

	if e.lifetime.ctx != nil {
		authorized, _ = e.lifetime.ctx.Value(
			canonicalObservationKey{},
		).(*canonicalObservation)
	}

	if scope := activeObservationScope(e.lifetime.ctx); scope != nil {
		value, err := scope.valueFor(
			e.lifetime.ctx, expression.Value,
		)

		if err != nil {
			e.checkLifetime(expression.Span)
			e.fail("C1-R020", expression.Span, err)
		}

		e.checkLifetime(expression.Span)
		return value
	}

	if authorized == nil {
		e.fail(
			"C1-R020",
			expression.Span,
			fmt.Errorf("observation not authorized"),
		)
	}

	value, err := authorized.value(
		expression.Value,
	)

	if err != nil {
		e.fail(
			"C1-R020",
			expression.Span,
			err,
		)
	}

	e.checkLifetime(expression.Span)
	required, _ := observationDependency(expression.Value)
	value.observation = newObservationMetadata(authorized.provenance, authorized.snapshot.started, observationMaximumAge, required != 0)

	return value
}

func (o *canonicalObservation) value(
	identity string,
) (sicValue, error) {
	snapshot := &o.snapshot

	switch identity {
	case "memory.availability":
		return valueFromText(
			(observationGroupOutcome{failure: o.memoryFailure}).state(),
		), nil
	case "cpu.availability":
		return valueFromText(
			(observationGroupOutcome{failure: o.thermalFailure}).state(),
		), nil
	case "memory.total", "memory.available":
		if o.memoryFailure != nil {
			return sicValue{}, o.memoryFailure
		}
	case "cpu.temperature.maximum",
		"cpu.temperature.minimum", "cpu.sensor.count":
		if o.thermalFailure != nil {
			return sicValue{}, o.thermalFailure
		}
	}

	switch identity {
	case "source":
		return valueFromText(
			snapshot.source,
		), nil

	case "provenance":
		return valueFromText(
			o.provenance,
		), nil

	case "memory.total":
		return valueFromInteger(
			snapshot.memoryTotal.value,
		), nil

	case "memory.available":
		return valueFromInteger(
			snapshot.memoryAvailable.value,
		), nil

	case "cpu.sensor.count":
		return valueFromInteger(
			integerFromInt64(
				int64(len(snapshot.cpuTemperatures)),
			),
		), nil

	case "cpu.temperature.maximum",
		"cpu.temperature.minimum":

		if len(snapshot.cpuTemperatures) == 0 {
			return sicValue{},
				errObservationUnavailable
		}

		selected :=
			snapshot.cpuTemperatures[0].value

		for _, measurement := range snapshot.cpuTemperatures[1:] {

			comparison :=
				measurement.value.cmp(selected)

			if identity ==
				"cpu.temperature.maximum" &&
				comparison > 0 {

				selected = measurement.value

			} else if identity ==
				"cpu.temperature.minimum" &&
				comparison < 0 {

				selected = measurement.value
			}
		}

		return valueFromInteger(selected), nil
	}

	return sicValue{}, errObservationInvalid
}

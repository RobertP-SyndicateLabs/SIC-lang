# Network Grammar

Status: Recovered network design direction.

## Separation of responsibilities

BESTOW returns a computational value from WORK.

ANSWER communicates a response to an external request.

A mapped WORK result may become an HTTP answer through
the ALTAR response-selection contract.

## Preferred specimen

    ALTAR AT "127.0.0.1:15080":

        ROUTE GET "/health" TO ANSWER "ALIVE"

        ROUTE GET "/integrity" TO WORK Observe

    CEASE ALTAR

The specimen is not certified canonical execution.

## Integration requirements

Preserve established R4 behavior concerning:

- Request isolation.
- Route registration.
- Handler invocation.
- Explicit and implicit response selection.
- Response confidentiality.
- Protected return handling.
- SEALED authority.
- Request and response resource bounds.
- Error and OMEN behavior.

Exact route syntax, methods, response status and header
grammar require complete source reconciliation.

## Service lifetime

Existing ALTAR activation returns control.
It does not independently establish process lifetime.

Do not introduce automatic indefinite execution or
implicit service ownership.

SUSTAIN ALTAR is a deferred candidate requiring an
explicit startup, lifetime and shutdown contract.

## Core Observatory

Subsequent integrated qualification target.

Proposed inputs:

    capacity = 120
    demand = 85
    temperature = 42
    thermal_limit = 80

Expected conceptual results:

    reserve = 35
    thermal_margin = 38
    integrity = STABLE

Preferred routes:

    GET /health     -> ALIVE
    GET /integrity  -> STABLE

The design must also qualify critical and caution
conditions, authority failures, ownership failures,
response confidentiality and service lifecycle.

HTTP status and failure response expectations must
be established before actual qualification.

Core Observatory is an intended application,
not an existing certified canonical service.

Networking remains outside initial bounded C1.

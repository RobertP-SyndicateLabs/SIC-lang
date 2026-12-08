# Coordination Grammar

Status: Recovered proposed semantic contract.

## Doctrine of Contextual Consistency

An instruction shall retain its fundamental meaning
wherever it appears.

Its enclosing context may govern execution without
arbitrarily redefining its intention.

## Individual invocation

    SUMMON WORK Calibrate
        WITH SIGIL demand
        TO YIELD SIGIL reserve

SUMMON invokes.
WORK identifies the undertaking.
WITH supplies input.
TO YIELD specifies result capture.

MUST YIELD declares the undertaking's return obligation.
BESTOW delivers its result.

## Proposed result ownership

TO YIELD SIGIL establishes a new binding.

It does not silently replace an existing binding.

Explicit mutation remains:

    SET capacity TO measuredCapacity

Required distinctions:

- Valid explicit return: establish destination.
- Explicit empty TEXT: establish empty TEXT.
- Missing return with requested capture: failure.
- Missing mandatory return: failure.
- Incorrect mandatory return type: failure.
- Duplicate destination: reject.
- Failed invocation: no destination publication.
- No requested capture: discard successful result.
- Protected result: preserve confidentiality.
- Ownership validation precedes result publication.
- Lifetime cleanup precedes result delivery.

Static rejection is preferred where the failure can
be determined before execution.

Exact failure classifications remain to be specified.

## WEAVE

    WEAVE:

        SUMMON WORK AssessCapacity
            TO YIELD SIGIL capacity

        SUMMON WORK CalculateReserve
            WITH SIGIL capacity
            TO YIELD SIGIL reserve

    CEASE WEAVE

Sequential execution.
Completed results become available to subsequent
undertakings.
Unhandled failure halts subsequent execution.

## CHOIR

    CHOIR:

        SUMMON WORK AssessCapacity
            TO YIELD SIGIL capacity

        SUMMON WORK AssessTemperature
            TO YIELD SIGIL temperature

    CEASE CHOIR

Preferred publication contract:

- Workers receive isolated eligible input snapshots.
- Sibling results are unavailable during execution.
- Reject dependencies upon unavailable sibling results.
- Validate result obligations before publication.
- Publish new result bindings only upon successful
  collective validation.
- Preserve source-ordered error selection.
- Preserve protected-value restrictions.
- Preserve bounded coordination.

All-or-none publication of captured bindings is proposed.
It does not roll back external effects.

Source-ordered results or failures do not establish
deterministic ordering of all external effects.

## BIND_CHANT

Investigate elimination through ordinary continuation.

Do not remove its existing behavior before qualifying:

- Successful continuation.
- Return propagation.
- Lifetime ownership.
- Failure behavior.
- Worker isolation.

## Governed coordination

Preserve SEALED invocation authority.
Preserve EPHEMERAL restoration.
Preserve CHAMBER ownership obligations.
Preserve numerical representation.

R4 package-level entangledCores requires investigation
before certifying combined CHOIR and CHAMBER execution.

This is a potential concurrency concern,
not an experimentally established race.

## OMEN

Completed ordinary mutations are not automatically
rolled back.

Unmatched failures propagate outward.
Temporary bindings follow their applicable lifetime.
Failure handling must not bypass authority or visibility.

## Scope

Individual invocation belongs to initial C1.
Advanced result coordination is subsequent integration.
No concurrent publication extension is certified here.

# Canonical Foundation C1

Status: Recovered specification draft.
Grammar adoption: Pending.
Implementation certification: None.

## Purpose

Establish a strict, bounded canonical frontend without
invalidating the qualified R4 implementation.

C1 is an initial implementation subset, not the complete
future SIC language.

## Lexical contract

- UTF-8 source encoding.
- Case-insensitive keyword recognition.
- Uppercase canonical keyword presentation.
- Case-sensitive identifiers.
- Initial ASCII identifier alphabet.
- Unicode text literals.
- Double-slash line comments.
- Four-space recommended indentation.
- Explicit structural boundaries.
- Complete token consumption.
- Mandatory rejection of illegal source.
- Source-located diagnostics.

Proposed identifier production:

    identifier = letter_or_underscore,
                 { letter_or_digit_or_underscore } ;

Exact literal escape rules, source-location units and
resource limits require formal specification.

## Manuscript grammar

Recovered C1 header candidate:

    LANGUAGE "SIC 1.0".
    GRAMMAR CANONICAL.
    SCROLL FirstLight.
    MODE CHANT.
    PROFILE CIVIL.

The declarations appear in the stated order.

GRAMMAR CANONICAL is a preferred discriminator,
not yet adopted syntax.

Other modes and profiles remain outside initial C1.

## Undertaking grammar

    work_definition =
        "WORK", identifier,
        [ parameter_clause ],
        [ return_contract ],
        ":",
        passage,
        "CEASE", "WORK", "." ;

    parameter_clause =
        "WITH", parameter,
        { ",", parameter } ;

    parameter =
        "SIGIL", identifier, "AS", type ;

    return_contract =
        "MUST", "YIELD", type ;

    type =
        "INTEGER" | "TEXT" | "BOOLEAN" ;

Executable C1 manuscripts require exactly one MAIN.
Complete entry-point restrictions require specification.

## Establishment and mutation

    establishment =
        "SIGIL", identifier,
        [ "AS", type ],
        "BE", expression ;

    mutation =
        "SET", identifier, "TO", expression ;

LET is eliminated from intended canonical syntax.
Legacy LET remains preserved in R4.

Establishment and mutation must remain distinct.

Proposed binding requirements:

- Establishment creates a binding.
- Same-scope accidental redeclaration is rejected.
- Mutation requires an existing eligible binding.
- Failed initialization must not publish a binding.
- Inferred type stability remains subject to qualification.

## Invocation

    invocation =
        "SUMMON", "WORK", identifier,
        [ argument_clause ],
        [ result_clause ] ;

    argument_clause =
        "WITH", argument,
        { ",", argument } ;

    argument =
        sigil_reference | literal ;

    sigil_reference =
        "SIGIL", identifier ;

    result_clause =
        "TO", "YIELD", "SIGIL", identifier ;

    return_instruction =
        "BESTOW", expression ;

General argument expressions and nested invocation
expressions are outside the initial bounded grammar.

## Reasoning

    conditional =
        "DISCERN", expression, ":",
        passage,
        { "OTHERWISE", "DISCERN", expression, ":",
          passage },
        [ "OTHERWISE", ":", passage ],
        "CEASE", "DISCERN" ;

Only the first satisfied branch executes.

## Iteration

    iteration =
        "REPEAT", "WHILE", expression, ":",
        passage,
        "CEASE", "REPEAT" ;

The condition is evaluated before each iteration,
including the first.

## Expressions

Preferred operators:

    +  -  *  /  %
    == != > < >= <=
    AND OR NOT

Literary comparisons:

    EQUALS
    DOES NOT EQUAL
    IS GREATER THAN
    IS LESS THAN
    IS AT LEAST
    IS AT MOST

Equivalent forms must normalize to equivalent operations
where computational domains agree.

Preserve exact integer representation.
Do not introduce silent floating-point conversion.

Outstanding specification:

- Exact INTEGER division.
- Remainder behavior and compatibility.
- BOOLEAN representation and literal spelling.
- Mixed-domain operations.
- Explicit conversions.
- Short-circuit evaluation.
- Literal and expression resource limits.
- Full precedence and continuation productions.

These matters must be resolved before certifying the
corresponding executable features.

## FirstLight specimen

    LANGUAGE "SIC 1.0".
    GRAMMAR CANONICAL.
    SCROLL FirstLight.
    MODE CHANT.
    PROFILE CIVIL.

    WORK Calibrate
        WITH SIGIL capacity AS INTEGER,
             SIGIL demand AS INTEGER
        MUST YIELD INTEGER:

        BESTOW capacity - demand

    CEASE WORK.

    WORK MAIN:

        SIGIL capacity BE 120
        SIGIL demand BE 85

        SUMMON WORK Calibrate
            WITH SIGIL capacity, SIGIL demand
            TO YIELD SIGIL reserve

        DISCERN reserve IS AT LEAST 10:

            SAY: "The core is stable."
            SAY: reserve

        OTHERWISE:

            RAISE OMEN "insufficient_capacity"

        CEASE DISCERN

    CEASE WORK.

Expected successful output:

    The core is stable.
    35

The specimen uses separate SAY instructions to avoid
assuming an unresolved mixed-type concatenation policy.

RAISE OMEN requires an explicit C1 failure contract.

This is a design specimen, not an observed execution.

## Scope boundary

Advanced coordination, governance, networking,
MIRRORS, HANDS, TIME, ARCWORK, full Runic architecture
and Universal Distillation remain subsequent
integration responsibilities.

No existing capability is rejected merely because
it is outside initial C1.

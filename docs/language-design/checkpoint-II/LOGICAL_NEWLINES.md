# Logical Newlines and Natural Order Convention

Status: Recovered preliminary grammar direction.

Flexible presentation. Strict interpretation.

## Punctuation responsibilities

Period:
Concludes a complete declaration or major undertaking.

Colon:
Introduces a passage or expression where required.

Comma:
Separates ordered related elements.

Parentheses:
Establish explicit expression grouping.

Newline:
Separates complete instructions.

Indentation:
Communicates visual hierarchy.

CEASE:
Establishes explicit structural closure.

## Natural Order Convention

Preferred C1 header declarations end with periods.

Top-level WORK concludes with:

    CEASE WORK.

Nested passages conclude with matching CEASE phrases.

    CEASE DISCERN
    CEASE REPEAT

Do not mechanically require a period after every
simple instruction.

## Logical instruction boundaries

    SIGIL capacity BE 120
    SIGIL demand BE 85

These are separate declarations.

    SUMMON WORK Calibrate
        WITH SIGIL capacity, SIGIL demand
        TO YIELD SIGIL reserve

This is one invocation with eligible continuation clauses.

    WORK Calibrate
        WITH SIGIL capacity AS INTEGER,
             SIGIL demand AS INTEGER
        MUST YIELD INTEGER:

This is one undertaking header.

## Continuation direction

Continuation may be permitted by:

- Required connectors.
- Open parentheses.
- A trailing binary operator.
- Argument-separating commas.
- Grammatically eligible continuation clauses.

Indentation alone does not authorize continuation.

Initially reject a leading binary operator following
a completed unparenthesized expression unless a
subsequent formal production explicitly permits it.

## Structural integrity

- Closures match their opening passages.
- Nested passages conclude in reverse opening order.
- OTHERWISE belongs to its owning DISCERN.
- At most one final OTHERWISE is permitted.
- Blank lines do not create scope.
- Comments do not supply missing grammar.
- Unexpected meaningful trailing tokens are rejected.

## Outstanding exact rules

CRLF and LF normalization.
Tabs and whitespace policy.
Comments during continuation.
End-of-source handling.
Multiline literal policy.
Continuation after complete optional clauses.
Placement of top-level periods.
Maximum logical-line resources.

These require formal grammar and fixture coverage.

## Presentation invariance

Formatting must preserve semantic meaning.

Four-space indentation is recommended presentation,
not the sole authority governing scope.

The formatter shall not repair invalid grammar silently.

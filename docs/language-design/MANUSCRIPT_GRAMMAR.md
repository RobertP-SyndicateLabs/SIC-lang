# Manuscript Grammar

Status: Preliminary grammar contract; not exhaustive EBNF.

## Literary hierarchy

Manuscript: source document.
Scroll: named organizational identity.
Undertaking: complete executable definition.
Passage: structured computational region.
Paragraph: presentational grouping.
Clause: instruction or grammatical component.
Expression: computation producing a value.
Rune: normalized symbolic operation.

## Natural Order Convention

Periods conclude major natural units rather than every
individual instruction.

Candidate:

    WORK Calibrate:

        LET SIGIL capacity BE 120
        LET SIGIL demand BE 85

        BESTOW capacity - demand

    CEASE WORK.

A header declaration group may also conclude with a period.
Exact header grammar remains unresolved.

## Passage structure

    PASSAGE declaration:
        clauses
    CEASE PASSAGE

Closures must match their opening passage.
Nested passages close in reverse opening order.
Indentation assists readability but does not define scope.

DISCERN supports proposed OTHERWISE DISCERN chains and
an optional final OTHERWISE branch.

REPEAT WHILE is the initial iteration candidate.
REPEAT UNTIL and fixed-count iteration are deferred extensions.

## Instruction families

Establishment: LET SIGIL name BE expression
Mutation: SET, RAISE, LOWER
Invocation: SUMMON
Communication: SAY
Recording: SCRIBE
Result transfer: BESTOW
Relationships: BIND, ENTANGLE, RELEASE
Exception: RAISE OMEN
Conclusion: CEASE

## Continuation rules

A complete instruction ends at its logical newline.
A required connector, trailing binary operator, open
parenthesis or argument-separating comma permits continuation.

Blank lines do not establish scope.
Comments cannot supply missing grammatical components.
Unexpected trailing tokens require rejection.

Initially reject a leading operator after a completed
unparenthesized expression.

Multiline invocation boundaries remain unresolved.

## Integrity requirements

Recognized instruction forms.
Required grammatical components.
Complete expression consumption.
Matching structural conclusions.
Unambiguous branch association.
No ignored meaningful tokens.
Validation before execution.
Formatter preservation of semantics.

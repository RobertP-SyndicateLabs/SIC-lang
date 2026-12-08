# Diagnostic Contract

Status: Initial qualification direction.

## Fundamental requirement

Invalid canonical source must not reach execution.

No silent legacy fallback.
No silently ignored meaningful tokens.
No undocumented repair of misspelled instructions.

## Diagnostic responsibilities

Lexical diagnostics identify invalid source encoding,
characters, literals and tokens.

Grammatical diagnostics identify missing components,
unexpected tokens, incomplete expressions, invalid
continuation and unmatched passages.

Static semantic diagnostics identify invalid binding,
type, invocation, obligation and ownership relationships
where determinable before execution.

Runtime diagnostics identify computation, authority,
environment and explicit OMEN failures.

## Proposed diagnostic information

- Source identity.
- Line and column.
- Relevant source span.
- Failure category.
- Concise explanation.
- Expected grammatical component where meaningful.

Exact diagnostic identifiers, span conventions,
recovery ordering and presentation remain to be specified.

## Confidentiality

Diagnostics shall not disclose protected values
at restricted observation boundaries.

A useful diagnostic does not require exposing
confidential computational content.

## Structural example

    DISCERN reserve IS AT LEAST 10:

        SAY: reserve

    CEASE WORK.

Expected classification:
Mismatched passage closure.

Expected grammar:
CEASE DISCERN before the enclosing CEASE WORK.

This is an illustrative diagnostic expectation,
not a certified output format.

## Failure distinction

An explicit empty return differs from no return.

A static error differs from a runtime OMEN.

A failed initializer must not leave a partially
established destination binding.

Error recovery for diagnostic collection must not
authorize execution of an invalid manuscript.

## Acceptance

Every negative fixture specifies:

- Expected diagnostic category.
- Expected relevant source location.
- Expected non-success disposition.
- Absence of prohibited execution effects.

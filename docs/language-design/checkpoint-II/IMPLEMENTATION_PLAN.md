# Canonical Implementation Plan

Status: Recovered campaign direction.

## Preservation authority

Repository design baseline:

    d074c145a53cb9dba38b0a5977e871c7a2f25aaf

R4 implementation baseline:

    a005d4e27199593325205d82720658390aa268cf

Qualified executable SHA256:

    6ef986075b7a48c116ec9141a3784f0741c78305098cd84c5fb90f0858d20e27

Preserve the R4 executable, authentic manuscripts,
production implementation and regression evidence.

## Compatibility policy

Canonical selection must be explicit.

LANGUAGE "SIC 1.0" alone cannot distinguish grammars.

Invalid canonical manuscripts shall never fall back
silently to permissive legacy interpretation.

Older R4 executables must not be assumed to enforce
an unimplemented canonical grammar discriminator.

## Proposed experimental layout

    canonical/
        token.go
        lexer.go
        parser.go
        ast.go
        diagnostic.go
        validate.go
        lower.go
        grammar.ebnf

    conformance/canonical/
        valid/
        invalid/
        equivalence/

This is a proposed layout, not a mandatory final
package decomposition.

Initial frontend development should remain isolated
from the existing qualified production implementation.

## Engineering sequence

1. Preserve the second design checkpoint.
2. Establish formal bounded C1 grammar.
3. Resolve lexical and expression contracts.
4. Establish positive and negative fixtures.
5. Construct strict canonical lexer.
6. Construct complete structured parser.
7. Establish static semantic validation.
8. Establish a qualified R4 integration interface.
9. Execute and qualify FirstLight.
10. Integrate advanced governance and coordination.
11. Execute and qualify Core Observatory.
12. Develop normalized Runic representation.
13. Conduct Distillation Experiment D1.

The execution bridge shall operate on validated
structures rather than crude textual keyword replacement.

## Existing engineering leverage

Preserve qualified facilities where equivalent:

- Adaptive exact INTEGER representation.
- Raw and canonical value representation.
- SIGIL storage and snapshots.
- Invocation outcomes.
- Return propagation.
- EPHEMERAL restoration.
- OMEN propagation and recovery.
- Confidentiality boundaries.
- ALTAR request and response behavior.

New semantic behavior requires new qualification.

## Gate numbering

The recovered campaign and original CREATOR_GATES
document contain differing proposed subdivisions.

Preserve both historical records.

Use the campaign sequence operationally without
claiming that original creator gate definitions
have been formally amended.

Canonical adoption and broad release require
separate Creator authorization.

## Current boundary

This checkpoint contains design documentation only.

It authorizes no release, executable replacement
or declaration of implementation conformance.

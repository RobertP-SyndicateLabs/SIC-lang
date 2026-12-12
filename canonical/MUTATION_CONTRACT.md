# Canonical mutation - H.3.2 preview

## Establishment

    SIGIL capacity AS INTEGER BE 120

BE establishes a computational binding.

## Transformation

    capacity BECOMES capacity - 85

BECOMES transforms an existing computational binding.
It is a contextual word, recognized after an instruction
destination identifier. It is not globally reserved.

The existing Mutation AST, semantic validation and runtime
implementation govern both admitted mutation spellings.

Existing obligations remain applicable:

- A mutation requires an existing compatible binding.
- Read-only contextual bindings cannot be mutated.
- TO ALTER grants detached local alteration capability.
- Explicit information protection must survive mutation.
- Existing lifetime and resource obligations remain applicable.

## Transitional compatibility

The former canonical SET destination TO expression spelling
remains accepted during the H.3.2 preview migration.

New canonical specimens use BECOMES.

Retirement of the former spelling requires a separate
qualification checkpoint and actionable migration diagnostic.

Historical manuscript grammar and computational behavior
remain unaffected.

This contract does not establish comprehensive confidentiality.
Protected control flow and authorized disclosure remain
separate outstanding governing responsibilities.

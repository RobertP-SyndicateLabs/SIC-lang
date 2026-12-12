# Canonical mutation - H.3.2

## Establishment

    SIGIL capacity AS INTEGER BE 120

BE establishes a computational binding.

## Transformation

    capacity BECOMES capacity - 85

BECOMES transforms an existing computational binding.
It is a contextual word, recognized after an instruction
destination identifier. It is not globally reserved.

The existing Mutation AST, semantic validation and runtime
implementation govern canonical mutation.

Existing obligations remain applicable:

- A mutation requires an existing compatible binding.
- Read-only contextual bindings cannot be mutated.
- TO ALTER grants detached local alteration capability.
- Explicit information protection must survive mutation.
- Existing lifetime and resource obligations remain applicable.

## Canonical migration

BECOMES is the sole canonical mutation spelling.
SET remains recognized lexically for a migration diagnostic.
The parser rejects SET destination TO expression before execution;
replace it with destination BECOMES expression.

Historical manuscript grammar and computational behavior
remain unaffected.

This contract does not establish comprehensive confidentiality.
Protected control flow and authorized disclosure remain
separate outstanding governing responsibilities.

# H.4d.4 ARCWORK mutation convergence

Canonical mutation remains destination BECOMES expression. A historical
RAISE SIGIL n BY amount maps to n BECOMES n + amount for an existing
INTEGER destination and exact INTEGER operand; LOWER maps to subtraction.
There is no second canonical ARCWORK execution engine or new keyword.

Both adapters already share sicInteger arithmetic and retained storage.
Computed replacement now shares lifetime-checked publication as well.
Historical RAISE and LOWER retain their asymmetric operand grammars,
missing-destination zero behavior, and RAISE binary64 compatibility.
Migration must establish a missing destination explicitly and reconcile
legacy coercion before using BECOMES. A historical SUMMON operand is
migrated to a separate typed SUMMON capture followed by mutation.

No rollback, full historical effect proof, or atomic cancellation
guarantee is introduced. Native qualification is pending.

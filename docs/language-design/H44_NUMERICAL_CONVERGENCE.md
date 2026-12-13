# H.4d.3a Numerical convergence foundation

The exact INTEGER kernel owns quotient, remainder and exact binary64
compatibility conversion. Canonical division retains truncated quotient
semantics. Historical division retains fractional binary64 semantics.
Historical converted remainder operands retain their existing int64
admission and truncation, then use the shared INTEGER remainder.

No implicit canonical numeric conversion or new fractional domain is
introduced. The historical binary64 result is not an exact rational
result, even when both operands are exactly representable.

This is a partial H.4d.3 checkpoint. Exact fractional representation,
explicit conversion grammar and their structured, protected, resource
and distillation contracts remain open. Native qualification is pending.

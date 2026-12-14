# H.4d.3c.3 Fractional contracts and explicit conversion

Candidate FRACTION domain is admitted in existing SIGIL AS, WORK
parameter, context and MUST YIELD contracts using the shared strict
runtime type match. Existing INTEGER division remains unchanged.

INTEGER(fraction) extracts a whole INTEGER only when the reduced
denominator is one. This is explicit and exact, never truncation.
FRACTION -3 OVER 4 is admitted without making ordinary subtraction from
a binding named fraction ambiguous. Group complex signed numerators.
Unary negation preserves fractional identity.

Protection inspection traverses conversion operands, rejects protected
fractional dependencies before evaluation, and retains runtime checks.
Protected fixed-cost bounds, JSON serialization, and fractional AWAIT
remain outside this candidate. Native qualification is pending.

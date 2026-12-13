# H.4d.1 Temporal convergence candidate

AWAIT is the authoritative temporal instruction. Its INTEGER expression
requires an explicit unit from NANOSECOND through HOUR, singular or plural.
Historical SLEEP remains a migration adapter, preserving valid fractional
seconds and historical coercion. Both adapters normalize to a checked
nonnegative host duration and use the existing execution lifetime wait.
Protected duration dependencies are rejected before evaluation and checked
again after evaluation. Host cancellation retains its identity.
Historical floating-point rounding and subnanosecond truncation remain
compatibility behavior, not canonical numeric semantics.
Native qualification pending.

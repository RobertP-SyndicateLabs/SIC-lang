# H.4 textual capability convergence

Baseline: 8cf60ad1f1a9e8164408a01d2dab64e0704d6b37.
Authoritative development: develop.
Candidate: gpt/h4-language-convergence.

Initial increment restores UPPER, LOWER, TRIM and LENGTH in canonical
manuscripts as contextual unary function names. Canonical operands
must be TEXT. LENGTH counts Unicode code points and yields INTEGER.
Other operations yield TEXT. Historical coercion remains at its
compatibility boundary; the Unicode computation is shared.

Existing dependency and consequence inspection traverses the unary
operand. The new operations are not admitted into the protected
fixed-cost effect subset until totality and accounting are qualified.
Ordinary TEXT size consequences remain an outstanding obligation.
No claim of timing or resource noninterference is made.

Predicates, literary syntax, JSON, temporal operations and remaining
historical capability migration follow. Native qualification pending.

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

## H.4b.2 literary predicates

CONTAINS, STARTS WITH and ENDS WITH normalize to binary expression
operations at comparison precedence. Both operands must be TEXT.
Historical functional spellings retain their compatibility behavior
and share the exact case-sensitive predicates. Canonical predicate
words are contextual, not globally reserved. Protected operands
participate in existing binary dependency inspection; the new
predicates are not yet admitted to the protected fixed-cost subset.

Literary refinement direction: distinctive sacred or arcane vocabulary
is appropriate when it identifies a precise computational concept.
Familiar technical terms and natural connectors remain appropriate
when they are clearer. The unary function spellings in H.4b.1 are
provisional pending vocabulary refinement; no additional aliases or
renames are ratified here. HANDS remains a historical internal family
name, not a required canonical manuscript construct.

## H.4b.3 preferred literary vocabulary

Creator direction selects TRUTH over VERITY for immediate clarity
and authority. TRUTH is accepted contextually at type positions
and normalized to the existing BOOLEAN semantic identity. BOOLEAN
remains accepted for compatibility during migration. TRUE and FALSE
remain the two literals; runtime rendering remains unchanged.
EXALT and HUMBLE are preferred source forms for UPPER and LOWER.
BEGINS WITH is preferred over STARTS WITH. All three normalize
to existing operations; existing spellings remain transitional.
TRIM, LENGTH, CONTAINS and ENDS WITH remain unchanged.
INSCRIPTION is a conceptual family, not an additional type or
runtime subsystem. Bare prefix transformations are deferred
until operand boundaries and precedence are explicitly designed.

Native qualification pending. No source-wide migration or final
compatibility retirement is claimed.

## H.4b.4 literary prefix grammar

EXALT, HUMBLE, TRIM and LENGTH accept a same-line unambiguous
operand without function-call parentheses. Prefix binding power is
7, equal to unary arithmetic negation and tighter than multiplication,
addition, comparisons and logical operators. Nested prefixes bind
right to left. Parentheses explicitly extend the operand domain.

EXALT message + suffix transforms message before concatenation.
EXALT (message + suffix) transforms the concatenated TEXT.
LENGTH message + 1 adds to the measured INTEGER.
Existing parenthesized forms remain accepted.

The preferred names remain contextual. Bare references and references
followed by an infix predicate or arithmetic operator retain their
identity. A prefix followed by a physical newline is not inferred
as a continuation. Ambiguous operand starts require parentheses.
The normalized AST and execution/protection mechanisms are unchanged.

Native qualification pending.

## H.4b.5 native qualification

Candidate a44482432c752500002788d76588b3a3b0bc7d45.
Exact tree 6dd3d84d2b77c69af57710ae9d705d543d73e9e8.
Evidence SIC-H4B5-TEXTUAL.LnqrGp.txt, SHA256
cd1647bec86c15b605d59db6e197cce338c07cf87198415ecd392e1170e51013.
Creator reports Go 1.26.4 android/arm64 exit zero, all targeted
and full regression, build and vet passed. No formatting changes.
Authoritative develop unchanged; candidate remains unadopted.

# H.6b - Canonical domain and numerical contract

Candidate convergence contract, not a release or adoption on main/develop.
The JSON companion is a machine-consumable manuscript corpus: concatenate
manuscript_header, body, and manuscript_footer; compare exact output bytes,
admission stage, diagnostic identity, and named consequence where specified.
The native compiler test consumes the same corpus rather than duplicating
the expected answers in a second table.

## Domain identity

INTEGER, FRACTION, BOOLEAN (preferred source spelling TRUTH), TEXT,
CODEX, LITANY and VOID are separately typed. No implicit cross-domain
numeric promotion, truthiness, parsing, or rendering is admitted.
FLOAT remains an internal compatibility representation; INVALID is not
a domain value. A fraction of 1/1 is not an INTEGER of 1. A TEXT of "1"
is not an INTEGER of 1. Observation metadata is excluded from identity.
Binding identity, authority, visibility and lifetime are independent
of the retained domain and its rendering.

## Exact numerical semantics

INTEGER uses signed exact mathematics, not a machine-word wrapping
arithmetic contract. Division truncates toward zero. For nonzero b,
a = (a / b) * b + (a % b), and a nonzero remainder has the sign of a.
Zero divisor and remainder failures use C1-R010.
FRACTION normalizes to lowest terms with positive denominator and zero
as 0/1. Same-domain arithmetic and comparison remain exact.
INTEGER(fraction) is explicit and rejects a non-whole result with
C1-R003. FRACTION remainder and mixed INTEGER/FRACTION arithmetic
are not admitted. TEXT(integer) explicitly realizes the decimal form.

## Structured identity and inscription

TEXT equality preserves exact sequences without normalization. LENGTH
counts Unicode scalar values, not bytes or grapheme clusters. Case
transformations, trim and case-sensitive predicates retain the existing
implementation's Unicode semantics; a target-independent Unicode data
version remains to be pinned before faithful cross-target distillation.

CODEX identity is independent of insertion order and compares decoded
keys and recursively typed members. Duplicate decoded keys are rejected.
LITANY identity is order-dependent; its INTEGER selector is zero-based.
VOID is the single null domain. These three domains do not implicitly
render through SAY; INSCRIBE ... AS JSON explicitly produces retained
TEXT. Structured JSON does not approximate decimals or exponent
numbers to INTEGER, nor serialize arbitrary FRACTION or FLOAT values.
JSON interpretation and inscription preserve the supported exact
scalar domains. JSON refinement's historical compatibility is H.6d.

Missing keys, out-of-range indices, extraction domain mismatches,
invalid JSON, and interpretation domain mismatches retain named
C1-R008 consequences. Admission and execution diagnostics are separate.

## Boundaries and qualification

Current implementation bounds (not final language-wide limits):
INTEGER magnitude 65536 bits; normalized FRACTION components use the
same magnitude bound; structured depth 64, nodes 65536, and byte
ceiling 4194304; canonical TEXT ceiling 4194304 bytes. H.6c must
reconcile abstract charges and operation-specific limit precedence.
This phase does not prescribe host allocation, instruction counts,
physical timing, transport encoding equivalence, or universal bounds.

The corpus exercises 48 manuscripts across seven domains. Additional
native checks exercise typed identity, observation separation, ownership,
round-trip fidelity, rejected internal domains, and selected ceilings.
These specimens do not exhaust all values, operators, Unicode cases,
resource limits or protected admission paths. Existing H.5 and H.6a
tests remain required. Production acquisition, historical publication
and conservative reachability enforcement remain untouched.

No new source spelling, domain, operator or coercion is authorized.
The current qualified behavior is the starting point for semantic
convergence, not a proof of every future distillation target.


## FR.1 separate experimental extension

The FR.1 candidate (not adopted) permits explicit `TEXT(fraction)` in
addition to INTEGER realization, yielding the normalized signed numerator,
slash, and positive denominator. Zero is `0/1`, a whole fraction retains
`/1`, and the ceiling is 39,460 ASCII bytes for admitted components.
The original 48 cases remain unchanged, including historical case ID
`text-realization-integer-only`, whose specimen is `TEXT(TRUE)` and
continues to refuse. FR.1 has a distinct oracle and regression suite.
No implicit conversion, inverse, new grammar, or typed JSON FRACTION
domain is introduced. Explicit `INSCRIBE TEXT(f) AS JSON` transports
ordinary TEXT, not rational domain identity. Protected fractional
dependencies remain excluded before evaluation. This does not establish
physical timing or full noninterference.

## APP.3 candidate: ordinary immutable collection operations

These separately gated additions extend the existing CODEX/LITANY domains
without changing the historical 48-case corpus.

- `COUNT source` yields INTEGER, counting the immediate CODEX fields or
  LITANY items (not recursive nodes, bytes, or TEXT length). An empty
  collection has count zero.
- `KEYS source` requires CODEX and yields a newly owned LITANY of all
  exact TEXT keys in the existing ordinal UTF-8 order. No normalization or
  locale collation is performed.
- `MERGE left WITH right` requires two CODEX operands and yields their
  shallow union. When an exact decoded key appears in both, the explicit
  right operand replaces the entire left member (not a recursive merge).
  Both original values remain immutable. Repeated replacement does not
  double-count discarded values against retained-structure ceilings.

These are contextual expression prefixes with the established structured
precedence. Use parentheses around compound operands. Bare names remain
ordinary identifiers where no prefix operand follows. No implicit rendering,
conversion, in-place mutation, collection I/O or new publication authority
is granted. Existing JSON construction, EXTRACT and INSCRIBE are unchanged.

Ordinary operands only: the established structured/extraction consequence
gate conservatively rejects potential protected dependencies before operand
evaluation; runtime checks defend the same boundary. Both operands of
MERGE are evaluated in source order. All operations retain evaluated
observation dependencies and use ordinary canonical expression charges.
KEYS and MERGE poll cancellation before each immediate component (as well
as expression/publication checkpoints). Logical entry charges are not an
assertion of constant host work; existing node, byte and depth ceilings
remain, separately from the stream profile's smaller retained-state limits.
Outside admitted domains static CHECK rejects; runtime domain mismatch
is C1-R003, structure ceiling C1-R001, protection C1-R021, cancellation
C1-R018. Neither Runic route admits these new operations. No broad protected
collection, deep-redaction, recursive merge, arbitrary collection sorting
or general I/O guarantee is established.

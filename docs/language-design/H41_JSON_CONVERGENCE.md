# H.4c.1 JSON text reconciliation

REFINE JSON FROM operand is a contextual prefix expression at binding
power 7. Its input and result are TEXT. It shares the historical
compactJSONText computation (UseNumber, single JSON value, Go JSON
marshal). This preserves numerical lexemes and existing object
normalization behavior; duplicate keys follow the existing decoder
policy. It is not a cryptographic canonicalization standard or a
retained RECORD/JSON data type.

Invalid public JSON raises OMEN invalid_json. Protected input is
rejected before evaluation through consequence admission, with a
runtime outcome check before parsing. The protected fixed-cost subset
does not admit this expression. Existing historical BIND/WRITE JSON
semantics are unchanged; their protected validation consequences and
ALTAR publication differences require later explicit reconciliation.

INSCRIBE and INTERPRET remain candidates for actual structured-value
serialization and interpretation. No structured type is introduced
by this increment. Native qualification pending.

## H.4c.2 immutable structured foundation

Creator vocabulary direction: CODEX replaces the proposed RECORD;
LITANY replaces the proposed SEQUENCE. VOID is explicit absence.
CHANT retains its established manuscript meaning. STRAND and CHAIN
remain available for later concept-specific design, not aliases.

No source syntax or automatic JSON interpretation is enabled by
this increment. CODEX has unique case-sensitive UTF-8 keys, sorted
internally; LITANY order matters. Empty collections, explicit VOID
and missing members remain distinct. Construction copies caller-owned
slices; nested values share immutable representations. A private
pointer retains existing comparable scalar and binding snapshot
layouts. Structural identity uses recursive domain and member
equality, not pointer identity. Implicit rendering remains unsupported.

Initial candidate limits: depth 64, expanded nodes 65536, aggregate
key and scalar payload bytes 4 MiB. Shared subtrees count at each
occurrence. These are logical construction ceilings, not precise
heap consumption estimates. FLOAT is excluded until an exact
fractional domain policy is established. JSON numeric fractions and
exponents are not silently approximated. No new protected effect
admission or external publication authority is granted.
Native qualification pending.

## H.4c.3 typed JSON interpretation

INTERPRET operand AS JSON TO YIELD domain constructs a retained typed
value. The source operand uses binding power 7; parentheses extend
its scope. CODEX, LITANY and VOID are recognized contextually as types.
INTEGER, TEXT and TRUTH results are also supported. No implicit
coercion between domains is permitted. JSON integer tokens use exact
bounded INTEGER; fraction and exponent tokens are rejected. Duplicate
decoded object keys are rejected. JSON string escape decoding follows
Go encoding/json, including its replacement behavior for unpaired
surrogate escapes; strict scalar escape validation is deferred.

The decoder admits depth, node count and source bytes before or
during construction, with lifetime checks per value. Constructors
retain existing immutable value bounds. Public invalid input raises
invalid_json; a valid value with a different declared domain raises
json_domain_mismatch. Resource ceiling errors retain R001. Protected
interpretation is rejected before evaluation and checked again before
decoding. No protected fixed-cost subset expansion is claimed.

Structured publication and member access remain separate increments.
Existing render rejects implicit structured serialization. Native
qualification pending.

## H.4c.4 MANIFEST and EXTRACT

Creator-approved vocabulary balances professional clarity and literary
identity: REFINE, MANIFEST, EXTRACT, INSCRIBE. MANIFEST is the preferred
source spelling of INTERPRET, which remains transitional compatibility.
Both normalize to the existing interpretation AST and execution.
DRAWING UPON retains contextual accessibility semantics.

EXTRACT selector FROM source TO YIELD domain accepts TEXT selectors
for CODEX and INTEGER selectors for LITANY. Both operands bind at
precedence 7; grouping extends their scope. LITANY indexing begins at
zero. Negative and out-of-range indices are rejected before host
integer conversion. Missing fields raise missing_member; invalid
indices raise index_out_of_range; incompatible result domains raise
member_domain_mismatch. VOID is a valid retained member, not a
substitute for a missing member. Extraction never mutates its source.

Potentially protected selectors or sources are rejected before
evaluation, with runtime taint verification. No new protected
fixed-cost effects or implicit serialization are authorized.
Native qualification pending.


## H.4c.5 explicit JSON inscription

INSCRIBE operand AS JSON yields TEXT from the six admitted domains.
CODEX keys retain sorted order; LITANY retains element order.
INTEGER is exact decimal; TRUTH and VOID use JSON literals.
Strings use Go JSON escaping. This is deterministic serialization,
not a cryptographic canonical JSON standard. Output bytes, depth
and nodes are bounded. Cancellation is checked per value.
Protected operands are rejected before evaluation, with a runtime
taint check. No implicit rendering or disclosure authority is added.
Temporary host allocations are not a precise memory bound.
Native qualification pending.

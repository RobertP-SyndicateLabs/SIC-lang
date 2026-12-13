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

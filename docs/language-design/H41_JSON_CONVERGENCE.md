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

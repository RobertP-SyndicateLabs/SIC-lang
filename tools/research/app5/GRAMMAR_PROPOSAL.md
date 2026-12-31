# APP.5 linguistic alternatives — decision pending

These four parenthesized expressions are executable in the isolated candidate.
They are **not** approved final names or grammar and must not be silently
activated in maintained SIC. No globally reserved word is introduced.

| Operation | Proven research form | Suggested literary form for Creator review |
|---|---|---|
| Construct one CODEX member | `FIELD(key, value)` | `FIELD key WITH value` |
| Immutable LITANY extension | `APPEND(list, value)` | `EXTEND list WITH value` |
| Split TEXT on one scalar | `SPLIT(text, delimiter)` | `SPLIT text AT delimiter` |
| Exact decimal TEXT interpretation | `DECIMAL(text)` | `INTERPRET text AS DECIMAL TO YIELD FRACTION` |

The research forms are short, explicitly delimited, composable, and cannot
capture an ordinary bare identifier or next-line mutation. They are familiar
to developers and easy for AI tooling to construct, but look more like
function calls than existing SIC manuscript phrases.

The literary forms communicate the two-operand order and direction alongside
existing MERGE/EXTRACT/INTERPRET vocabulary. FIELD and EXTEND yield a new
immutable value, never alter the original binding. EXTEND avoids the reversed
operand order implicit in `APPEND value TO list`. SPLIT's AT is explicit;
the current research contract restricts the delimiter to one Unicode scalar
and retains empty segments. DECIMAL is interpreted exactly as a FRACTION,
not as a new machine floating-point type. The longer realization matches
existing JSON interpretation patterns, but broadens the language's
existing contextual INTERPRET grammar and needs independent parser/admission
qualification.

The literary alternatives are not implemented or tested here. Before adopting
any, define separation/precedence and preserve contextual identifiers
(including key/with/at/decimal and following-line assignments), malformed
clause diagnostics, source-order refusal/cancellation and output/accounting
equivalence. Retaining parenthesized forms as the first stable research form
would be the lower-risk implementation choice; do not reserve these words
globally. Syntax preference should not be conflated with achieved semantics.

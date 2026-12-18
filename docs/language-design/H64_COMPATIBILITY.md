# H.6d - Historical and canonical compatibility

Candidate contract at b0bc898. The JSON inventory separates historical
expression results, canonical SAY output or runtime code, JSON refinement,
typed interpretation followed by inscription, and duration conversion.
Successful SAY results include one additional LF in the output stream.
Historical error strings are fixture observations, not new diagnostic IDs.

## Evaluation and division

The historical expression adapter uses eager evaluation of AND and OR.
Canonical evaluation checks both sides statically and may skip the right
side at runtime. An unneeded division by zero therefore changes the
observable consequence. Preserve eager evaluation when translating a
historical source unless evaluating the omitted expression is proven
irrelevant to effects, consequences, provenance and accounting.

Historical slash uses the floating numeric compatibility path. Canonical
INTEGER division truncates toward zero. For example 7 / 2 yields historical
3.5 and canonical 3. A FRACTION preserves a rational quantity but changes
domain, rendering and potentially historical rounding. Automatic conversion
requires a separate compatibility decision.

## JSON

Historical compactJSONText and canonical REFINE JSON FROM share textual
normalization. For the sampled inputs, numeric token spelling survives
and the last duplicate scalar value wins. Typed MANIFEST rejects duplicate
keys, decimal numbers and exponents. Its INTEGER domain normalizes negative
zero. Refinement may erase evidence of duplicate keys. When typed rejection
is required, interpret the original input directly. Avoid inserting a
refinement pass. Multiple documents and malformed JSON fail on both paths.

## Temporal conversion

Historical SLEEP accepts seconds with optional FOR and SECONDS. Its float
adapter scales to nanoseconds and truncates toward zero after range checks.
Canonical AWAIT requires an INTEGER and an explicit unit. Singular and
plural forms normalize to the same unit. Preserve historical duration
only where conversion to the chosen integer unit and range is justified.
Keep spelling and source mode explicit until grammar adoption is decided.

## Evidence boundary

The historical tests call the expression parser, JSON normalizer, SLEEP
handler and conversion adapters. Canonical cases run through checked
manuscripts, with nonzero duration comparisons performed at the conversion
boundary to avoid long sleeps. Zero waits exercise both execution paths.
Cancelled waits and JSON refinement are probed independently. These tests
do not establish scheduler timing or full historical file or CLI parity.
No grammar, production behavior, retirement or branch adoption changes.

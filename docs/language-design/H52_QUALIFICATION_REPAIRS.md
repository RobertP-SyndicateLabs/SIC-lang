# H.4d.7 corrective qualification

R1 restores source-aware historical SLEEP duration diagnostics and
classifies canonical INTEGER magnitude limits as C1-R001. Arithmetic
failures retain C1-R010. Native rerun is required.

R2 rejects unpaired UTF-16 surrogate escapes in strict MANIFEST /
INTERPRET JSON, including object keys and nested values, before host
decoding. Paired escapes, actual U+FFFD, and escaped literal backslashes
remain valid. Existing UTF-8, duplicate-key, depth, node and byte
admission is retained. The bounded preflight observes lifetime checks.
Historical BIND/WRITE and canonical REFINE retain the compatibility
text normalization contract; their lossy Unicode behavior remains a
documented distinction, not strict typed interpretation.

The original candidate passed compilation, targeted tests, protection
and lifetime tests, build and vet on reported Android Go 1.26.4; its
full regression failed TestSleepNegativeDurationErrors. Independent
review reported the same failure. No repaired candidate is qualified
until an unfiltered native suite succeeds.

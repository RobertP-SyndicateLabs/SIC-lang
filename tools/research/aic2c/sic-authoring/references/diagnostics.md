# Structured and CLI diagnostics

Use the maintained CLI first: `sic analyze --canonical source.sic`.
Check exit status and exact error identity, not prose similarity. For
example C1-S004 is an inaccessible/unbound SIGIL, C1-S005 a semantic
domain mismatch, C1-R010 a division-by-zero runtime refusal.
Missing selected WORK, unsupported WORK signature/subset, invalid input,
and runtime refusal are distinct; do not infer eligibility from CHECK.

Optional research AIC.1b is read-only CHECK, not a service. An already
built, trusted aic-check binary from the exact public checkpoint can be
queried using `aic-check capabilities` and
`python3 example-client.py /path/to/aic-check /approved/source.sic`
(the client is in that checkpoint's tools/research/aic1b directory).
The manifest specifies exact request/response shapes including
source_sha256, canonical padded base64 source bytes and baseline/tree/
manifest SHA commitments. Compare exact live capability bytes with the
bundled offline manifest; source digest is not authentication. The client
does not execute the manuscript. The research checker implements only
capabilities and CHECK; run/runic/deploy/translate/format are unsupported.
Treat statuses separately: check_passed=0, check_refused=1,
request_error=2, unsupported_request=3, tool_error=4.
Spans use zero-based byte offsets, one-based lines and Unicode
code-point columns, end exclusive. Exact diagnostic wording may reveal
source information. Do not send sensitive input to untrusted hosts or
models. The checker requires caller-supplied OS isolation and time/memory
limits; its request limit is 6291456 bytes, source 4194305 bytes,
response 65536 bytes. For the full registry inspect the bundled
[manifest](../assets/capabilities.json) and pinned authority files.

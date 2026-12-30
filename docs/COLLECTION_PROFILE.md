# Maintained ordinary native collection operations and catalog audit (Integration VII)

Integration VII maintains three pure Canonical expressions, also admitted in the
explicit JSONL stream profile. It does not alter either Runic route, add
implicit dispatch, or permit arbitrary input access.

```sic
SIGIL prior BE MANIFEST "{\"arrival\":7,\"remaining\":10}" AS JSON TO YIELD CODEX
SIGIL delta BE MANIFEST "{\"remaining\":3}" AS JSON TO YIELD CODEX
SIGIL next BE MERGE prior WITH delta
SIGIL fields BE KEYS next
SIGIL amount BE COUNT fields
```

`next` retains arrival 7 and remaining 3; `prior` remains unchanged.
`fields` is the exact ordinal sequence ["arrival","remaining"] and
`amount` is 2. MERGE is a shallow CODEX union with right precedence.
COUNT counts immediate CODEX members or LITANY items. KEYS returns a
LITANY of exact TEXT keys. No hidden JSON encoding/reparse is required
for those operations. See [domain contract](language-design/H62_DOMAIN_CONTRACT.md)
for boundaries and protected/observation handling.

## Historical catalog audit

`examples/seismic_catalog_audit.sic` accepts a bounded historical catalog
of 1–200 rows in the explicit stream profile. Each row contains exactly one
key prefixed `eq:` (total key length 4–64 Unicode scalar values), whose
value contains exactly two typed INTEGER members:

```json
{"eq:example":{"mag_milli":4700,"depth_m":384941}}
```

Units are thousandths of the reported magnitude, and whole meters of
reported depth. This particular profile accepts magnitude 4.5–10.0 and
depth 0–1000km; this is an application-domain filter, not a language
constraint. It rejects malformed or unexpected shape, duplicate event
keys (including non-adjacent duplicates), and empty input. The source
maintains immutable admitted event state with independently counted
members, classifies magnitude and depth bands, finds the maximum magnitude,
and sums reported depths. It does not treat magnitudes as energy or make
scientific predictions, real-time alerts or hazard judgments. The result
is a descriptive audit of the supplied bounded snapshot, not proof of
catalog completeness or official seismic assessment.

```sh
sic stream examples/seismic_catalog_audit.sic catalog.jsonl
sic stream examples/seismic_catalog_audit.sic < catalog.jsonl
```

External CSV requires a format adapter to the stream's defined JSONL
wire; the app itself performs all eligibility, duplicate and aggregation
decisions. The implementation retains native event entries; only small scalar
counter overlays are explicitly constructed via JSON. No full state
serialization/batching or helper-language aggregation is required. The
application's fixed upper bound and the separate 32 KiB / 2048-node stream
state limit both apply. The main reading route remains ordinary canonical
`sic run`; `sic stream` is always explicit. No performance superiority
claim or general-purpose collection completeness is established.

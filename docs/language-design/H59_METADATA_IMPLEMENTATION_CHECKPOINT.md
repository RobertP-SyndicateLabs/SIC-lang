# H.5b-f initial implementation candidate

Six increments establish immutable bounded observation metadata,
recursive expression association, storage and restoration fixtures,
CHOIR dependency combination, inherited ALTAR freshness checks, and
a conservative protected proof restriction.

Protection remains the established explicit-flow taint and binding
marker contract. No second protection source is introduced.
Observation metadata is an optional immutable association on sicValue,
excluded from domain identity/rendering, so existing retained-value
storage and return paths preserve it without another storage engine.
This is a deliberately conservative execution-wide dependency summary,
not precise per-expression provenance. It retains the earliest expiry
and never copies acquisition or publication authority.

H.5c and H.5d are initial increments, not complete migration gates.
H.5e addresses a candidate inherited-data publication path but requires
native deterministic and process-level verification. H.5f only
restricts observation-dependent atoms in the fixed-cost proof; broader
protected size-dependent arithmetic and text resource channels remain
open. Do not claim physical timing equivalence or full confidentiality.

Existing response eligibility and historical compatibility are intended
to remain unchanged. Native gofmt, compilation, unfiltered tests, vet,
build, race detection and independent review are required before adoption.

# APP.3 — External historical catalog audit and native collection operations

**Result: Linux AMD64 correctness and full H7/H68 including race PASS.**

**Scope:** isolated production-candidate qualification, not automatic
adoption, deployment, or general-purpose coverage claim.

Maintained parent: `f9963d434850457e7fa5917676a0bee28cb27471`
(parent tree `061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`).
Candidate tree: `1c1fd3c22a30b270844483cb2a1fcdd8069178ac`.
Local candidate commit: `549364b729d0095f511879d585eb233ddf1e39d6`.
The local commit is not a remote ref; APP3.patch reproduces the exact
candidate tree. Exactly 19 changed paths, listed in CHANGED_PATHS. No
other research candidate, automatic dispatch, new I/O authority, skill
distribution, host trials, or main alteration is included.

## Implemented application-first changes

Integration VI can stream strict JSONL, but the existing ordinary CODEX and
LITANY domains expose typed construction, extraction, equality and
inscription without native cardinality or key enumeration. Prior APP.2
reconstructs entire JSON objects to compare shapes and update state.

The APP.3 candidate adds contextual pure expressions:

| Expression | Input | Output | Defined meaning |
|---|---|---|---|
| COUNT source | CODEX or LITANY | INTEGER | Immediate field/item count |
| KEYS source | CODEX | LITANY | Exact TEXT keys in ordinal UTF-8 order |
| MERGE left WITH right | CODEX, CODEX | CODEX | Immutable shallow union; explicit right value replaces whole same-key left member |

Existing contextual identifiers, TEXT LENGTH, strict JSON, typed
extraction and all prior grammar remain unchanged. No global reserved
words were introduced. Compound operands use parentheses under existing
structured-prefix precedence. MERGE is not recursive or in-place;
its inputs are independent of the new result. Immutable nested members
may be shared; owning slices are fresh. Exact output structure ceilings
rather than discarded overwritten values govern MERGE. KEYS and MERGE
check lifetime before each component, in addition to existing canonical
entry and final checkpoints. Count is O(1); KEYS and MERGE are bounded
linear scans over already canonical CODEX order, with no JSON round trip.
All three use ordinary canonical expression charges, not host-operation
counts. The protected structured/extraction consequence gate rejects
potential protected dependencies before evaluation, including a malformed
left operand preceding a protected right operand. Runtime taint defense
is retained. Evaluated observation dependencies are combined through
existing machinery and kept in continuation reachability.

The source app uses those operations through the real canonical JSONL
stream CLI: it checks exact record shape and typed fields, bounds IDs
and numeric domains, records unique event entries, refuses duplicates,
carries immutable state, computes magnitude/depth categories and maximum,
and publishes exactly one ordinary final JSON TEXT record after EOF.

MERGE avoids reconstructing the entire retained event map at each step;
one small seven-field scalar counter overlay per record is still explicitly constructed
with existing MANIFEST. No new generic list sort, arbitrary list mutation,
deep merge, general filesystem access or implicit JSON conversion was
introduced. Runic remains unchanged and explicitly excludes these
collection expressions. No performance improvement is claimed.

## Independent real data and reproducible result

The fixture is an actual public USGS historical ComCat CSV query (global
earthquake events, magnitude >= 4.5, 2024-01-01 through 2024-01-08 UTC),
accessed 2026-12-30. See provenance.txt for precise query, source
credit, size and digests; the original CSV and exact normalized JSONL
snapshot are included. The source service may revise historical entries;
the pinned snapshot is the reproducible experimental input.

The format adapter uses Decimal to multiply factual magnitude and depth
by 1000, projects the ID and two numeric fields, and preserves all source
rows and order. It performs no eligibility or duplicate decision,
classification, aggregation, filtering, or application-state transfer.
The independent qualification uses Fraction against the original CSV to
check all 178 normalized records, then independently computes expected
counts, maximum and exact depth sum. The canonical stream application
produces the following actual output by both file and stdin:

```json
{"events":178,"mag_4_5_to_5":145,"mag_5_to_6":31,"mag_6_plus":2,"shallow_lt_70km":140,"intermediate_70_to_300km":29,"deep_ge_300km":9,"max_magnitude_milli":7500,"depth_sum_m":10187887}
```

Magnitude bands are [4.5,5), [5,6), [6,10] in this deliberately bounded
profile. Depth bands are [0,70), [70,300), [300,1000] km. The maximum
reported magnitude is 7.5, and the exact sum of reported depths is
10,187,887 m. The totals are descriptive properties of the supplied
snapshot, not an earthquake forecast, scientific hazard model, event
authenticity or completeness guarantee. Out-of-profile depths/magnitudes
are refused (not silently clipped). The app rejects empty input and caps
at 200 events; other catalogs need an appropriately developed profile.

One process, 178 external rows, 9,454 JSONL bytes, 32,835 logical
canonical charges across Begin, Accumulate and Conclude. No Python
aggregation or batched state handoff occurs. Python is used only to
normalize the different external transport format and independently
qualify behavior; the normalized file runs directly through SIC.

## Qualification inventory

- 160 deterministic independent Go standard-library map-oracle comparisons
  on real canonical manuscripts, including nested LITANY/CODEX, null,
  BOOLEAN, exact large INTEGER beyond binary64 precision, overlapping keys, exact retained inputs and
  ordinal key enumeration. Contextual names COUNT/KEYS/MERGE keep legal
  ordinary reference positions (including explicit uppercase probe); exact Unicode key identities remain
  distinct. No prior source grammar case was changed.
- Four wrong-domain frontend/execute controls, fifteen payload-independent
  protected dependency refusals, direct observation continuation retention
  checks on all operators, and both Runic routes refuse the new expressions.
- Exact and excess 65,536-node and 4,194,304-byte union boundaries;
  overlapping full boundary values retained only once; 64 concurrent
  immutable shared-input/nested ownership controls.
- Exact logical charges and cancellation-prefix accounting: COUNT 2
  charges/4 polls; KEYS 2/7; MERGE 3/10 on the pinned operand specimens.
  Every budget and cancellation cutoff was exercised (7 lower budget
  prefixes, 21 real context-cancel injection prefixes). The pinned poll
  schedule is separately checked against field-check omission.
- 60 actual CLI observations: 31 success, 26 refusal, three live
  cancellation exits 130 with empty output. Plus one independent CSV oracle
  summary. This includes real file/stdin/reversed input, 24 independently
  generated datasets, exact input-domain boundaries, 200/201 event cap,
  duplicate late rows, strict JSON and nested typed validation, missing
  LF, malformed/extra/missing fields, and both explicit Runic refusals.
  Signal tests leave input open and exercise SIGINT/SIGTERM before EOF.
- Four modified implementations trigger named behavioral failures:
  transitive instead of immediate count; reversed keys; wrong collision
  precedence; omitted pre-payload protection gate. The additional omitted
  component lifetime-poll variant is detected by the pinned schedule.
- H60 source registry regenerated with all 53 diagnostic identities
  preserved; H61 reviewed source fingerprints and reference counts
  reconciled, existing meanings unchanged. H62 application extension
  recorded without altering the 48 historical cases. Full H7/H68 qualification (Go 1.26.4 Linux AMD64, Python 3.12.16, race=1),
  fresh reconstruction and exact evidence details are archived separately. The public patch was freshly applied to the authenticated parent; exact candidate tree, CLI transcript and API statistics reproduced byte-for-byte, focused collection tests and H60/H61/H62 checks passed.

See `evidence/` for observed tests and deterministic artifacts. CLI
qualification records actual stdout and exit status and independently
tests the expected substring in refusal diagnostics. Paths and raw
platform-specific diagnostics are not retained in deterministic CLI rows.

## Replay

Run `bash tools/research/app3/reproduce.sh /path/to/repository /new/results`
from the published research checkout after fetching the exact parent commit.
It verifies the manifest, reconstructs the exact candidate tree into a
disposable clone, replays the transport projection, tests real CLI/API,
checks pinned cancellation schedules and all five negative controls, then
executes H7/H68. Go 1.26.4 and Python 3.12+ required. Linux requests full race
qualification; other platforms explicitly record no race run. Android ARM64
has not been physically qualified in this package. Requires no live network
for data replay; all snapshot material is included.

The result is a bounded ordinary Canonical/stream implementation candidate
suitable for independent review and separate physical correctness
qualification, not authorization to merge. Formal general collection
correctness, general protected collection computation, native collection
Runic lowering, arbitrary collection size or depth, and performance
characterization remain outside this campaign.

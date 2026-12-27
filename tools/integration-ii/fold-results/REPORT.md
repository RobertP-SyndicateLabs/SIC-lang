# Integration II / capability research — physical Android ARM64 qualification

**Disposition:** owner-operated physical Android ARM64 correctness reproduction
accepted within the tested contracts, subject to the usual separate integration
decision. No benchmark, peak-memory, Android race, general confidentiality, or
production fleet claims. The original evidence is privately preserved.

Public reproduction checkpoint:
`cf4af8f74dcc6b3ccedfeea9eec6fd30fc4476a9`
(tree `0f7aebdf230a30f60465225ad1459b51c7dce639`). Maintained base:
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`.
The physical owner ran Go 1.26.4, native android/arm64, CGO=1, Python 3.13.13.
No personal device name, local path, exact timestamps or private raw logs are
published here. The four owner-provided ZIPs were authenticated against their
reported SHA-256 values; all 140 internal entries matched. Results below are
independently recomputed from the archived evidence and the exact public
Linux references, not an independently operated second Android device.

## Integration II

Exact PR #3 candidate `ebbba06b334db4eb73450c41c98d80c839313693`,
tree `2f9f266fabee4aeafc204e3889376724c6423269`, parent maintained base.
The host's candidate and baseline executable checksum verification passed.
H7/H6, ordinary full regression, build, vet, diagnostic inventory, H66 CLI,
H71 positive/negative, 14 named contracts on one and four Go processors,
and live Runic budget and cancellation gates passed. Android race was not
run: the previously qualified Linux candidate and GitHub CI run 52134254683
covered race. The generated logs independently contain every PASS seed
0 through 4,351 exactly once; 256 + 4,096 disjoint seeds, 3,584 + 57,344
comparison counts = 60,928; 8 + 185 = 193 expected ceiling refusals.

Decoded process record equality: 107 pairs, 103 entirely identical status,
stdout and stderr; four intended missing-WORK diagnostic changes (Missing,
compute, empty name, escaped line break). All 96 historical H62 pairs equal.
The public derived process table omits raw hexadecimal output, which can
encode incidental temporary paths, and gives exact equality/status outcomes.
The seed table records actual distinct passing seeds, not timing.

## FR.1 — explicit exact fraction text

The reconstructed Android tree was the exact qualified candidate tree
`a66025898d1e195da421942d13ba2e3e8a475441`; the local commit hash is
not relevant to tree equivalence. The focused arithmetic oracle passed
1,308 tests (1,117 inline, 191 expanded, two maximum 39,460-byte realizations);
18 transport/refusal fixtures; budget, cancellation, ownership and concurrency
gates. The archived 134 CLI comparisons (132 unchanged, two intentional
admissions) and exact example output were independently compared byte-for-byte
with the published Linux files. H7/H6 full non-race qualification passed.
The existing grammar, protected restrictions and JSON semantics remain intact.

## COV.1 — ordinary exact INTEGER quotient/remainder

All source and fixture checksums passed, 4,818 mathematical/API comparisons,
1,979 execution prefixes, 319 new malformed controls, 256 concurrent
invocations, and actual context cancellation on one/two Go processors.
Historical CLI 56 pairs, six policy budget limits, H71/H7 and live cancellation
passed. All 6,157 archived CLQ witnesses matched. All eight deliberately
defective disposable variants were detected and restored. The raw observed
oracle, prefix and ordered-trace JSONL bytes exactly match the decoded
public Linux gzip files. Independently counted 1,979 ordered traces and
116,652 events including 1,589 binds, 2,773 commits and 336 clears.
The published Linux data can be used to reproduce these hashes without
duplicating the same rows. No new performance measurements.

## Fleet Reserve Audit E.1a — existing canonical runtime

All 33 applicable frozen public fixtures (14 successes and 19 refusals with
zero stdout), 33 row-attempt witnesses, two malformed controls, nine deliberate
policy mutations, four direct CLI cases, 1,207 budget prefixes, 1,720
cancellation checkpoints, 844 coincident boundaries, 64 independent concurrent
invocations, eight actual asynchronous cancellations, and writer failure
behavior passed. Ordinary regression and vet passed. Five structured CLI,
row-attempt, malformed and negative-control record files were independently
compared byte-for-byte to the public Linux results. In the synthetic example
a $1,000 budget with $200 mandatory reserve and $500 per-request cap admits
$800, defers two requests for incomplete evidence, refuses one above the
cap and one violating the reserve. Editing the single reserve constant to
$300 independently reproduces $699.99 remaining. The frozen application
uses existing canonical SIC. It is synthetic, deterministic and offline; it
does not authorize purchases, maintenance decisions, safety decisions, or real
effects. External E.1b transport (14 cases) and an unfamiliar reader study
remain unqualified. Failing output writers can partially emit bytes; the
completed END record and success status are required.

## Scope and next gates

Integration II PR #3 is the only maintained candidate eligible for separate
final Creator review. It changes CI triggering, bounded generated testing,
and the narrow missing-WORK host diagnostic; canonical remains default and
Runic opt-in. Qualification does not activate FR.1/COV.1, change public grammar,
merge main, or establish that checks are required by branch protection.
FR.1 and COV.1 are independently qualified experimental candidates, not a
combined candidate. H.5f-D1 remains confidential proof-only research.
Fleet E.1a establishes a useful executable application witness and a basis for
comprehension and practical adoption tests, not an external user or general
superiority claim. No physical race tests, timing campaign or release occurred.

## Evidence preservation

The original four archives and their manifests are retained privately. This
public-ready review is a minimal derived record of the physical qualification,
with exact deterministic comparison hashes and status/equality data but no
raw identifying paths, host identifiers or private notes. The reports are
not a claim of independent hardware operation.

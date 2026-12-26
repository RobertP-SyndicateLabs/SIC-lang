# R.3b.2c — independent admission cost decomposition

**Investigation only.** Existing exact-size R.3b.2b producer, general
numeric R.3b.1a reference and canonical ef70e8d are unchanged. No admission,
verification, grammar, evaluator or production implementation changes.
Pinned exact-size direct producer commit 761897284351a283c6c1485c8c4d4e49dd0a3a50
tree bdd1484bbc6bfcb9c91b4f89896dcb06da772130. Research overlay tests only.

The scratch benchmark calls the actual complete source-only exact-size
admission routine. It independently regenerates and compares the admitted
compact stream before each benchmark group. Exact replay, malformed stream,
ownership, concurrent, bounds and unsupported-route smoke tests passed.
Initial replay-count test selected without its historical replay producer
failed as expected and is retained; it is not a candidate failure. The
proper R3b2b smoke suite then passed.

520 component measurements: four source shapes (counter, conditional,
nested and wide structure) × 13 phases × 5 repeats × 2 sequential pinned
CPU sessions (4,5), Linux AMD64 EPYC 9V74, Go 1.26.4, PGO off. 50ms targets.
These are individual phase medians, not additive or a new paired adoption
claim. Wide is the source shape; wide runtime input is not involved in
preparing the manuscript. Separate full admissions exclude invocation or
process startup. Isolated count and fill operate on a checked tree;
independent regeneration includes a fresh CHECK. Generic lower-only
separates the latter's checked-tree construction cost. Compare uses the
same exact reflect.DeepEqual as admission. Fidelity and structural
verification inspect the actual decoded compact plan. Complete verifier
uses the unchanged combined verification routine. Constructor sink captures
only wrapper allocation, not the complete private admission or copy route.

### Measured components

| Phase | Counter (us) | Conditional (us) | Nested (us) | Wide (us) |
|---|---:|---:|---:|---:|
| Full exact | 111.939 | 164.196 | 249.649 | 140.249 |
| Full preferred | 106.488 | 160.635 | 305.037 | 147.135 |
| Initial CHECK | 23.120 | 37.203 | 56.339 | 32.133 |
| Count alone | 0.065 | 0.142 | 0.268 | 0.094 |
| Count + exact fill | 2.987 | 5.141 | 8.930 | 3.768 |
| Generic lower only | 5.965 | 9.960 | 17.624 | 7.093 |
| Decode actual | 1.899 | 3.006 | 6.442 | 2.655 |
| Independent CHECK + regenerate | 33.218 | 48.983 | 91.082 | 41.972 |
| Exact comparison | 7.940 | 15.703 | 27.402 | 11.700 |
| Independent source fidelity | 2.208 | 3.003 | 6.056 | 3.014 |
| Structural and cycle audit | 17.538 | 33.396 | 61.094 | 30.759 |
| Construct wrapper | 0.081 | 0.081 | 0.093 | 0.091 |
| Combined verification | 63.628 | 118.099 | 191.118 | 99.447 |

The phases overlap (e.g. combined verification already includes decode,
regeneration, exact compare, fidelity and structural audit). Do not sum
to predict total latency or infer exact removable time from static shares.

### Allocation traffic

| Phase (nested) | B/op | allocations/op |
|---|---:|---:|
| Complete exact admission | 203,066 | 743 |
| Initial CHECK | 46,456 | 143 |
| Count + fill | 11,840 | 12 |
| Actual decode | 12,288 | 2 |
| Independent CHECK + regenerate | 75,992 | 168 |
| Exact comparison | 224 | 2 |
| Fidelity | 1,192 | 21 |
| Structural audit | 54,904 | 394 |
| Combined verification | 144,607 | 587 |

Count itself consumes no allocations and less than 0.3us. Further count
optimization is not the priority. Verification costs substantially dominate
the producer; short WORK performance remains admission-bound.

Source audit distinguishes removable physical duplication from independent
semantic obligations. Both initial producer and exact regeneration invoke
the same canonical checker, obtaining two independently owned checked ASTs;
this is repeated parsing/checking, not two independently implemented
parsers. There are four repeated source-digest computations in producer,
regeneration, fidelity and structural verification. The source identity
checks remain mandatory; shared digest provenance would require a separate
proof and audit of ownership. The actual numeric decoder checks physical
record validity and reconstructs temporary generic arrays; the independent
regenerator builds a separate generic representation. Streaming comparison
of the actual compact records against a regenerated source sequence may
reduce duplicate retained/transient arrays, but cannot replace independent
operator, source correspondence, diagnostics or cycle checks. The independent
source matcher is relatively inexpensive. Structural verification's state
cloning is a strong candidate for width-adaptive independent verification
state, not a justification to remove the audit. Optimize the cost of
verification, not its responsibilities.

### Profile cross-check

Four independent CPU-only profiles (1.5-second targets) isolate the complete
admission path. Allocation-volume profiles use separate 2-second combined
CPU/memory runs at 4096-byte sample rate. The original combined CPU samples
include memory profiling overhead (stack collection), so use only the
CPU-only profiles to interpret CPU attribution; the combined CPU profiles
are retained for transparency. Values below are cumulative samples and
overlap; not percentages of independently removable work.

| Shape | Combined verifier CPU | canonical CHECK CPU (both calls) | Structural CPU | reflect.DeepEqual CPU |
|---|---:|---:|---:|---:|
| Counter | 67.88% | 45.45% | 27.88% | 15.15% |
| Conditional | 68.02% | 50.58% | 20.35% | 19.19% |
| Nested | 72.96% | 45.91% | 21.38% | 10.06% |
| Wide | 64.78% | 57.23% | 15.09% | 15.72% |

Profiled allocated-byte cumulative share of CHECK: 45.6–59.9%;
combined verifier: 65.7–71.1%; structural verifier: 17.4–27.0%.
Nested structural allocation traffic is evident in verifier state creation
and cloning. Decoder is 4.1–6.0% of allocated-byte profile; optimize the
largest sources first. The timing suggests exact plan comparison itself
is a nontrivial CPU cost. A bounded field-by-field independent comparison
with an exact negative-control matrix may be worth isolating before a
larger streaming design, without changing which values must be verified.
No implementation candidate was created or tested here.

**Disposition:** complete measurement-only investigation. Prioritize
independent proof and verification architecture before changing admission.
Future research may independently qualify width-adaptive structural state,
typed exact comparison and independently checked single-source ownership or
streamed verification. No verification step should be eliminated merely
because its cost is high. Separate authorization/review required.

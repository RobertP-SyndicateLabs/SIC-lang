# CLQ.2b — sustained governed computation

**Bounded experimental research.** Canonical SIC retains semantic authority;
R.3b.1a direct-PC numeric Runic remains the preferred comparison checkpoint.
No production, grammar, main, or backend-dispatch change.

## Scope and independent implementations

Pinned canonical runtime ef70e8da56827e913befd8228362f090f64dc88d, original
Runic R.2b 1a4ed00170bd39e31318bbae315ce1b9cc082498, direct-PC R.3b.1a
3fab5584f4cf554949fe0a6bb6cc66700261d123. CLQ.2a
1235bb39ea0a4064368c6a8fcba83305e3d32147 preserved. PGO off.

Five witness shapes:
- ledger: descending balance-style additions and counter mutation;
- threshold: per-iteration fresh local, nested conditional eligibility and
  signed balance mutation, explicit scope expiration;
- promotion: repeated signed int64 maximum + positive input then subtract
  input, crossing native-width promotion/demotion;
- wide: same transitions at 1,024/1,025 magnitude bits;
- ceiling: complete the counter loop, commit first wide mutation and refuse
  the second (65,536-bit ceiling, no invalid publication).

Each is tested at 0, 1, 10, 100, 512, 1,000, 10,000 iterations.
The full budget is the exact uncancelled termination charge plus one, below
the canonical million-step ceiling. Small cases sweep all resource budgets
and numbered cancellation observations; larger cases sample early, middle,
late and competing resource/cancellation cutoffs. The wide ceiling witness
terminates in the required refusal, not an invented success path. These are
deterministic cancellation injections at numbered observations, not a
qualification of asynchronous cancellation timing or scheduler behavior.

Canonical, original Runic and direct-PC Runic compare full internal
fingerprints, including mutation before/aborted/published traces, structured
causes, source span, logical charges, cancellation observation count, caller
depth restoration and output. For efficient qualification only the trace
accumulator is made linear. Scratch canonical hook observes actual persisted
local x and confirms a completed child iteration's x does not escape into the
parent. Runic clears the actual slot; the external witnesses use fresh
language-local x per body. The comparison checks completed scope-exit
counts and last initialized value; it does not claim physical memory erasure
or a general external lexical verifier. The final actual committed value of
each mutation target is checked by source-span identity, not merely the last
mutation overall. Input values remain immutable.

Independent external algorithms receive only source role offsets, input
shape/size and sweep dimensions; no canonical operation or checkpoint trace
is supplied. Python method-based status returns and directly expressed
Python checkpoints (generated once from explicit witness logic, not the
canonical AST/trace) are evaluated. Direct Python eliminates per-operation
method dispatch and dynamic role string construction. Go uses literal role
identities and bounded native int64 where mathematically proven for these
fixtures (abs balance <50,015,003, counter <=10,000), arbitrary-precision
math/big for promotion/wide/ceiling, and two invocation-local arithmetic
destination buffers to avoid unnecessary result allocations without mutating
the immutable seed or committed previous result before validation and poll.
These are purpose-built implementations of the selected contract, not
general-purpose SIC interpreters.

The complete matched projection includes exact result/refusal category and
cause, exact source start/end offsets, logical steps, numbered polls,
restored call depth, both last committed values, last initializer value, bind
and completed-clear counts. Wide decimal values are SHA-256 recorded to
avoid gigantic duplicate columns. No external source-plan verification is
claimed. No raw-computation or whole-language ranking follows.

## Correctness results

35 size/shape cells; 6,157 unique cutoff cases:
- 2,987 logical-budget refusals;
- 3,055 cancellation refusals;
- 23 exact numerical ceiling refusals;
- 92 successes.

All three SIC paths matched complete internal fingerprints. Independent
Go, Python method and direct Python comparators matched all 6,157 observable
rows; both Python trace-free timing variants also matched the projected
contract without trace-only init/bind/clear counters. Direct-Python negative
controls that deliberately omit the mutation checkpoint or terminating
false guard changed 1,811 and 1,415 outcomes respectively. The independent
closed-form mathematical oracle checked all 35 no-cancellation full-budget
cells, including balances, unchanged promotion/wide seed and ceiling refusal
previous value. These are finite deterministic tests, not a proof of full
semantic equivalence.

Lossless dictionary-coded evidence under results/ preserves all canonical
outcome rows and negative-control differences, exact raw stream hashes,
and source-role maps. Reproduction reconstructs each raw stream; the
dictionary avoids duplicating the same 64-hex-character integer hashes
thousands of times.

## Sustained prepared timing

Trace-free execution only; input construction, source admission, generated
Python compilation and hash/decimal formatting excluded. Inputs are prepared,
then actual return/refusal, cause, offset, exact accounting, numbered polls,
and restored call depth are checked every measured invocation; last committed
private values and scope observations are independently checked over the
complete cutoff suite and one preflight per timing fixture. Instrumentation
counters are removed from both external timing routes, while the actual
local lifetime and mutation policy remain. Go projected timing variant also
matched all 6,157 rows before timing. The direct Python and Go routes are
purpose-built and have no general SIC source-plan preparation.

Linux AMD64 EPYC 9V74, Go 1.26.4, Python 3.12.16, PGO disabled. Two separate
CPU-pinned sessions (0,8) with rotated and reversed order; seven retained
blocks and one warmup per cell/session; 20 ms target per measurement.
Seven lanes: canonical SIC, original Runic, direct-PC Runic, identical-code
PC placebo, Python methods, direct Python, optimized Go. Full cases at 0,
512, and 10,000 for every shape, additional ledger/threshold at 10 and 1,000,
and late and competing cancellation/resource cases at 512. 2,576 raw
observations, 2,254 retained, 322 complete paired blocks. Individual
medians below are latency; reported ratios are paired medians.

| 10,000-iteration workload | PC (ms) | Direct Python (ms) | Optimized Go (ms) | Python/PC speedup | Python/placebo |
|---|---:|---:|---:|---:|---:|
| Ledger | 3.090 | 7.761 | 0.399 | 2.465x | 2.576x |
| Nested threshold/fresh local | 5.588 | 13.726 | 0.741 | 2.475x | 2.606x |
| Int64 promotion/demotion | 6.292 | 10.424 | 0.884 | 1.657x | 1.816x |
| 1,024-bit changing width | 6.787 | 10.875 | 0.978 | 1.628x | 1.632x |
| Late numerical ceiling refusal | 2.061 | 5.506 | 0.264 | 2.780x | 2.844x |

**70/70 paired PC wins at 10,000 iterations across five shapes**, both
sessions favorable in every cell; the identical reference placebo also
supports the larger observed advantages. In the 512-iteration late
cancellation cases Runic was 3.010x (ledger) and 3.210x (threshold) faster
than the direct Python implementation. Competing cutoffs: 3.069x and
2.956x. The direct Python comparator is substantially faster than the
method-based implementation; use direct Python as the stronger comparison.
At zero iterations Python was faster for ordinary ledger, threshold,
promotion and wide cases; near-ceiling zero-iteration refusal was
inconclusive relative to reference noise. Across all 322 pairs, PC won 257
and the identical PC-placebo won 258 vs direct Python.

Go remains substantially faster at sustained sizes (approximately 6.95–7.52x
PC throughput at 10k; exact paired ratios in timing-summary-1.txt and timing-summary-2.txt); it is
directly compiled fixture code with proven small bounds where appropriate.
No suggestion that Runic outperforms Go overall.

| 10k | Logical charges | PC effective M charges/s | PC B/op | PC allocs/op |
|---|---:|---:|---:|---:|
| Ledger | 120,008 | 38.84 | 672 | 8 |
| Nested threshold | 239,812 | 42.92 | 704 | 8 |
| Promotion | 160,008 | 25.43 | 1,440,672 | 70,008 |
| Wide | 160,008 | 23.58 | 4,320,677 | 60,008 |
| Ceiling refusal | 80,014 | 38.83 | 10,296 | 12 |

Charge throughput is workload-average accounting throughput, not hardware
instructions/s. Go/SIC allocation measurements are Go testing.Benchmark
allocation traffic per invocation, not live heap; Python allocation is not
measured and is not inferred. For ordinary bounded arithmetic the Runic
loop still avoids per-iteration allocations; promotion/wide arithmetic has
significant exact-integer allocation costs.

This is stronger, sustained evidence for the stated bounded contract, not
a comparison against all legitimate Python implementations or full
language-wide performance. Specialized native/extensions and other
strategies may be faster. The reference and Python logic each check every
accounting and deterministic cancellation boundary; this experiment does
not compare asynchronously delivered cancellation, full source admission,
permissions/observation governance, external effects, nested WORKs, or
general compiled target fidelity. JavaScript, C and C++ governance
qualification is outstanding. No claim of full semantic or native-device
equivalence.

## Separate complete fresh SIC route

600 raw / 480 retained observations on the same 15 shape/size cells at 0,
512, and 10,000, rotating four lanes: canonical CHECK+execute, direct-PC
CHECK+lower+independent exact regeneration+fidelity/structural verification+
execution, prepared PC and identical fresh PC placebo. No external
handwritten route is labeled equivalent fresh source admission.

At n=0 canonical fresh was 25–45 us versus PC 108–222 us: admission remains
the short-computation bottleneck. At n=512 full fresh Runic won all 40
paired comparisons against canonical, with 1.79–3.22x paired speedups.
At 10k all five cells had favorable paired medians (38/40 wins overall):

| 10k | Canonical fresh (ms) | PC full fresh (ms) | Paired speedup |
|---|---:|---:|---:|
| Ledger | 10.091 | 3.161 | 3.239x |
| Threshold | 34.615 | 6.086 | 5.423x |
| Promotion | 16.831 | 6.230 | 2.854x |
| Wide | 18.025 | 7.153 | 2.538x |
| Ceiling refusal | 6.365 | 2.085 | 3.031x |

Fresh cost includes preparation and all verification. Differences between
separate fresh and prepared medians are not independently isolated
preparation time; some differences are within host variability. See
fresh-summary.txt and raw CSV for all cells and allocation traffic. The
complete CLQ.2b timing inventory contains 3,176 observations including
warmups (2,576 prepared + 600 fresh); 2,734 retained. Adoption and broad
claims remain deferred until independent review, realistic application
workloads and native Fold reproduction. Next staged work can qualify more
languages and live cancellation, rather than force general superiority
from a finite witness contract.

External call-depth projection for Python is zero by construction: these are
single non-nested Python function invocations that return to their caller,
not a simulation of SIC call-depth storage. Go checks its explicit single
invocation counter. The full SIC fingerprints inspect actual restored call
depth. Future nested invocation tests must not treat this trivial external
depth projection as evidence of equivalent call-lifetime machinery.

Clean scratch correctness reproduction: CLQ2B_REPRODUCTION_PASS; all archived raw output hashes and dictionary-coded evidence files matched byte-for-byte. Timings are not intended to be byte-deterministic.

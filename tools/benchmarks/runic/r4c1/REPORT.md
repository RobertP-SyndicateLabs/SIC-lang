# R.4c.1 — Direct independently verified explicit-slot execution
**Disposition: correctness-qualified experimental candidate. Preserve as a
research reference for representation and execution; broad performance
adoption deferred.** No integration, automatic dispatch, candidate
composition, native lowering, public CLI change or main modification.

## Authority and boundary

- Maintained baseline [e8c118f](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/e8c118f2e8ffba2c1f664214bd94b00d08883cb2), tree f78f1296a194f6fb205e61b4d47adcc7d8680825.
- Historical research [a63ac08](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/a63ac087b7b9556c8e3db5eac81ee346abd33765), tree 9c4bd56e5ac8ba5c73a487efa4ab373a033cf565.
- R.4c.0 passed its representation-only gate before this implementation.
  Frozen exact [representation source](slots.go.txt) SHA256
  e8650e654c1912ff2e21607c4d072e26b8eb98f9ff4c6ba4fc8d4d26478f8723
  and [qualification](representation-qualification.go.txt) SHA256
  791cfd560fcca93b2bed01320a79d46c7779708d18cf8feae7770fabb1997cc4
  are copied unchanged; the reproduction independently checks both digests.

The [research constructor](prepare.go.txt) calls the exact frozen
representation admission. This in turn first fully independently verifies
the ordinary private generic Runic numeric stream against its source
(CHECK, lowering, exact regeneration, fidelity, structural/cycle
verification and private ownership), then builds the explicit-slot
claim, snapshots its records, checks every actual record and
independently checks exact reachable flow. Only after success is an
executable private plan made. The private source plan is shallow-copied;
the copy drops the generic Code array and retains the verified 8-byte
record array, with no redundant generic execution stream. Owned source
metadata (including exact direct-PC spans/constants, bindings, checked
tree and source identity) is preserved. The caller cannot supply a
projection or route flag via the public API. No post-effect fallback.

[Adapter diff](adapter.diff) changes only the research overlay's private
fields and invocation selection. The baseline generic evaluator is
unchanged in the trace-free binary. The direct [explicit evaluator](evaluate.go.txt)
uses one record per original PC, exact fixed scratch indexes, ordinary
lexical slots and a distinct BOOL. It replaces push/pop/append with
direct indexed reads/writes, while retaining the same generic exact
INTEGER helpers, resource charges, diagnostic spans, cancellation polls,
publication and mutation commitment boundaries. No arithmetic specialization,
block fusion or register-to-machine-code lowering. See [mechanical review](REVIEW.md)
for every kind and its helper correspondence. Dead scratch slots are
logically inaccessible until reinitialized; physical references can
remain until overwritten/invocation exit, just as generic stack backing
can. No dead-value reclamation or peak-memory claim.

The 8-byte record halves the original 16-byte record payload but not
the total admission heap. An exact-length scratch view shares
a local 16-element backing (as the shallow generic stack does);
deeper expressions allocate exact-sized scratch once. The 32-temp
case exercises this path. The candidate retains no original Code
array, no per-PC map, and no proof of arithmetic width.

## Correctness qualification

| Gate | Observed result |
|---|---:|
| Historical canonical / ordinary Runic / candidate fingerprint and both real API lanes | 23,226 |
| Wide signed, promotion/demotion, numerical ceiling, API comparisons | 283 |
| 32-temp right-nested exact expression prefix cases | 418 |
| Total trace-free differential prefix/API cases | **23,927** |
| Concurrent invocations (including 32 independently prepared) | 128 |
| Live asynchronous cancellation: sourced refusal, no result | 12/12 each generic and candidate |
| Frozen R4c0 representation replay | 6,044 PCs; 6,062 flow edges; 23/23 kinds |
| Frozen altered-record/header rejects | 102,212 / 420 |
| Frozen flow-only negative controls | 6 |
| Frozen concurrent representation admissions | 256 |
| Actual ordered PC visits, bind, mutation-begin/commit, clear and final slot-state comparisons | 23,226 |
| Archived independent CLQ2b witness rows, including last committed state, exact span and refusal | 6,157 per lane |
| Real dynamic PC count/charge/poll observations | 18 workloads; exact agreement |
| Deliberate evaluator defects | 3 detected by archived oracle |

Trace-free full scratch regression, vet and focused Linux race passed
(including frozen representation replay). The qualification compares
canonical reference and actual generic/candidate executor fingerprints,
full API value/error, cancellation count, exact charges, call restoration
and output. Historical prefixes include every budget cutoff and every
numbered cancellation cutoff, plus a separate budget=1/cancellation
collision. Independent source-admission and malformed-record tests remain
unchanged. No candidate source diagnostics are silently modified:
scratch registry reconciliation retains the original 53 identities,
families, meanings and recovery semantics; only the additional copied
C1-R018 source reference is registered, with bridge offsets reconciled.

A separate [trace instrumenter](trace.py) builds a separate correctness
checkout (never timed). Real ordered PC events and slot operations
match for 23,226 historical cases and all 23 operation kinds are
actually visited (mask fffffe). The immutable CLQ2b archive at
693979888207af54635741f94a1405ca23384c01 provides 6,157 independently
archived observations; both lanes match its exact values, source spans,
last committed argument hashes, binding/expiry, steps, polls and calls.
Omitting the mutation checkpoint produces an observed mismatch at
CLQ row 480 (14 vs 15 polls); omitting a charge at row 15 removes an
expected refusal; inverting the branch at row 90 changes the refusal's
source span. These are actual deliberate wrong executions, not merely
compile failures. Restored source; no failure in the qualified candidate.
The logs are preserved in [results](results).

The dynamic traces establish no dispatch reduction. For example,
nested10k has exactly 2,000,027 original and candidate PC visits,
750,012 logical charges and 1,120,021 polls. Counter10k has 220,022
visits, 80,010 charges, 120,018 polls in both lanes. These are
intentional: the causal experimental change is operand movement and
record layout, not removing operations.

## Measurement design

Same host AMD EPYC 9V74 Linux AMD64, Go 1.26.4, PGO off. Sequential
exclusive timing (other research campaigns idle), session 1 CPU0,
session 2 CPU1, GOMAXPROCS=1. Trace-free same compiled binary. The four
lanes are ordinary generic, explicit-slot, identical generic noise,
and canonical. Prepared calls use existing prepared private objects,
fresh calls include full appropriate preparation (canonical CHECK,
Runic full original source admission, plus explicit-slot build/copy/
verify for candidate). Preparation-only separately measured with no
invocation. Canonical does not perform independent Runic source
admission; it is an external-to-Runic execution reference, not an
equal admission implementation. All timing results use exact oracle
values/refusals checked outside and during measurement; no diagnostic
trace construction. Rotate balanced four-lane order, reverse the second
session, discard first block. Primary target 15 ms, four retained paired
blocks per session. Focus target 60 ms, eight retained paired blocks
per session. Two primary sessions (1,960 observations / 1,568 retained,
49 phase/shape/size cells) and two longer focus sessions (1,440 /
1,280 retained, 20 cells): **3,400 observations, 2,848 retained**.
42 forced-GC batches (128 independently retained plans each) measured
sequentially afterward. All raw timings, iterations, ns/op, B/op,
allocations, lane position, session, and memory observations retained.
Paired ratio = generic time / explicit time; >1 favors explicit.
Session-stratified bootstrap interval included for each cell, not
a general confidence guarantee against unobserved hardware or workloads.
Aggregate medians below are medians *of cell paired medians*, not pooled
invocations or averages of raw samples.

## Performance findings

| Campaign | Phase | Median generic/explicit | Paired wins | Median identical-noise/explicit | Noise wins |
|---|---|---:|---:|---:|---:|
| Primary | prepared | 0.998x | 92/168 | 1.015x | 97/168 |
| Primary | fresh | 0.980x | 80/168 | 0.978x | 80/168 |
| Primary | prepare only | 0.966x | 19/56 | 0.996x | 24/56 |
| Longer focus | prepared | 1.030x | 90/144 | 1.024x | 83/144 |
| Longer focus | fresh | 1.015x | 82/144 | 1.021x | 77/144 |
| Longer focus | prepare only | 0.968x | 11/32 | 0.936x | 12/32 |

The focus generic/identical-noise medians are 0.981x prepared, 0.989x
fresh; primary 0.982x and 0.995x. Variability is material. Prepared
focus cell medians favor candidate in both sessions for 6/9 cells,
fresh 5/9. These results are much less adverse than the earlier
block experiment, but separate campaigns must not be treated as
independent speedup multipliers or proof of a causal head-to-head win.

Selected sustained focus results (paired ratios):

| Workload | Prepared | Fresh | Prepared noise/slot | Fresh noise/slot |
|---|---:|---:|---:|---:|
| Counter512 | 1.118x | 1.007x | 1.024x | 0.948x |
| Counter10k | 1.028x | 1.043x | 1.064x | 1.032x |
| Fresh local512 | 1.059x | 1.078x | 0.987x | 1.066x |
| Fresh local10k | 1.069x | 1.066x | 1.063x | 1.109x |
| Nested512 | 1.033x | 1.015x | 1.020x | 1.021x |
| Nested10k | 0.990x | 1.067x | 1.000x | 1.044x |
| Wide512 | 1.030x | 0.981x | 1.065x | 0.949x |

Fresh-local512 fresh focus favors explicit in 12/16 generic, 11/16
noise pairs, but primary fresh512 was 0.948x. Nested10k fresh focus
1.067x (13/16 vs generic, 10/16 vs noise) with both sessions favorable
1.081/1.062x and stratified bootstrap interval [1.012,1.150]; primary
fresh candidate was 0.963x (2/8 wins). Nested10k prepared focus remains
0.990x. Counter512 prepared focus 1.118x versus generic, only 1.024x
versus identical noise. Neither broad improvement nor a new dependable
crossover versus already optimized generic Runic is established.
At n=0, canonical wins the complete fresh route (all seven shapes
primary); at 512 all six terminating workloads favor the candidate
against canonical (primary 1.70–4.85x); empty refusal is slower at
512 (0.747x). At 10k all seven favor candidate (2.395–6.598x);
focus nested10k fresh is 6.429x against canonical; these are
preserved existing-family advantages, not new broad superiority claims.

### Admission, allocation and retained storage
Primary preparation-only candidate adds 8 allocations per operation
except empty refusal (+7). For counter, generic 85.41 µs vs explicit
91.93 µs, bytes 85,420 -> 89,284, 288 -> 296 allocations. Nested
243.70 -> 280.13 µs, 241,300 -> 254,237.5 B, 763 -> 771 allocations.
Focus counter 103.89 -> 100.95 µs (paired ratio 0.981x), nested
205.96 -> 213.39 µs (0.954x). Absolute lane medians and paired
ratio are not identical estimators. Extra projection creation, snapshot,
record and reachable-flow checking are honestly charged; verified
generic Code is retained only transiently during preparation. No
separate peak preparation-memory measurement. Sustained prepared
ordinary integer shapes retain 9 allocations per call, wide512
3,093 in focus; generic and candidate essentially equal cumulative
allocation traffic (tiny allocator rounding differences).
Elapsed-time changes are not caused by a general allocation reduction.

Forced-GC median bytes per admitted held plan (3 independent 128-plan
batches per lane; includes full owned metadata, not execution arena,
peak admission memory, total allocated bytes or whole process memory):

| Shape | Generic | Explicit | Reduction |
|---|---:|---:|---:|
| Accumulation | 8,726 | 8,246 | 5.50% |
| Conditional | 11,638 | 11,062 | 4.95% |
| Counter | 6,390 | 6,102 | 4.51% |
| Empty refusal | 3,733 | 3,573 | 4.29% |
| Fresh local | 11,350 | 10,774 | 5.07% |
| Nested | 19,382 | 18,358 | 5.28% |
| Wide | 8,982 | 8,534 | 4.99% |

Both lanes are in one overlay binary with same expanded private
struct header; baseline values need not equal earlier campaigns.
Measured candidate retained record capacities (e.g. nested 1,024 B,
counter288 B) reflect allocator capacity, not necessarily 8*len.
All seven shapes show consistent lower estimated retained heap.
The 8-byte record is an exact 50% payload reduction; other source
metadata is untouched. `go tool nm -size` shows compiled explicit
evaluator body 4,453 bytes vs generic 5,061 (12.0% smaller).
This is static function symbol size, not entire program or executed
instruction count; no causal cache/perf counters in this experiment.
No additional compiled machine code emitted per manuscript.

## Limits and next directions

Preserve R.4c.1 as the direct explicit-slot research baseline:
correctness/ownership and lower retained representation footprint
are established in the admitted subset. Mixed prepared/fresh
performance, preparation overhead and noise prevent general adoption.
Further experiments could isolate cheaper direct representation
production and register allocation/use, with independent exact
checking and measured actual machine-code/dispatch costs. Do not
combine with R.3c conditional specialization, R.4b block fusion,
adaptive verification or native lowering without separate review.

This is a generic Go interpreter over verified virtual slots, not
physical machine registers, a new grammar, public RuneCode ABI or
native backend. Only the previously admitted 23-operation INTEGER
subset is exercised. Physical Fold/ARM64, broader language coverage,
whole-program effects, external-language comparison, peak memory
and broad production performance not qualified. No public route
exposes candidate. Reproduce via [reproduce.sh](reproduce.sh)
on a clean clone, pinned Go, isolated disposable output.
Set SIC_R4C1_MEASURE=1 to run the complete measured campaign
only in a quiescent host. Main and all previous references preserved.

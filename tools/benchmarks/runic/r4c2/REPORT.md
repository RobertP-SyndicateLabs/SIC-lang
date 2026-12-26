# R.4c.2 — Direct production of explicit-slot Runic operations

## Scope

The maintained baseline is Integration I e8c118f2e8ffba2c1f664214bd94b00d08883cb2,
tree f78f1296a194f6fb205e61b4d47adcc7d8680825. Research reference is
e1a55ea3971de21eb96cf18fd06c97f2967ee2d3 (R.4c.1), tree
7a1cc45d6743e63c6f64f0a6e2d0d85ca62e1404. No grammar changes, arithmetic
specialization, grouping, native lowering, candidate combination, production
dispatch, maintained source changes or ref changes. This is a Linux AMD64
scratch overlay, not physical ARM64 qualification.

## Design

The frozen R.4c.1 route calls CHECK, produces generic string operations,
encodes numeric operations, snapshots, decodes and verifies against a second
fresh CHECK/regeneration, then builds and independently verifies an explicit
8-byte slot stream and discards retained generic operations. The direct
candidate first calls CHECK, counts exact PC and declaration storage sizes
on the checked tree, then fills the actual explicit slot records, provenance
and exact immutable constants directly. It uses the qualified prior
count/fill traversal design, modified to assign scratch locations and patch
explicit branch/range destinations. It does not materialize a generic
producer stream for a successful direct admission.

The independent admission boundary takes a submission whose generic Code must
be nil. Bounds, version, length and temporary capacity are checked before
copying. The actual submitted records and spans are copied, wide constant
payload ownership is validated and copied. A separate semantic reconstruction
switch creates transient generic numeric records from the *actual snapshot*
solely for verification. The original r3bDecode, r1VerifyOwned (fresh CHECK
and full exact regeneration/deep comparison), r1Fidelity and r1Structural
check this reconstruction; the frozen R4c0 r4cVerifyRecords and r4cVerifyFlow
then independently validate every actual explicit-slot field and reachable
path state against it. Unused fields, span position, exact normalized INTEGER
constants, source digest, WORK identity, live bindings, temporary identity,
operand order, destination alias, transfer targets, mutation and historical
publication all remain checked. The new route preserves exact source
diagnostics: if direct producer rejects, consult the original complete route
for refusal classification only, never use its admitted output. Nothing can
execute before all admission checks succeed.

The candidate retains only privately admitted checked metadata and actual
8-byte slot records. Transient verifier storage (numeric reconstruction,
decoded semantic plan, independently regenerated plan) deliberately remains.
The actual R.4c.1 evaluator, governance helpers, original generic arithmetic
and invocation interface are unchanged. A consumed temporary becoming
logically dead does not necessarily immediately clear its backing reference,
as in R.4c.1. No claim of storage reclamation or arbitrary input safety beyond
the existing admitted language subset.

## Correctness evidence

- 60 historical fixtures replayed: 23,226 full canonical/generic/candidate
  fingerprint and corresponding API prefix cases.
- 283 wide arithmetic/API and 418 deep right-nested expression prefix cases;
  total 23,927, not disjoint from the historical reference campaign. Explicit
  slot records, exact metadata and scratch capacities compared to separately
  admitted frozen R.4c.1 plans.
- 36,984 actual submitted record, span, constant, source, WORK, capacity,
  version, slot, parameter and length corruptions rejected before effects.
- All 23 kinds exercised. 23,226 ordered actual PC/binding/read-before/commit/
  clear/exit trace comparisons; all 6,157 pinned archived CLQ witness rows
  matched each generic and direct candidate lane (last committed state
  included). Nested 10k: 2,000,027 PC visits, 750,012 charges and 1,120,021
  polls in both lanes. The trace checkout is never timed.
- 128 concurrent calls and 32 independent admissions; direct submitted
  records, metadata and wide-literal payload ownership controls.
- Boundaries: 10 binding limits (including 512/513), 3 exact PC limits
  (4095/4096/4097), 32 scratch depth, 5 exact literal shapes (including maximum
  65,536-bit magnitude), 4 pre-admission diagnostic parity cases, one
  cross-source stale control. Unsupported source and invalid arguments
  retain original classifications.
- Asynchronous context cancellation: 12/12 sourced refusals in each lane,
  no result publication. Full Go regression, diagnostic registry
  reconciliation in scratch only, vet, focused race qualification include
  previous frozen explicit-slot representation tests.
- Existing R.4c.1 evaluator and its historical runtime negative controls are
  unchanged; this research adds admission-specific corruptions, not another
  implementation of the evaluator.

## Measurement method

Identical trace-free evaluator in both compared routes. Reference = frozen
R.4c.1 full preparation; direct = R.4c.2; noise = identical R.4c.1 code;
canonical = maintained canonical execution/check control. Isolated producer
benchmark from already CHECKed AST separately compares reference string
lowering + numeric encoding + slot projection construction against exact
direct count/fill; it does not conflate this with complete admission.
Complete fresh includes two fresh CHECKs and all independent verification.
Prepared includes actual invoke only. Two CPU-pinned sequential sessions,
balanced/reversed lane ordering, warmup block zero excluded, separate longer
focus. Exact mathematical result/refusal checks accompany measurement. PGO
off. Allocation counts and cumulative allocation bytes are not peak memory.
Forced-GC retained heap compares 128 independently prepared plans (three
trials per lane/shape); reliable per-admission peak live heap not available.


## Results

3,694 raw timing observations, 3,100 retained (producer 294/252, primary
1,960/1,568 and focus 1,440/1,280); 42 forced-GC observations. Ratios >1
favor direct. Median of paired ratios per shape and median of those
ratios across cells, not a ratio of aggregate medians.

### Isolated producer (already checked source)

| Shape | Reference ns | Direct ns | Paired speedup | Ref→direct bytes | Ref→direct allocations |
|---|---:|---:|---:|---:|---:|
| counter | 5,190 | 1,972 | 2.540× | 13,280→3,200 | 20→6 |
| accumulation | 7,393 | 2,786 | 2.720× | 19,104→4,608 | 21→6 |
| conditional | 9,678 | 3,827 | 2.394× | 27,392→6,496 | 26→10 |
| fresh-local | 8,530 | 3,315 | 2.725× | 26,752→5,856 | 22→6 |
| nested | 13,687 | 6,318 | 2.221× | 40,800→10,816 | 29→12 |
| wide | 6,836 | 2,988 | 2.369× | 19,136→4,640 | 21→6 |
| empty | 3,427 | 1,340 | 2.642× | 8,768→2,016 | 19→6 |

2.540× median across seven shapes, 83/84 paired victories. Every shape
favored direct in both sessions and against identical-code noise. Allocation
bytes reduced 73.5–78.1%; allocation counts reduced 58.6–72.7%. The measured
producer difference includes count/fill exact sizing and direct representation,
so it does not independently isolate count/fill from avoided conversion.

### Complete routes

| Campaign | Phase | Median reference/direct | Median noise/direct | Wins reference | Wins noise |
|---|---|---:|---:|---:|---:|
| Primary | producer excluded; full prepare | 1.046× | 1.058× | 37/56 | 40/56 |
| Primary | prepared | 1.017× | 1.003× | 90/168 | 85/168 |
| Primary | fresh | 1.030× | 1.025× | 106/168 | 103/168 |
| Focus | full prepare | 1.059× | 1.059× | 19/32 | 22/32 |
| Focus | prepared | 0.996× | 1.010× | 78/144 | 77/144 |
| Focus | fresh | 1.045× | 1.013× | 97/144 | 81/144 |

Full admission allocation traffic (including CHECK, regeneration,
verification and snapshots) reduced on all seven shapes: 9.6–11.95% fewer
bytes and 2.6–7.7% fewer allocation events in primary. Counter
89,285→78,940 B, 296→279 allocs; nested 254,237→223,988 B, 771→751 allocs.
The longer nested preparation paired speedup was 1.114×, with 1.047×
relative to identical-code noise; both session medians favored candidate
but bootstrap interval [0.986,1.151] spans unity. Longer counter full
preparation was ~1.005× despite lower allocations. The reference and
candidate invoke the same evaluator, with exactly equivalent plan contents,
so prepared execution differences are not attributed to new execution code.

Primary nested fresh 10k observed 6.828× vs optimized canonical,
1.013× vs reference R.4c.1, 0.983× vs noise; focus 6.986× canonical,
1.016× reference, 1.013× noise. The older canonical comparisons are
not additive improvements; this is a same-campaign comparison. Both
fresh and prepared sustained results are reported, not a general
whole-language performance claim. Longer fresh aggregate improves
against reference but not decisively beyond the identical-code lane.

Forced-GC retained heap essentially unchanged against R.4c.1, e.g.
counter 6,102.19→6,102.31 B, nested 18,358.06→18,357.94 B. All seven
shape medians differ by at most 0.125 B per plan (GC/accounting
granularity). Both retain the same eight-byte records and no generic
stream. The saved allocations are transient admission traffic; they
are not evidence of an equivalent reduction in peak process RAM.

## Disposition

Correctness qualified. Preserve the direct producer as preferred
R.4c-specific research candidate for isolated production and reduced
admission allocation. Complete preparation improvements are modest,
not consistently significant under noise, and recurring execution is
unchanged. No broad performance adoption, automatic dispatch, main
merge or claim of physical ARM64 speed/qualification. A later
independently authorized native-device replay can use the same pinned
overlay and Go 1.26.4 scripts (subject to platform support for race,
taskset and host tooling). No device measurements in this campaign.

All raw rows, logs and deterministic summary parsers are preserved.

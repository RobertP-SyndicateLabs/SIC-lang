# R.4c.0 — Independently verified explicit-slot representation

**Disposition: representation-only experimental qualification. No execution,
performance adoption or production integration is authorized by this
checkpoint.** The subsequent R.4c.1 executor must separately qualify actual
observable behavior, not infer it from record correctness.

## Scope and authority

- Maintained baseline Integration I: [e8c118f](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/e8c118f2e8ffba2c1f664214bd94b00d08883cb2), tree `f78f1296a194f6fb205e61b4d47adcc7d8680825`.
- Historical research checkpoint [a63ac08](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/a63ac087b7b9556c8e3db5eac81ee346abd33765), tree `9c4bd56e5ac8ba5c73a487efa4ab373a033cf565` (R.4a design and R.4b history retained).
- The experiment applies solely to the existing 23-operation ordinary named
  INTEGER WORK subset. No language-domain expansion, proof specialization,
  new operation, block fusion, dispatch alteration, constant or span pooling,
  native code or permanent RuneCode encoding.

Each scratch candidate first calls the unchanged full
`PrepareRunicPreview(source, file, work)`. That authoritative source
admission includes CHECK, lowering, independently owned exact regeneration,
source fidelity and structural/cycle verification, canonical literal and
source-span validation, and immutable private copy of the actual original
stream. Nothing submitted through the new private projection may replace
those preconditions. The normal source error or unsupported diagnostic is
returned unchanged. The private source admission is not an artifact supplied
by an external caller. The checker relies on that explicit trust boundary,
not on a purported arbitrary `r3bPrivate` made by internal code.

## Record layout and operand contract

Actual tested Go layout: 8 bytes, alignment 2. Four uint16 fields:
`Kind, X, Y, Z`. Original PC order is retained exactly, including all
unreachable lexical records after early returns. The source's exact spans and
constants are still indexed by the original PC, with no new copies and no
dynamic source lookup through a second PC. Original admitted maximal limits
are 4096 PCs and 512 bindings; narrowing happens only after original-width
bounds are checked; maximum scratch is bounded by number of PCs. Record
kind must equal original kind. Header identifies exact source digest and
WORK, exact number of records and peak scratch count.

| Kind(s) | Original operation | X | Y | Z |
|---|---|---|---|---|
| 1,2,3 | charge, poll, publication history | 0 | 0 | 0 |
| 4 | literal | 0 | 0 | scratch destination |
| 5 | load | original binding | 0 | scratch destination |
| 6 | establish | original binding | consumed scratch | 0 |
| 7 | mutation begin | original binding | 0 | 0 |
| 8 | mutation commit | original binding | consumed scratch | 0 |
| 9,12 | back, jump | original target PC | 0 | 0 |
| 10 | scope exit | original binding first | original exclusive end | 0 |
| 11 | jump false | original target PC | 1 (BOOL) | 0 |
| 13 | return | consumed scratch | 0 | 0 |
| 14 | negate | input scratch | 0 | same consumed input |
| 15,16,17 | add/sub/mul | left scratch | right scratch | consumed left |
| 18–23 | compare | left scratch | right scratch | 1 (BOOL) |

Binding indices remain separate 0-based lexical declaration identities.
Scratch is 1-based, dense fixed physical locations associated with evaluation
order. Boolean register 1 is a *different domain*, not an alias of integer
scratch 1. Scratch storage can eventually be sized exactly to the maximum
proven simultaneous live set, with no runtime push/pop. Binding, condition and
scratch namespaces cannot be interchanged by a valid record. A future
executor must read both operands before overwriting the consumed left input;
the deliberately permitted destination alias is a logical slot reuse, never
a license to modify shared arbitrary-precision backing integers. Dead scratch
positions cannot authorize further reads until reinitialized. Mutation
commit remains a distinct operation after evaluation and the existing
uncharged lifetime checkpoint; no temporary may masquerade as an established
or previously published binding.

## Independent checking

[Producer and checker](slots.go.txt). The producer exploits lexical
expression shape: it tracks evaluation depth and emits a deterministic
scratch index for every original PC. It does not decide authority, optimize
arithmetic width, fold operations, prune unreachable operations, or choose
an alternative control transfer.

Two independent candidate checks do not call the producer.

1. **Exact records across the complete stream**, including those proved
   unreachable by control flow. It checks all original fields against the
   representation: original kind, reserved zero, direct span-PC
   correspondence, original slot/target operands, unused fields and exact
   ordered live temporary list. Each actual record must indicate the correct
   ordered inputs, exact new result location or only allowed consumed-input
   alias. Comparisons consume two INTEGERs and specify the distinct BOOL.
   Every ignored field must be zero. Exact scratch capacity equals the most
   live lexical temporaries. Source spans, constants and other source
   metadata are not projection fields; they are the same original
   privately-owned, independently verified source admission. This precludes
   replacing them in the proposed projection.
2. **Reachable flow proof**: a separate worklist traverses actual explicit
   record successors, not producer state or lexical reachability. An exact
   512-bit initialized-binding inventory, live scratch prefix depth,
   pending mutation identity, historical publication bit and condition bit
   are checked at each reachable entry. Both conditional successors propagate
   the consumed condition state. Every existing predecessor state (including
   back edges) must match all fields exactly; no join intersection or
   widening may hide a stale binding or stack operand. Loads, establishment,
   mutation begin/commit, local invalidation, transfers and return require
   the applicable initializedness/lifetime and publication state. Reachable
   fallthrough is rejected and some reachable return is required.

The flow helper assumes the exact record/bounds pass has already succeeded;
neither it alone nor the producer alone constitutes an admission API. The
actual installation route snapshots the submitted array, validates the
snapshot with both passes, and only then returns a private read-only
representation. Adversarial tests deliberately call the flow helper on
selected in-range records to demonstrate that the semantic state checks
independently catch errors, but do not install those records. Caller
concurrent mutation during Go slice copying remains a data race and is not
an authorized use.

The ordered relationship is one record for *every* original PC; no
omission, fusion, target redirection, skipped logical charge, poll,
publication event, mutation boundary, return or source span. Exact operation
identity means the existing generic INTEGER arithmetic remains the intended
semantics. Representation fidelity sets up but does not prove correctness of
a future executor's actual timing, arithmetic, exceptions or cancellation.

## Qualification

Actual scratch admission entry: `r4cPrepare` (no Invoke method).
The only scratch source additions are two test files, byte-identical to
[representation](slots.go.txt) and [qualification](qualification.go.txt).
No canonical runtime, diagnostic registry or evaluator source changes.
No candidate execution or timing performed.

| Evidence | Result |
|---|---:|
| Historical manuscript shapes independently prepared | 60 |
| Original/projected records verified | 6,044 |
| Reachable records | 6,019 |
| Unreachable records verified | 25 |
| Reachable directed graph edges (excluding synthetic entry) | 6,062 |
| All operation kinds | 23/23 |
| Malformed header, identity and capacity controls | 420 |
| Altered opcode/operand/alias/order/record controls rejected at actual install | 102,212 |
| Those record controls targeting unreachable PCs | 468 |
| Direct flow-only negative controls | 6 |
| Concurrent snapshot installations from immutable private source | 128 |
| Concurrent independently source-admitted representations | 128 |
| Binding-boundary cases (0 to 513) | 10 |
| Original PC boundaries 4095/4096/4097 | 3 |
| Deep expression scratch peak | 32 |
| Exact literal edge shapes including +/- 65536-bit maxima | 5 |
| Source admission diagnostics unchanged | 4 |
| Separately admitted same-shape stale-source attack | 1 |

Record mutation counts are test instances, not necessarily distinct malformed
representations: adjacent and fixed-value mutations can coincide.
Every candidate record is attacked by unknown/changed/omitted kind, alternate
operand values including max uint16, adjacent field changes, input reversal,
wrong output alias and neighboring record substitutions; no-op mutations are
excluded. Six direct flow controls independently reject uninitialized load,
escaped local/back-edge contradiction, branch/back-edge into expression
interior, wrong mutation publication and missing history. Actual source
admission owns canonical normalized wide INTEGER payloads; tests mutate every
original submitted numeric record/span and wide payload, plus every submitted
projected record and header after admission, then verify the private snapshots
are unchanged. Independent admissions do not share mutable wide integer or
array backing. The full maintained regression includes original exact source
and numeric integrity qualification.

## Representation and execution handoff

All 60 historical shapes require only 1–2 simultaneously live scratch
INTEGER values; a right-nested expression additionally demonstrates 32.
This is a bounded corpus, not a universal bound of two. The record payload is
exactly half the original record's 16 bytes. This representation-only gate
retains the already-admitted original stream as source authority plus an
8-byte explicit record per PC; their combined record payload is 24 bytes per
PC (50% more than original alone), *excluding* spans, constants, Go headers,
AST, scratch, and other metadata. This is a layout comparison, not measured
retained heap or total allocation traffic. For the 6,044 historical records
in aggregate, original record payload 96,704 B and explicit payload 48,352 B,
combined 145,056 B. No performance claim.

A subsequent execution-only witness may keep only projected records in a
private executor-owned plan after checking exact source correspondence,
provided it retains the exact owned spans/constants/binding metadata and
never mutates a shared source plan. This removes the redundant source record
payload; qualification must establish no unverified construction route.
Use exactly sized per-invocation INTEGER scratch at index register-1, with
a separate condition register and original lexical bindings, and preserve
all generic exact arithmetic/result checks and governance helpers. No extra
dispatch grouping or arithmetic specialization. Execution must be qualified
against canonical and original Runic including actual ordered charge/poll
prefixes, budget exhaustion, numerical ceiling refusal, last committed
mutation state, live cancellation, ownership/race and diagnostic spans. Also
measure full fresh preparation and invocation, allocation traffic,
retained heap, actual evaluator code size, paired identical-code control and
replication. No broad speedup or language superiority is implied by this
representation result.

## Reproduction and limits

Linux AMD64, Go 1.26.4, PGO off. See complete logs in [results](results)
and [reproduce.sh](reproduce.sh), which constructs a clean disposable overlay
at the pinned maintained baseline, verifies byte-identical copy of both
research sources, runs focused qualification, full maintained suite, vet,
and focused race. No CLI, native target, Fold timing or execution test for
this representation. No independent external reviewer has rerun this
specific suite at publication. A representation gate proves the finite
checked correspondence under its admitted subset and assumptions; it does
not establish general correctness for unsupported operations or arbitrary
external artifacts, nor validate a future compiler backend.

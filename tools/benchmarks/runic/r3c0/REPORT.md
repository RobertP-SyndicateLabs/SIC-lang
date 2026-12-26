# R.3c.0 qualification and result

**Retain research only.** The independently checked inductive facts
establish a narrow proof mechanism, not a specialization or broad runtime
improvement. The current per-PC representation and supplier are expensive,
and unguarded arithmetic coverage is small.

## Coverage

Seven existing workload shapes, each unknown parameter domain and
separately hypothetical bounded domain. All 415 actual PCs per domain
have checked facts (some overapproximated reachable states); 418 possible
successor obligations per domain, including all retained back edges.
Counts are static PC/slot observations, not dynamic execution frequencies.

| Workload | PCs | Unknown domain int64 arithmetic PCs proved/total | Hypothetical bounded domain proved/total |
|---|---:|---:|---:|
| Counter | 34 | 0/1 | 1/1 |
| Accumulation | 49 | 0/2 | 1/2 |
| Conditional accumulation | 72 | 0/3 | 1/3 |
| Fresh local | 68 | 0/4 | 3/4 |
| Nested loops | 120 | 1/6 | 4/6 |
| Wide-shaped | 53 | 0/3 | 1/3 |
| Empty refusal | 19 | 0/0 | 0/0 |
| Total | 415 | 1/19 | 11/19 |

A proof requires BOTH operands (one for negation) and exact abstract result
fit int64 at that PC. Unknown is not an arithmetic refusal; ordinary exact
SIC still handles promotion and demotion. Unknown-domain 31/153 finite
stack facts, 119/1648 finite definitely-live slot facts; bounded-domain
117/153 and 1341/1648 respectively. The unproved arithmetic cases remain
unresolved, not assumed small. The first supplier dropped comparison facts
on differing interval joins: it passed independent checking but established
0/19 arithmetic proofs in both domains. The refined join keeps a conservative
hull for the same comparison opcode and compatible origins; checker unchanged.
Accumulator recurrences and relationships between iteration and accumulated
values remain largely unknown.

## Correctness and adversarial evidence

- Preferred R.3b.1a historical trace: 33,197 numeric/PC comparisons, all
  23 kinds; these qualify the unchanged base, not new proof execution.
- All fourteen supplied invariant certificates verified independently against
  the actual admitted compact stream. Explicit sample PC facts for
  unknown/conditional counter and conditional nested are retained.
- 491 separate mathematical oracle executions checked 115,377 concrete
  PC visits (slot existence/value, stack range and live origin) against
  their certificates; return values match the real checked Runic adapter.
  The concrete oracle does not implement governance/cancellation and is
  not a replacement for the historical execution qualification.
- 48 rejection controls: narrower/invented ranges, omitted reachable
  predecessor targets, forged direct-load origins, invalid back-edge
  invariant, unguarded use of a conditional domain, altered private stream
  provenance and stale source. Three extra adversarial tests reject
  false finite transition claims and a forged loop predicate.
- Unconditional constant MaxInt64 + 1 then - 1 executes and returns
  9223372036854775807. Both arithmetic PCs unresolved (0/2), never
  falsely labeled int64-only. Under the explicit point-domain MinInt64
  assumption, negation returns 9223372036854775808 (0/1 proof).
  Both boundary values match the mathematical oracle and actual Runic.
- Trace qualification, focused race (including additional transition
  controls), clean maintained full suite/vet and timing-binary smoke
  passed. No evaluator changes or fact-consuming execution.

## Cost

Two sequential pinned CPU sessions, Go 1.26.4 Linux AMD64, 15 ms test
intervals, 8 position-balanced blocks/session after warmup. 1,296 timing
observations and 28 metadata rows. Ratios are measured complete
admission+proof+check divided by preferred admission. Timing does NOT
include invoking the WORK or OS process creation. Nominal noise: one
adverse interval among 12 identical-code comparisons, no favorable one.

| Workload, domain | Baseline us | Supply us | Check us | Combined us | Combined / baseline |
|---|---:|---:|---:|---:|---:|
| Counter, unknown | 96.0 | 109.8 | 7.1 | 243.5 | 2.48x |
| Counter, bounded | 85.5 | 106.6 | 7.6 | 228.3 | 2.54x |
| Accumulation, bounded | 120.4 | 158.0 | 11.3 | 305.6 | 2.52x |
| Conditional, bounded | 166.5 | 307.5 | 17.0 | 467.4 | 2.93x |
| Fresh local, bounded | 167.0 | 255.1 | 19.6 | 517.6 | 3.08x |
| Nested, unknown | 235.4 | 879.4 | 29.8 | 1168.5 | 4.87x |
| Nested, bounded | 259.5 | 855.7 | 36.8 | 1384.3 | 5.11x |
| Wide-shaped, bounded | 123.5 | 158.5 | 12.3 | 303.4 | 2.56x |
| Empty refusal, bounded | 56.9 | 7.9 | 3.7 | 76.7 | 1.30x |

Supplier dominates. Bounded counter supply 75,168 B/op and 982
allocs; check 9,360 B/134; full 169,897 B/1403 compared admission
85,364 B/287. Bounded nested supply 759,488 B/6290; check
48,992 B/480; full 1,049,768 B/7532 compared admission
241,245 B/762. Times of separate medians need not add to fresh.
All fourteen exact costs/intervals in cost-summary.csv.

Certificate capacity estimates (bytes): counter 8,008; accumulation
13,128; conditional 19,304; fresh local 20,488; nested 43,752;
wide-shaped 14,280; empty-refusal 3,848. Both domain variants have
the same measured sizes. These are logical object + backing array sizes,
NOT retained live heap, peak allocation, process RSS or target ABI.

## What this means

The checker is promising as a correctness boundary: it is less expensive
than supply and rejects unjustified facts. But conditional ranges cannot
be used without an enforced input contract, and the preferred route's
unconditional proofs cover just one arithmetic PC. We should not optimize
execution from this prototype. A separate bounded, compact fact representation
and more selective proof supply, or relational invariants where justified,
would need new evidence. No check should be removed merely to increase
coverage or lower cost. Second-host/Fold reproduction remains outstanding.

Raw split logs concatenate in lexical order. Original-stream hashes and
the tested benchmark binary hash are in host.txt. All negative results,
sample facts and measured costs are preserved.

The timed binary was built before the final evidence-printing test helper
was appended; no producer, checker, timing or executable route changed
afterward. That helper regenerated and rechecked the printed examples
in the trace workspace. Research certificate At remains mutable data,
not an execution capability, even when checked successfully.

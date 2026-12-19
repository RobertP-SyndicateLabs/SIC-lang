# Reclaiming a loop-local map without changing ordinary frames

This scratch alternative takes neither the per-use index map nor the
packed storage overlay. The canonical frame and binding table types,
map lookup, writes, and existing compact WORK path are unchanged.
Only a flagged loop with a fresh ordinary iteration frame can try
reclamation; after 16 bodies, a bounded whitelist admits simple local
establishment, mutation, conditionals and refusal, with a bounded set
of expressions. Invocation, lifetime operations, external effects,
and observation acquisition make the body ineligible.

Each iteration still receives a fresh frame and a fresh table
identity with fresh metadata. After a completed body the private
backing map can be detached and cleared. The next eligible frame
can start with that empty map. A table with markers, a published
generation, an oversize map or compact storage is never reclaimed.
A body that aborts never hands off a map, and no map is shared
between executions. The whitelist is a scratch restriction, not a
general proof of non-escape; audit that separately before any
production consideration.

The comparison runs real checked manuscripts: clean source, one
overlay binary with the selector off, and the same binary on.
Counters are a separate untimed build. Linux AMD64, EPYC 9V74,
Go 1.26.4, 11 screening and 19 confirmation paired blocks.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-loop-map-reuse/reproduce.sh
```

## Activation and checks

The independent policy oracle passed for all row limits. The 512-row
run made 496 eligible fresh frames and reclaimed a backing for 495 of
them. The zero-row condition used none. All 200 clean/off/on fingerprints
matched. Isolation and focused race tests passed, including rejection
of marker-bearing and published tables and of bodies that can transfer
scope or acquire observations.

## Confirmation and decision

| Benchmark | Reuse vs. clean | Reuse vs. overlay off |
|---|---:|---:|
| 512-row policy | -1.03% [-6.35%, +2.08%] | -0.68% [-5.80%, +3.18%] |
| 25,000 WORK calls | +1.71% [-3.95%, +25.96%] | +2.94% [+1.54%, +11.19%] |
| Checksum loop | +0.79% [-3.42%, +4.00%] | +1.45% [-0.31%, +5.12%] |

Numbers are paired time changes, with bootstrap 95% intervals.
The policy made **990 fewer allocations** and used **229,702 fewer
allocated bytes** (16.8%), with no established latency win. WORK
and checksum had the same median allocation counts and bytes as
clean source. This avoids the previously observed WORK memory
penalty, but the same-binary WORK timing remains a guardrail
concern, and these data do not isolate its cause. Full compiler
suite passed with the selector on.

**Keep the measured memory saving on the research branch, not a
production change.** Do not claim a speedup, a regression-free
build, or a memory-peak improvement from allocated-byte counts.
The next independent performance target should be the runtime's
operand evaluation and admission, not another storage rewrite
for this particular goal.

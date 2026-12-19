# Evidence for pre-resolved lexical depth

[CPython's fast locals](https://github.com/python/cpython/blob/main/Python/vm-state.md)
put established frame locations in indexed storage. [Go's SSA passes](https://go.dev/src/cmd/compile/internal/ssa/README)
remove work where the compiler can prove it is redundant. SIC can
combine the ideas without depending on a Runic representation:
identify *where* a binding must live, then use the existing read of
its current value and protection marker. Nothing memoizes either.
This experiment isolates depth only; it does not introduce indexed
storage or a proof pass.

## Isolated read cost

The probe compares walking enclosing scopes by name with following
an already-given depth and doing one normal locked read. Every test
read checks both the exact stored entry and its live marker. The
positive control updates both after the address is known. The
negative control introduces a nearer shadowing binding and verifies
that the formerly valid depth is now wrong, so any future runtime
fast path needs a proof of nearest binding for every use or a
fallback. This one is a deliberately fixed benchmark setup, not a
scope planner, and changes no maintained code.

On an EPYC 9V74, Linux AMD64, Go 1.26.4, 15 shuffled paired blocks:

| Binding | Name walk | Known depth | Paired change |
|---|---:|---:|---:|
| Local | 37.91 ns | 38.25 ns | +0.48%, inconclusive |
| Parent | 51.23 ns | 38.89 ns | -24.34%, 15/15 wins |
| Grandparent | 65.33 ns | 38.89 ns | -37.69%, 15/15 wins |

All lanes allocated zero. These numbers assume that the correct depth
is already known and exclude the cost of computing, storing or
checking a proof. They are **not** an end-to-end policy speedup.

## Reproduce

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-lexical-depth/reproduce.sh
```

## How often the opportunity occurs

The full 512-row manuscript ran with the independent policy oracle
and no optimized lookup. Instrumentation in a separate binary counted
nearest-binding depth, with buckets 0, 1, 2, 3+ and no result
(the last expression bucket is unused; successful fixture has no
refusal from an unbound executed reference).

| Caller | Local | Parent | Grandparent | 3+ | No result |
|---|---:|---:|---:|---:|---:|
| Evaluated expression reads | 8,087 | 4,069 | 800 | 0 | 0 |
| Protection dependency inspection | 31,933 | 5,632 | 1,200 | 0 | 0 |
| Other calls to frame.resolve | 8,085 | 4,581 | 800 | 85 | 5,934 |

Only 11,701 of 51,721 evaluated/protection reads (22.6%) in these
two lanes reached an outer binding. Applying the isolated parent
and grandparent deltas to those counts suggests only about 0.17 ms
per full run before planner costs. That is a scale estimate, not a
prediction; it does not include the distinct frame.resolve lane or
the effects of memory access, binary layout, interactions, and
real guards.

**Decision:** depth resolution can help, but is not worth a
standalone runtime change for this workload. Prototype lexical
scope and slot indices together, scoped first to definitely-bound
ordinary locals. Keep the original read as reference and fallback
where a conditional declaration, contextual binding, restoration,
or shadowing prevents a proof. Read the live value and marker and
preserve exact effects, observation, steps and cancellation.
The key next benchmark is whether indexed *same-frame* reads gain
enough without making ordinary WORK or checksum slower. No
maintained source, Runic architecture, or main changes.

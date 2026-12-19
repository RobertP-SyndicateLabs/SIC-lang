# Sharing the binding fetch for flat extraction preflight

The earlier [operand profile](../2026-12-19-operand-cost) counted
many repeat binding searches. This overlay isolates a tractable
subset: EXTRACT with an integer literal or reference as the index,
and a reference as the data source. It does not handle compound
operands, and the checked expression shape is the eligibility guard.
It changes neither ordinary frame types nor the AST.

After the original lifetime poll, normal fraction analysis would
resolve the operands, then protection analysis would resolve them
again. The experimental path carries the already resolved table for
the duration of that preflight and reads a live marker only when
needed. It preserves the left fractional short circuit and fractional
refusal precedence; it does not prefetch a right binding if the
earlier checks would have stopped. The value itself is not retained
by the optimization. There is no map of hints, no cache across
checks, and no reuse across expression evaluation or lifetime polls.
The experiment assumes the interpreter's existing single mutating
owner for the relevant frame; it is not a concurrent-mutation proof.

Four timed lanes: clean runtime; overlay off; syntax-only (skips
the known-absent scans after running the original live checks);
and shared (uses the same syntactic restriction, plus shared operand
resolution). The shared vs syntax contrast isolates the additional
binding reuse much better than comparing separate binaries.
Counters and tests never run in timed benchmark loops.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-shared-extract-preflight/reproduce.sh
```

## Activation and behavior

The actual 512-row manuscript used the path for 2,049 extractions
and made 2,561 binding searches there, with no raw marker-map accesses
in those unmarked fixtures. That removes the second lexical search
for each eligible operand when compared to the original extraction
preflight. The 864 refusal/result and cancellation comparisons cover
missing, empty raw, integer and fractional bindings, marked and
unmarked cases, both name patterns, a literal selector and nearer
shadowing. The separate manuscript tests cover 416 bounded comparisons
of output, diagnostic, logical charges, polls, and observation state.
Independent oracle results, the full compiler suite with the probe
enabled, and the focused race suite passed.

## Timing

Linux AMD64 EPYC 9V74, Go 1.26.4, one Go scheduler thread, CPU-4
affinity. Thirteen shuffled blocks screened the workload set;
19 other shuffled blocks confirmed the full policy and checksum.

| Pair in confirmation | Full policy | Checksum |
|---|---:|---:|
| Shared vs. clean | -2.03% [-4.51%, -0.63%] | +1.41% [-0.28%, +6.13%] |
| Shared vs. overlay off | -3.26% [-5.27%, -1.82%] | +0.97% [-2.06%, +3.77%] |
| Shared vs. syntax only | -3.39% [-4.58%, +0.30%] | +1.45% [-3.13%, +3.91%] |

Changes are paired medians with bootstrap 95% intervals;
negative is faster, and values are not ratios of displayed
standalone medians. Shared beat the clean policy in 14/19 blocks
and same-binary off in 16/19. There was no allocation improvement.
The comparison to syntax alone remains inconclusive, and the
checksum data do not establish non-regression.

**Keep for confirmation, not adoption.** This is a modest
end-to-end policy gain in one Linux confirmation run, not a
language-wide gain or proof that the fetch is solely responsible.
Before production qualification, repeat across linker layouts
and include non-extract and protected-work guardrails. Main and
the maintained runtime are unchanged. No Fold run.

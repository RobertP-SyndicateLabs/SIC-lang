# R.3b.2a: Direct private compact lowering

Research-only overlay on R.3b.1a commit
`3fab5584f4cf554949fe0a6bb6cc66700261d123`, tree
`74dca5e14a51df328dcc18d534c30e4faefe0c29`. Does not use lazy provenance.
Does not change production files, opcodes, evaluator, grammar, accepted WORKs, or
release standing.

The experimental producer emits the existing PC-indexed compact representation
directly, including exact integers, spans and unmodified operation order.
It does not construct an originating generic plan, stringify a numeric literal
to encode it, or copy its own private slices. The decoder still reconstructs a
generic audit input from the actual numeric records. Exact regeneration from
independently rechecked source, hand-written source fidelity, and structural and
cycle verification all run, unchanged, before constructing a private executable.
The internal verifier returns only the separately checked manuscript and WORK,
never the input slices. The source-only constructor transfers its own fresh
slices; externally submitted streams still use the historical snapshot route.

Direct emission uses append and can retain excess backing capacity. Neither
preallocation, pooling, specialization, nor new encoding is part of this test.
All widths are checked before narrowing; existing independent decoding checks
each record again.

Reproduce on Linux Go 1.26.4 with
`bash tools/benchmarks/runic/r3b2a/reproduce.sh /tmp/new-empty-run /tmp/new-results CPU1 CPU2`.
Use isolated CPU capacity and do not run concurrent experiments. Pin two
available CPU IDs. Both sessions on one machine are not independent host evidence.
The maintained CLI has no Runic command. The checked Runic invocation entry
uses the actual canonical invoke/cleanup path and direct-PC body adapter.

Timing lane 0 is the optimized canonical comparator for full fresh/prepared
execution, lane 1 R.3b.1a, lane 2 direct. Noise is three labels on R.3b.1a.
Producer lane 0 is CHECK alone; lanes 1/2 operate on a checked AST (generic
lowering plus encode versus direct lowering). Verifier lane 0 is exact
regeneration alone; lanes 1/2 measure original snapshot + complete verification
versus complete verification of the exclusively owned stream. Component times
are diagnostic and are not summed as a replacement for fresh measurements.
Memory lane 0 repeats lane 1 as a control. Memory batches preserve 128 distinct
plans, measure allocated bytes and estimate retained bytes after GC.

# R.4c.4 — conditional specialization with explicit slots

Research-only candidate. See REPORT.md for scope, exact authority, tests,
paired observations and disposition. All files are disposable source overlays,
scripts or evidence, not maintained compiler sources. No automatic execution
selection, native generation, adoption or main changes.

With Go 1.26.4, Python 3 and a complete local clone containing the pinned
Integration I and research checkpoints:

    bash reproduce.sh /path/to/full/clone /path/to/empty/output qualify
    bash reproduce.sh /path/to/full/clone /path/to/output measure

Use a quiet host and run timing sessions exclusively. The first command
reproduces all trace-free and separately instrumented qualification gates
and builds the trace-free benchmark binary; the second measures and
recalculates summaries. Alternatively pass all to an empty output path.
Previous candidate sources are obtained **from the exact pinned commits**;
they are not imported from a mutable branch. PGO is off. Raw measurements
are text rows, CSV summaries include retained pairs and all warmups remain
in raw data. Memory records are forced-GC retained heap estimates and a
separate GC-disabled whole-batch end reading, not process RSS or exact
peak occupancy.

## Physical Fold qualification candidate (not yet measured)

On the physical Android ARM64 Termux device, authenticate the exact published
R.4c.4 research commit before using the directory containing this script. With
native Go 1.26.4 and a complete clone, run:

    bash fold.sh /path/to/full/clone /path/to/empty/output qualify
    # On a cool quiet device after successful correctness qualification:
    bash fold.sh /path/to/full/clone /path/to/output measure

The script requires native android/arm64; it rejects Linux AMD64 or non-native
target settings. Actual owner verification of physical device is still needed.
It checks the source/evidence manifest first; full ordinary regression,
focused differential and ordered trace/CLQ replay, vet, live cancellation
and guard-removal control remain required. Android race is explicitly not
run; Linux race passed. No automatic dispatch, installation, main
modification, or release is authorized. Preserve all timing rows, guard
evidence, heap observations, toolchain and host log.

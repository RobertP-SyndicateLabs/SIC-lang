# Native Fold qualification for the combined optimization stack

This runner is for the **research overlays**, not a release or merge.
The exact source is commit `865b08b08d39360c80a99bdea8baa302f7decc39`,
tree `55e9f4c1bdd5dfa68c6df14cce820be9e3828f9a`. The maintained compiler
in this source does not contain the three prototypes. The runner builds
them in temporary archived copies and does not change Git refs or your
working copy. The inconclusive private-write changes are excluded.

## Lanes

- Gate H: exact merged baseline, `391e294`.
- Maintained: the existing optimized compiler, no research overlays.
- Overlay off: exact same experimental executable as the remaining
  lanes, but all new switches off. This separates code/data layout
  effects from enabling an optimization.
- Guard + reads: prepared compound guards and private row-table reads.
- Full stack: both above plus validated syntax-only consequence routes.

The full repository suite and diagnostic inventory run on the maintained
binary's source. The scratch overlay separately runs canonical, CLI, and
compiler tests, vet, H71 differential and H7 interrupt/shutdown,
an audit count and five deliberate
wrong-route controls, five original protected refusals, 36 exact
on/off fingerprints, and CLI result/refusal parity for six allowance
fixtures on all five lanes. Individual benchmarks also check expected
output/refusal during measurements. The runner reports the known scratch-only C1-R021 source-mapping drift
separately, without rewriting the registry or treating a scratch PASS as a
release signoff. Any unexpected registry failure stops the run.
No Android race claim is made;
Linux focused race evidence is in the preceding prototype reports.

Benchmark windows: 13 randomized paired blocks by default, for checked
and freshly validated 512-row execution, early refusal, checksum, and
governed execution. 'Full' parses and validates inside a running
benchmark process; it does not represent an OS launch. Raw block data
are written to `stack-raw.csv` alongside the log. The script preserves
results under the Termux home directory. Allow the phone to cool first
and avoid multitasking while it runs.

## Launch

From a checkout containing this runner, use:

```sh
bash tools/benchmarks/dot/evidence/2026-12-20-fold-combined/qualify-fold.sh
```

Requires Termux with native Go 1.26.4 and Python 3. Use
`--qualify-only` to omit timings. `--rehearse-linux` explicitly runs
on Linux and never emits an Android PASS. The native proof is pending
until the device produces its own log and timing data.

## Linux rehearsal result (one host)

The 512-row reused-manuscript median was 14.384 ms on Gate H, 8.492 ms
on maintained, and 7.468 ms with the full stack. Paired reductions were
48.39% versus Gate H (95% interval 39.41% to 56.34% less; 13/13 wins)
and 18.03% versus maintained (7.49% to 31.25% less; 11/13 wins).
Combined gains were measured directly, not obtained by adding isolated
percentages. The revalidation and early-refusal differences against
maintained were inconclusive. Governed execution was 7.72% faster than
maintained in paired blocks; checksum gains versus maintained were
inconclusive. These are one Linux run, not physical Fold numbers.

The rehearse command reached the build and behavioral checks; after
differentiating the known scratch inventory failures from the maintained
inventory, the corrected run was rehearsed from the same verified builds
through the end marker and raw timing output. See [review](REVIEW.md)
and [Linux log](results/linux-rehearsal.txt).

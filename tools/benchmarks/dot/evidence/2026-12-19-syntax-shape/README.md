# Pre-Runic experiment: reuse structural expression facts

Baseline: `35271641515f36165363e45ac43ea8979168a558`, with the same
production runtime as independent review anchor `b95b738`.
This experiment uses the existing canonical AST and tree walker. It
does not build Runic or specialize any runtime authority decision.

The scratch implementation memoizes five yes/no facts about syntax in
a bounded, lazy side table per top-level executor. A fact says whether
a family of operations might be present; a reference explicitly
keeps the fraction check live. If a family may be present, all original
checks for that family still run in the original order on live state.
Cancellation is still checked before inspecting a node. Unrecognized
kinds, unavailable caches and a filled cache fall back to all existing
checks. Binding values, markers, visibility, observation state and
authority are never memoized. Independently constructed executors that
do not receive a table use the unchanged path.

This is a targeted in-place optimization prototype for a disposable
checkout, not an integration patch. The comparison includes cache
allocation and classification in both the CLI and policy timings.

## Reproduce

Create two disposable checkouts of the baseline. Let BASE and TRY be
their paths, E the local evidence directory that contains this
experiment and its predecessors, D this experiment's directory, and
OUT a previously created scratch directory. Use Go 1.26.4 and Python
3.12, adjusting the CPU affinity if needed.

```sh
(cd "$TRY" && git apply --unidiff-zero "$D/syntax-shape.patch")
cp "$D/canonical_consequence_shape_probe_test.go.txt" "$TRY/compiler/canonical_consequence_shape_probe_test.go"
(cd "$BASE" && go build -buildvcs=false -o "$OUT/sic-base" ./cli)
(cd "$TRY" && go build -buildvcs=false -o "$OUT/sic-try" ./cli)
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$E/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h ./sic-base --candidate ./sic-try --rounds 21)
mkdir -p "$OUT/base-probe" "$OUT/try-probe"
python3 "$E/2026-12-19-capacity-policy/build_probe.py" "$BASE" "$OUT/base-probe"
python3 "$E/2026-12-19-capacity-policy/build_probe.py" "$TRY" "$OUT/try-probe"
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$E/2026-12-19-literal-leaf/compare_capacity_probes.py" base-probe/probe try-probe/probe)
(cd "$TRY" && go test -race -count=1 ./compiler -run '^Test(DotSyntaxShape|Canonical|Metadata|H8cJSON|StructuredIntegerArray)')
```

The CLI comparator option named `--gate-h` receives the unmodified
reviewed runtime here, not the original Gate H. This branch is not
being merged; scratch source fingerprints have not been refreshed and
no native Fold testing of this patch has been performed.

## Observations

Linux x86-64, AMD EPYC 9V74, CPU 4, GOMAXPROCS=1 during timing,
Go 1.26.4 and Python 3.12.16. The public CLI matched exit status,
stdout and full stderr for 56 fixtures. The policy probe matched
106 cases against the reference and three cancellation cases, with
identical outputs, categories and full diagnostics across builds.

Selected paired changes. Negative values mean reduced time. Warm
capacity still includes public source validation; CLI values include
launch. The independent lane medians and raw samples are in
[CLI data](results/timings.txt) and [capacity data](results/capacity.txt).

| Workload | Paired time change | Candidate wins |
|---|---:|---:|
| Capacity, 128 rows | -12.27% | 14/15 |
| Capacity, 512 rows | -8.91% | 14/15 |
| Capacity, last-row refusal | -6.81% | 15/15 |
| Capacity, 8 rows | +2.30% | 7/15 |
| Checksum | -6.68% | 18/21 |
| Wide integer, 4,096-bit | -7.41% | 19/21 |
| Launch and print | +9.83% | 7/21 |

This was a better lead than special-casing a literal. The small inputs
did not establish a win, and launch-only timing had an interval
crossing zero but cannot rule out a slowdown. Keep this as a scratch
candidate. Before considering adoption, measure memory/short-run cost
and reproduce with same-binary controls and on the physical Fold.
No optimization in this commit has been added to the released executor.

The [focused Linux race suite](results/race.txt) passed, including a check that reusing the same expression shape still observes changed bindings.

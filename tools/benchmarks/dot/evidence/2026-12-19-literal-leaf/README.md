# Pre-Runic experiment: cheaper INTEGER literal leaves

Frozen independently reviewed runtime: `b95b738f894121da23f3b3d2161865e14e63554e`.
The prototype is a patch for a scratch checkout, not a production change.
It specializes only an INTEGER literal when the enclosing expression
has no observation accumulator. It keeps the same logical charge, host
lifetime check, integer parser, source span, and error conversion;
general expression evaluation and all admission checks stay in place.
It does not skip storage or execution checks for references, and it
does not start Runic or change the review decision on the pinned revision.

## Reproduce

Use two disposable checkouts at the review anchor and Go 1.26.4.
Let BASE and TRY point at those source directories; D is this
experiment directory and E is the full evidence directory holding it.

```sh
(cd "$TRY" && git apply --unidiff-zero "$D/integer-leaf.patch")
(cd "$BASE" && go build -buildvcs=false -o "$OUT/sic-base" ./cli)
(cd "$TRY" && go build -buildvcs=false -o "$OUT/sic-try" ./cli)
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$E/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h ./sic-base --candidate ./sic-try --rounds 21)
mkdir -p "$OUT/base-probe" "$OUT/try-probe"
python3 "$E/2026-12-19-capacity-policy/build_probe.py" "$BASE" "$OUT/base-probe"
python3 "$E/2026-12-19-capacity-policy/build_probe.py" "$TRY" "$OUT/try-probe"
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$D/compare_capacity_probes.py" base-probe/probe try-probe/probe)
(cd "$TRY" && go test -race -count=1 ./compiler -run '^Test(Canonical|Metadata|H8cJSON|StructuredIntegerArray)')
```

The legacy CLI comparator calls the left lane “Gate H” in its option
names; for this experiment both lanes use the reviewed H.8 runtime and
differ only by the scratch patch. A build-time experiment does not
refresh H61 source fingerprints; the focused compiler suite is not
an integration qualification. No Android measurement of this patch
was attempted.

## Observations

Linux x86-64, AMD EPYC 9V74, CPU 4, GOMAXPROCS=1 for timing,
Go 1.26.4 and Python 3.12.16. The regular CLI comparison matched
status/stdout/stderr across 56 fixtures; the warmed policy probes
matched all 106 policy cases plus three cancellation checks, including
complete diagnostics. The CLI samples are process timings; the two
capacity executables time the same manuscript in-process, with public
source validation still enabled. Both use shuffled paired blocks.

The shortcut was not compelling enough to adopt. Exact arithmetic
improved 2.51% paired (15/21), checksum was 1.11% slower paired, and
the branch/WORK comparison was close to flat. On the capacity policy
it improved the 512-row case 1.48% paired (10/15) but the eight-row
case took 8.80% longer (4/15 wins). Measurements are too workload
dependent to call this a general improvement. See the
[CLI results](results/timings.txt) and [capacity results](results/capacity.txt)
for all cases and block counts.

Do not adopt the patch. Next test whether static syntax facts can
avoid repeated expression-tree walks. Record only structural facts
as candidates for caching, not binding values, authority, observations
or the outcome of a live check; those would still be checked where
the language requires them. Preserve the review- and Fold-qualified
runtime while the next candidate is evaluated.

The [focused Linux race run](results/race.txt) passed on the scratch candidate.

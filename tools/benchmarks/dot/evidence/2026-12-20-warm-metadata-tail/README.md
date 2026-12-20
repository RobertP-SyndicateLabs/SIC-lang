# Warm 512-row profile and two narrow runtime experiments

Linux x86-64 Intel Xeon Platinum 8573C, Go 1.26.4. Source pinned to the
Fold-qualified maintained runtime `ef70e8d`. No production code changed
on the branch. Only disposable clones are edited. Source fingerprints,
full tests, vet, focused race checks, and H.71/H.7 are separate from
the timing harness. Both scratch registries retain all 53 identities
and source-reference inventories.

## Profile diagnosis

Two uninstrumented CPU sample runs on the reused checked policy tree
placed roughly 45% of sampled CPU in expression execution
(`expressionValueCore` cumulative); around 16-17% in protection
dependency traversal; around 16-18% in binding reads; and about
9-12% in entry capture. These are overlapping cumulative call stacks,
not components to add. Read-lock atomic operations alone account for
about 8-11% of flat samples, and GC/allocation also appears. In the
first allocation profile, binding publication accounted for 52% of
cumulative allocated bytes and the structured integer input decoder
34%. These are allocation traffic, not peak live memory.

## Tested

- `candidate`: skip the observation merge when neither the newly
  evaluated value nor its evaluated children carry an observation
  dependency. The defer still restores enclosing state on success or
  failure. Existing charge, lifetime, admissibility, and observation
  paths are retained. Focused test exercises an observed child followed
  by an ordinary sibling, and verifies the enclosing dependency stays.
- `private`: only on the already proven synchronous, private and
  marker-free row table, test local name existence directly when reading
  protection. A local miss still searches outward; shared, marked, and
  compact storage still use the ordinary guarded read. Focused test
  covers parent protection, raw-empty shadowing, and a live local marker
  transition. No payload or marker is cached.

The [initial screen](results/initial-metadata-summary.txt) on CPU 4 had
wide intervals and did not establish a gain. The [three-lane rerun](results/confirmed-summary.txt)
on CPU 7 used 21 randomly interleaved blocks, plus a discarded block.
All 36 exact source-execution fingerprints matched on the three lanes.
Negative paired timings mean less time than the current maintained source.

| Workload | No-dependency tail change | Private existence lookup |
|---|---|---|
| Policy, validate and execute | -13.97% [-22.89%, -1.16%] | -4.53% [-9.15%, +8.49%] |
| Policy, reused checked manuscript | -0.75% [-7.68%, +7.26%] | +5.00% [-4.03%, +13.26%] |
| Checksum, 25,000 | -10.86% [-13.79%, -4.60%] | -2.70% [-8.67%, +0.80%] |
| Governed, 12,000 | -5.46% [-10.48%, -4.80%] | +4.76% [-4.40%, +10.16%] |

These lanes were tested separately, not stacked. Initial and repeat
absolute timings differed materially, and the tested change was not an
established win on the prepared policy. Treat the apparent checksum and
governed improvements as follow-up candidates, not a reason to merge.
The private lookup does not earn adoption. Benchmark correctness does
not prove semantic equivalence in general.

## Decision

Keep both experiments off the maintained runtime. Next, reduce redundant
expression and binding work on the prepared row path while keeping live
admission checks. A more targeted guard-plan experiment should preserve
the original check and charge order and use unrelated warm workloads as
controls. No new language comparisons or Fold results here.

Reproduce with `SIC_BENCH_CPU=7 bash tools/benchmarks/dot/evidence/2026-12-20-warm-metadata-tail/reproduce.sh`
on a permitted quiet CPU. Use the comparable execution context, not the
absolute timings from a different host or CPU allocation.

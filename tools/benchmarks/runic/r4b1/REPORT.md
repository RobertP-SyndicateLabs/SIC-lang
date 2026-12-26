# R.4b.1 — Profile the verified micro-block regression

**Disposition: independently confirmed regression, causal mechanism narrowed; no performance adoption.** Retain R.4b as a correctness-qualified negative result. Prioritize R.4c explicit operand/storage investigation, separately qualified. No new execution format, automatic dispatch, arithmetic specialization, block-executor change, maintained source change, or merge.

## Scope and precheck

- Maintained Integration I: `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`, tree `f78f1296a194f6fb205e61b4d47adcc7d8680825`.
- R.4b exact research source: `a63ac087b7b9556c8e3db5eac81ee346abd33765`, tree `9c4bd56e5ac8ba5c73a487efa4ab373a033cf565`. No evaluator modifications. The pinned R.4b overlay was reapplied and candidate evaluator bytes compared exactly to the archived source.
- Four decision lanes, one scratch test binary: unchanged generic; identical-code generic noise; unchanged grouped R.4b; **all-singleton partition control**. The latter uses the exact same expanded block evaluator but installs one independently checked tag per original operation. The original stream, original operands and original semantic authority remain unchanged. Even the all-singleton control undergoes complete ordinary admission and independent R.4b map installation. Fresh all-singleton preparation builds the singleton map instead of greedy grouped projection, so the fresh comparison is not isolation of runtime grouping.
- The singleton control was previously admitted by the R.4b checker and ordered trace qualification; this campaign replayed its actual API for all six measured cells and sampled each resource/cancellation prefix for the small two-iteration form. The pinned 23,226 full historical fingerprint/API cases, 75,444 malformed/stale/bounds controls and 2,346 interior-target controls were independently rerun before measurement; all passed. No new full-suite/race claim: previous R.4b qualification archives contain those records.
- A complete untimed canonical/generic/grouped and canonical/generic/singleton fingerprint comparison established each timed cell's exact mathematical result, charge and poll counts, refusal and source semantics; closed-form arbitrary precision results were independently checked. Every timed and profiled invocation checked exact result and error string, not merely elapsed time. Timed paths contain no trace gathering or synthetic cutoff polling. Existing source-diagnostic scratch reconciliation preserved the same 53 identities and one additional already-qualified C1-R018 location.

## Method

Pinned Go 1.26.4 linux/amd64, AMD EPYC 9V74, PGO off, GOMAXPROCS=1. Two sequential CPU-affinity sessions (0 and 1) on the same cloud host. Other authorized research work quiesced for measurement. Four lanes, nine balanced rotating/reversing fixed-work rounds per cell per session, round zero excluded, eight retained pairs per session. Each row measures exactly the same number of complete invocations as its peers, with allocation counters and GC performed before the timed batch. Prepared execution uses previously admitted immutable plans; fresh performs full admission and work in every operation (zero-iteration controls). No benchmark calibration differences. See [timing summary](results/timing-summary.csv) for matched ratios, allocation counts and sessions; six cells, 432 raw rows / 384 retained.

CPU sampling was a separate campaign in a new process per profile, with the same four lanes, two sessions, exact fixed invocation counts per cell and a completed warm invocation + GC outside the profiled interval. Two opposite case orders and rotated/reversed lane order; counts and order preserved. Go runtime CPU profiling runs at 100 Hz; start/stop and file operations outside measured workload, no profiler enabled for fixed-work timing. Profiling wall time includes loop checks but not the initial prepare of a prepared plan. Exact recorded logical obligations:

| Prepared shape at n=10,000 | original logical PCs per invocation (pinned R.4b trace) | grouped dispatches | charges | polls | complete invocations per profile |
|---|---:|---:|---:|---:|---:|
| counter | 220,022 | 140,013 | 80,010 | 120,018 | 700 |
| local | 510,027 | 310,016 | 200,012 | 290,021 | 260 |
| nested | 2,000,027 | 1,230,016 | 750,012 | 1,120,021 | 95 |
| wide | 360,027 | 220,016 | 140,012 | 200,021 | 190 |

The fresh controls at n=0 use 11,000 counter or 3,700 nested invocations per profile; charges/polls 10/18 and 12/21 respectively. Actual untimed oracles rechecked charges/polls across lanes. Original dynamic logical-PC counts are from pinned R.4b trace evidence, not new timed instrumentation. Total 48 profiles, 7,119 sampled ticks (71.19 seconds of sampled CPU across all lanes/sessions; 93–310 ticks per profile). CPU samples divided by completed invocations, not profile duration or differing physical dispatch counts. Sampled CPU/time measured inside workload ranged 0.927–0.999.

Hardware performance counters **unavailable**: Linux host had no `perf` executable (`perf_event_paranoid=2` recorded, not proof that a particular PMU event would be permitted). Instruction, cache/TLB, branch-miss, pipeline/stall causes cannot be established. No device, energy, physical Fold, or peak-memory claim.

## Paired fixed-work timing

Ratios above 1 favor denominator. All 16 retained paired observations/cell, with both sessions' medians available. The all-singleton control holds expanded compiled evaluator and map access mechanism constant, but changes dynamic path through it; it is not an isolation of the physical map-load latency or cache behavior.

| Shape | phase | generic/blocks | noise/blocks | generic/singleton | noise/singleton | singleton/blocks | generic/noise |
|---|---|---:|---:|---:|---:|---:|---:|
| counter | prepared10k | .708 | .712 | .970 | .953 | .728 | .979 |
| local | prepared10k | .664 | .642 | .996 | .962 | .674 | 1.000 |
| nested | prepared10k | .609 | .594 | .913 | .935 | .659 | .972 |
| wide | prepared10k | .773 | .780 | .954 | .948 | .799 | 1.047 |
| counter | fresh0 | 1.034 | .971 | 1.021 | .970 | .985 | .971 |
| nested | fresh0 | 1.031 | 1.011 | 1.088 | 1.027 | .954 | 1.089 |

All four prepared shapes exhibit the same adverse group-vs-singleton median in both sessions. Grouped beats generic only 3/64 prepared pairs and same-code noise 3/64; grouped beats singleton 6/64. The exact same expanded evaluator with singleton map recovers most of the lost performance despite preserving map lookup and compiled body. It is not uniformly equivalent to generic (notably nested), but substantially closer. The two fresh n=0 cells are noisy and admission-dominated: do not infer faster preparation or performance adoption. Prepared allocation count/bytes practically identical across each cell (e.g. nested: 9/952 B in all lanes; wide ~60,024.5/~4,323,178 B). Fresh grouping adds five allocations vs baseline; singleton adds four. Allocation traffic is not retained or peak memory.

## Profile attribution

The [profile summary](results/profile-summary.csv) records exact completed invocations, wall ns, sampled CPU ns, original logical charges/polls and sample counts. All categories are **flat** (each sample counted once at the innermost leaf of stack including inline metadata), not cumulative. Source categories in `summarize.py` are descriptive: evaluator fetch/dispatch combines loop, record fetch and switch; provenance is standalone span fetch; governance call site includes source call expression and any associated span fetch; operand movement includes stack, slots and source-level slot-read call expressions. Exact numeric helpers and arithmetic call sites may not capture all physical operand handling. Source lines can contain several machine operations, and samples can skid or reflect caller/callee register state. These are not pure microbenchmarks of those components.

Median CPU ns per completed invocation (mean of two session values), presented in milliseconds:

| Prepared 10k | generic | identical noise | singleton | grouped |
|---|---:|---:|---:|---:|
| counter | 2.114 | 2.200 | 2.164 | 3.207 |
| local | 5.154 | 5.327 | 4.750 | 7.981 |
| nested | 19.105 | 19.474 | 20.053 | 31.632 |
| wide | 7.684 | 6.711 | 6.526 | 8.553 |

Nested is the strongest explanation witness. Flat sampled attribution (ms per invocation):

| Group | generic | noise | singleton | grouped | grouped − noise |
|---|---:|---:|---:|---:|---:|
| evaluator operand movement | 1.947 | 2.000 | 1.684 | 6.947 | +4.947 |
| evaluator governance call sites | 2.789 | 2.211 | 2.526 | 5.526 | +3.316 |
| governance helpers incl lifetime/accounting | 2.895 | 4.368 | 3.684 | 6.368 | +2.000 |
| slot helpers | .789 | .632 | 1.000 | 2.526 | +1.895 |
| evaluator fetch/dispatch | 5.368 | 5.158 | 6.316 | 5.158 | .000 |
| evaluator standalone provenance | 2.105 | 2.632 | 2.053 | 2.158 | −.474 |
| evaluator arithmetic call sites | 2.105 | 1.263 | 1.842 | 1.579 | +.316 |
| exact numeric helpers | .684 | .842 | .368 | .789 | −.053 |
| total sampled CPU | 19.105 | 19.474 | 20.053 | 31.632 | +12.158 |

The additional sampled CPU is therefore concentrated at **grouped operand movement and slot accesses, and governance call-site/helper paths**, not primarily at the top-level dispatch line or exact numeric helpers. For example, the grouped nested executor alone attributes ~3.000 ms to line 52 of the preserved `r4b_evaluator.go` (charge/load group: explicit second-record access, slot read, stack append) and ~2.474 ms to line 64 (charge/lifetime group: lifetime check with second span). Identical original logical charges/polls do not guarantee equal generated physical work.

Compiled machine text is 5,061 B generic vs 9,618 B grouped/singleton (+90.04%). The fixed prologue stack-frame subtraction is actually **824 B vs 816 B**; a larger static stack frame is not the observed explanation. The exact same expanded body/lookup mechanism running singleton tags is a stronger control than comparing unrelated functions. Grouping changes executed code paths and call sites in that same body; a code-size-only or map-fetch-only explanation is insufficient. But group-path cache behavior, branch prediction, register spills/moves, and span materialization may be entangled. Software sampling/attribution plus this ablation narrows the mechanism; it does not identify a single microarchitectural cause. Source block methods call the same original helpers and perform the original ordered effects; grouped instructions add second-PC addressing and stack/slot work at distinct call sites. No claim that every apparent sampled ns corresponds to a separate required logical operation. **The real measured regression is established; the exact CPU reason is unresolved.**

## Implications and limits

1. Do not adopt the grouped interpreter or chase dispatch count as a singular metric. Generic R.3b.1a remains the maintained reference.
2. R.4c explicit-slot/register-oriented experimentation is motivated by the concentration of sampled CPU around stack/slot access and the failure of grouped execution to eliminate that movement. This does not imply that changing the representation will necessarily make the CPU faster.
3. A future isolated machine-code analysis or hardware-enabled profiling run could distinguish dynamic instruction count, memory traffic, spills, branch and cache effects. None were measured here. Fresh-run overhead needs its own investigation; no altered candidate recommended.
4. Results are bounded Linux research evidence on these cases, not universal optimizer, language, hardware or cross-target performance claims.

## Evidence and reproduction

`bash reproduce.sh /path/to/full/SIC-lang/clone` reproduces pinned overlay and prechecks in a disposable directory. Set `SIC_R4B1_MEASURE=1` for all fixed-work timing and profile measurements; ensure no other heavy research jobs share the machine. Both timings and profiles run sequentially. CPU pin selection, original source checks, exact outcomes, profiling data and timing parser are in the preserved harness. One may also recalculate archived summaries using `python3 summarize.py results /path/to/disposable/overlay/compiler`.

The raw timing and profile-session logs and exact profile ordering remain separate text files. Original protobuf CPU profile files and decoded `go tool pprof -raw` output are present in the six exact binary transport chunks (three per session). Reassemble and unpack, e.g.:

```bash
mkdir extracted
cat results/profiles-1.tar.gz.part-* | tar -xz -C extracted
cat results/profiles-2.tar.gz.part-* | tar -xz -C extracted
```

The `profiles/` directory holds the original protobufs, and `raw/` holds decoded locations/sample stacks, including inline frames. The original binary itself is not archived; its hash, symbol sizes and prologues are recorded. Rebuild via the reproduction script to inspect additional source/assembly; preserved raw sample data already contains source positions, so summary recalculation does not require the binary. The complete flat source-line table is gzip-compressed for transport (`gzip -dc results/profile-flat-lines.csv.gz`). `profile-categories.csv` contains each session/category; `profile-categories-summary.csv` cross-session aggregation. No samples or adverse rows discarded from the profile campaign. SHA256SUMS authenticates every artifact except the manifest itself.

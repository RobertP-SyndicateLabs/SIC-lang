# SIC-Lang research progress and evidence index

**Supplemented December 31, 2026.** For maintained integrations, see [current state](development/CURRENT_STATE.md). The earlier December 26 research snapshot is retained below. This is a reader-facing index, not a
normative specification, production integration decision, or release.

The stable reference for the integrated canonical Gate H runtime is
[`391e294`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/391e294fb69601335d55c3451f3d49e74247a17c).
It was integrated following exact-revision qualification, including physical
Android ARM64 execution. The Integration I consolidation and opt-in preview build on that reference;
see the [final disposition](../tools/integration-i/FINAL_DISPOSITION.md).
Other research candidates remain excluded from maintained execution.

Research takes place on [`dot/optimizations`](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/dot/optimizations).
For reproducibility, use the full commit URLs in the index rather than
assuming the moving branch is identical to a recorded experiment.
The maintained runtime and all qualified historical references remain
separate from the experimental research routes.

## December 31 research and qualification supplements

The following qualified research packets are distinct from maintained runtime
qualification:

| Packet | Scope and evidence |
|---|---|
| FRESH.7 / APP.4 | [Renewal research](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/661f69044af23adbce6ae0a46e6d290f61efbc86/docs/research/semantic-integrity/fresh7/REPORT.md) and [monitor qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/661f69044af23adbce6ae0a46e6d290f61efbc86/tools/research/app4/REPORT.md). A corrected implementation of the bounded renewal preview was adopted in VIII; see its [corrected qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/8d9d7059f1fb2e394d1134b2501da21f46738e40/tools/integration-viii/contextual-compatibility/REPORT.md). The original packet remains historical. |
| Interop.2 | [Cross-language source-generation qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/661f69044af23adbce6ae0a46e6d290f61efbc86/docs/research/interoperability/interop2/REPORT.md): 35 fixed manuscripts, 74,798 outcomes per Python and Go target; no general translator or production activation. |
| FV.1i | [Governed composed WORK correspondence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/661f69044af23adbce6ae0a46e6d290f61efbc86/docs/research/formal-verification/fv1i/REPORT.md): 83,043 bounded governed outcome comparisons; not a general compiler proof. |

The [original physical Fold campaign](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/644db09e8e4841d3b6039d8d5eac433341584c77/tools/integration-viii/fold/REPORT.md)
records physical correctness for the four packets; the corrected VIII
candidate has its own [physical evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/a1457c4ca96f36cbbfc225ce3ecb1a0a7fbe6694/tools/integration-viii/contextual-fold/REPORT.md).
Neither Android race qualification nor Android Lean proof replay was run.
No new performance conclusion follows from those correctness campaigns.

## Integration I and December 26 research

The [final disposition](../tools/integration-i/FINAL_DISPOSITION.md) records
the exact qualified I-A and I-B trees, physical Galaxy Fold correctness,
independent review, Creator authorization, timing uncertainty and rollback.
The explicit `sic runic` preview is separate from ordinary `sic run`.
Physical Fold fresh nested 10k measured 5.09x versus optimized canonical;
Linux measured 6.26x. The research branch remains unchanged.
Additional independently preserved experimental work includes
[R.3c.0a efficient fact generation](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/d2c44d792c9914f315bab4cd4b0d9aa40588d1b1/tools/benchmarks/runic/r3c0a/REPORT.md),
[R.3c.0b invocation domain classification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/62fa17edc5d3dc92f45d337e705cda1410f7b991/tools/benchmarks/runic/r3c0b/REPORT.md),
[R.3b.2d typed equality and adaptive structural verification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/1226de72ac4e476bb70347d746a0c4420374cc4b/tools/benchmarks/runic/r3b2d/REPORT.md)
and [R.4a native execution design](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/693979888207af54635741f94a1405ca23384c01/tools/benchmarks/runic/r4a/REPORT.md).
These are research-only, not admitted preview optimizations.

## Progress at a glance

| Research boundary | Evidence |
|---|---|
| Optimized canonical reference | [ef70e8d](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/ef70e8da56827e913befd8228362f090f64dc88d), Fold-qualified |
| R.0 / R.1 | Reproducible baseline; bounded exact INTEGER lowering and evaluation; [R.1c independent fidelity](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/681869ecb4fbe948888c56f166f8ef88019a1670/tools/benchmarks/runic/r1c) |
| R.2 | Governed mutation, iteration, actual local expiry and independent cycle-state verification |
| R.2c | [Fresh invocation comparison](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/ee68a41bb007e922f5c8f948d5e27cdf640271e4/tools/benchmarks/runic/r2c/REPORT.md), up to 4.76x vs optimized canonical in the measured 10k nested workload |
| R.2d | Independent isolated optimization experiments; mixed results preserved rather than adopted universally |
| R.3a | [Intrinsic representation architecture](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/2de79db5c459f41c1fd326faed99543d72ba48a7/tools/benchmarks/runic/r3a/REPORT.md) |
| R.3b.0 | [Compact representation feasibility](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/bc077cdb9839a5d424e90dcef1e07fd6ae37162d/tools/benchmarks/runic/r3b0/REPORT.md): 48 to 16 byte record, 24–35% measured retained-plan heap reduction |
| R.3b.1a | [Direct-PC numeric execution](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/3fab5584f4cf554949fe0a6bb6cc66700261d123/tools/benchmarks/runic/r3b1a/REPORT.md), preferred numeric research reference |
| R.3b.1b | [Lazy provenance](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/d1e53aec3435f69ebb7848d7be5ef2a4f851a9db/tools/benchmarks/runic/r3b1b/REPORT.md), correctness-qualified candidate; broad adoption deferred |
| R.3b.2b | [Exact-size compact preparation](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/761897284351a283c6c1485c8c4d4e49dd0a3a50/tools/benchmarks/runic/r3b2b/REPORT.md), preferred direct producer research candidate; not a replacement runtime |
| R.3b.2c | [Admission cost decomposition](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/9ffc83ffee2c74674b93cd4dba3426e1446df4c9/tools/benchmarks/runic/r3b2c/REPORT.md), measurement only |
| R.3c.0 | [Independent computational fact checker](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/3ecade088a2288683f6b22249f233482458a798e/tools/benchmarks/runic/r3c0/REPORT.md), 415 positions and 418 control-flow obligations per domain, 51 rejected adversarial controls |
| CLQ.1a | [Raw cross-language baseline](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/b5b3b183607dbc39a433480f1bd8333cfe6afc2e/tools/benchmarks/clq/clq1a/REPORT.md) |
| CLQ.1b | [Numerically matched exact boundary tests](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/66189d349315afc57c82dc1f3e10a9d15a700790/tools/benchmarks/clq/clq1b/REPORT.md) |
| CLQ.2a | [Bounded governance pilot](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/1235bb39ea0a4064368c6a8fcba83305e3d32147/tools/benchmarks/clq/clq2a/REPORT.md) |
| CLQ.2b | [Sustained governed comparison](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/8d7df0ee2cc78abe49f4e9bd56e363f1429c01ab/tools/benchmarks/clq/clq2b/REPORT.md) |
| CLQ.2c | [Expanded sustained comparison](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/2126f6c5acfdb59ac977d2e05368ef9a7f154c32/tools/benchmarks/clq/clq2c/REPORT.md), 6,157 distinct bounded configurations, Node/C/C++ observed and trace-free variants |

## Comparative qualification (CLQ)

The purpose is to distinguish different computational contracts rather than
claim that a single microbenchmark ranks entire languages:

- **Raw calculation:** same output, legitimate compiler/runtime optimization.
- **Numerical equivalence:** exact numerical domain, intermediate ceilings
  and required numerical refusals.
- **Bounded governed computation:** matching observable logical charges,
  deterministic numbered cancellation observations, failure identity and
  source attribution, mutation commitment and relevant lifetime effects.
- **Complete source admission and fidelity:** further work; the external
  purpose-built comparators do not independently verify arbitrary SIC
  manuscripts or Runic plans.

CLQ.2c prepared 10,000-iteration results (paired median speedup, measured
Linux AMD64 host, Go 1.26.4; no PGO):

| Comparator | Standing against direct-PC Runic on these five workloads |
|---|---|
| Direct Python | Runic 1.61–2.72x faster; 80/80 sustained paired wins |
| Go | Go 6.64–7.51x faster |
| Node.js | Node 7.01–38.72x faster |
| C (GCC/GMP) | C 21.18–113.39x faster |
| C++ (G++/GMP) | C++ 21.35–74.43x faster |

C and C++ share one comparator algorithm; they are separate compiler
toolchain results, not independently designed algorithms. See the
[full report and raw measurements](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/2126f6c5acfdb59ac977d2e05368ef9a7f154c32/tools/benchmarks/clq/clq2c).
No general language superiority follows. Separate campaigns, warm/cold
boundaries and workload shapes cannot be collapsed into one constant
speedup.

## Reproduce the evidence

The research folders contain source-text overlays, scripts, raw timings,
qualification logs and report-specific reproduction instructions. The
overlays operate in scratch checkouts and do not create a production
Runic entry point. For example, on a compatible Linux AMD64 host:

```sh
git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git
cd SIC-lang
git checkout --detach 2126f6c5acfdb59ac977d2e05368ef9a7f154c32
bash tools/benchmarks/clq/clq2c/reproduce.sh /tmp/clq2c-qualification
```

See the [CLQ.2c reproduction README](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/2126f6c5acfdb59ac977d2e05368ef9a7f154c32/tools/benchmarks/clq/clq2c/README.md)
for toolchain requirements and the optional separate timing campaign.
The qualification route checks archived oracle identity and reproduces
exact cutoff outcomes, including omission negative controls. Timing needs
reserved CPU capacity; raw observations are preserved separately so future
hosts can report real variability.

## What remains to be demonstrated

The compact representation is now available in a bounded experimental
opt-in preview. Broad production adoption, native execution, RuneCode
serialization and external-language distillation are not established. The initial range checker proves 1 of 19 arithmetic
positions unconditionally and 11 of 19 under a **hypothetical** bounded
domain. Such domain assumptions do not authorize specialized execution.
Complete proof supply was expensive; further proof economy and authority,
verification efficiency, native architectural design, live asynchronous
cancellation comparisons and realistic multi-domain workloads remain separate
research gates. Physical Android qualification of this specific preview is
recorded in the final disposition; later candidates require their own evidence.

For the underlying vision, consult [Runic architecture](language-design/RUNIC_ARCHITECTURE.md)
and [distillation fidelity](language-design/checkpoint-II/DISTILLATION_FIDELITY.md).

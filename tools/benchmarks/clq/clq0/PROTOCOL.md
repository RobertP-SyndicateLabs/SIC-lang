# CLQ.0 — Comparative Language Qualification

Independent research campaign requested by Creator. No change to SIC-Lang,
Runic, RuneCode or production/main. The goal is a credible external
comparison and a repeatable benchmark tracking future Runic improvements,
not an unqualified superiority ranking or public performance claim.
Preserve all established checkpoints. CLQ is distinct from R.3; do not
combine candidate optimizations to improve a benchmark.

## Baseline references

Optimized canonical (ef70e8da56827e913befd8228362f090f64dc88d),
original Runic/R.2b (1a4ed00170bd39e31318bbae315ce1b9cc082498),
R.2c fixture and independent outcome/charge oracles
(ee68a41bb007e922f5c8f948d5e27cdf640271e4),
numeric Runic R.3b.1 (eb063eb4979d9ceffe436aae1c96a290987dae57),
and isolated R.3b.1a PC provenance (when published, pin exact tree).
The latter candidates remain experimental even if they win. Main
391e294fb69601335d55c3451f3d49e74247a17c stays stable. PGO off in
comparison baseline. Opt-in prior PGO separate, not conflated.
Benchmark them on the same current host under matched boundaries;
never divide old medians from different sessions/CPU by new ones.

## Compare three different contracts, not one misleading leaderboard

1. **Raw computational performance.** Same input values, same algorithm
   and exact expected results, language-idiomatic implementations.
   Small INTEGER cases whose tested values fit signed 64-bit may use
   native integer operations; arbitrary-precision cases require exact
   values, e.g. Python int, JavaScript BigInt, Go math/big, or explicitly
   identified native big-number library. No fixed-width overflow or float
   substitution in exact cases. Native compilation, JIT and legal
   arithmetic optimization are legitimate; report when a compiler reduces
   a loop, rather than deliberately handicapping a competitor. Use
   runtime-varying inputs and independently checked output to prevent dead
   computation. A raw empty nonterminating loop is inappropriate; mark
   unsupported/no comparable raw result rather than timing a hang or
   treating an absent computation as a win.
2. **Numerically/semantically matched computation.** Preserve exact
   mathematical INTEGER domain, signed promotion/demotion, 65,536-bit
   magnitude ceiling on *each* required intermediate, source evaluation
   order where failure differs, no mutation before failed expression.
   External implementation must implement equivalent numerical refusal;
   match cause category and result, not merely final mathematical
   output. The same final small result may conceal an intermediate
   oversized refusal. Include negative, zero, wide, max limit, mixed
   widths and cancellation arithmetic. Native small-int lane only
   qualifies the stated bounded input domain, not universal SIC INTEGER
   semantics. Enforce exact range safely (no UB), and use big library or
   label unavailable rather than wrap/saturate.
3. **Governed computational performance.** Implement and test the
   corresponding source-defined logical charge sites, deterministic
   injected cancellation polls, charge/cancellation precedence, exact
   source-position/diagnostic identity mapping, fresh local lifetimes,
   evaluate-before-commit and last committed state on refusal. Use
   canonical source fingerprints as behavioral reference with separate
   independent expected result/charge oracles. Test every bounded
   resource/cancellation prefix on small fixtures, including terminating
   false and empty body, early return and caller capture if supported.
   Measure the additional execution cost. A language implementation with
   manually instrumented operations but no independently verified
   source-bound representation is a **partial governed comparator**,
   not full equivalent authority/fidelity. Do not assert equivalence
   merely from matching outputs and counts. Full fidelity lane requires
   independently verified source-to-plan/target correspondence,
   structural/cycle and admission, resource/lifetime/publication behavior,
   or an explicit unsupported guarantee. Conventional compiler/static
   analysis gains should be reported at their actual boundary, not
   charged a fabricated per-invocation verification requirement.

Compare SIC's complete governed cost even against raw competitors as an
honest lower-bound comparison, but label asymmetry. No claim of
language-wide superiority, memory safety, or formal proof from results on
seven small INTEGER workload shapes. Distinguish already implemented
features from proposed native lowering, specialization and other future
targets (not included).

## Frozen first workloads (R.2c source plus edge variants)

Use exact same named WORK source, mathematical inputs and independently
computed expected results on all eligible languages. Reuse existing
r2cCells/canonical obligations and source-span traces as reference.
Report logical charged steps and actual outer/inner body counts:

| Shape | Semantics | Independent expected result |
|---|---|---|
| counter | i=0, while i<b, i=i+1 | b for b >=0 |
| accumulation | i=0, sum=a; sum+=i, i++ | a + n(n-1)/2 |
| conditional | sum=0; i<a adds i, else subtracts i; i++ | piecewise sum, a=n/2 |
| fresh locals | local=i+a; local+=1; sum+=local; i++ | a + n*a+n+n(n-1)/2 |
| nested | j=0..2; if j<2 add i+j, else subtract i*j | a + n; 3n inner bodies |
| wide INTEGER | x=a=2^1024; x+=i+1, i++ | a + n(n+1)/2 |
| empty refusal | while a<b, empty body; budget bounded | exact C1-R001/018 prefix and prior value, not raw output |

Pinned source check: a=2 except conditional a=floor(n/2), wide a=2^1024, empty a=0,b=1; b=n otherwise. Logical expected steps respectively counter 10+8n, accumulation 12+12n, conditional 12+16n, local 12+20n, nested 12+75n, wide 12+14n, empty budget/steps 2+4n. Empty true guard refuses before next charge. Recheck exact source positions and poll trace from the canonical harness; these counts alone do not certify governed equivalence. Include
0,1,10,100,512,1,000,10,000 iterations; selected crossover between
10–512 and a higher size only if within logical allowance and not a
different algorithm. Warm-up must not be a substitute for cold startup.
Boundary correctness tests separate from full timed matrix. Raw/native
optimized code may simplify known formulas; provide independent
source-equivalent loop specimen and disclose simplification if present.

## Toolchain ladder

First pass: Python (CPython), JavaScript (Node/V8), Go (pinned Go 1.26.4),
C (GCC), C++ (G++). Available local executables verified at CLQ.0;
record actual versions, flags (including release/optimized mode), integer
libraries and processes at CLQ.1. Java launcher found but javac not in
PATH; Ruby, PHP, .NET, rustc, gnatmake, ghc, Lua and Julia executables
not found in this initial environment. This is a tool-availability
observation, not language infeasibility. Add languages in transparent
stages when toolchains can be installed/verified from official sources;
don't download unverified binaries or silently substitute language
implementations. Consider JVM/.NET/Julia JIT warm-up, Rust/C/C++/Go
optimized native, dynamic Ruby/PHP/Lua, Ada/SPARK and Haskell for
dependability/exact semantics, with explicit supported boundaries and
equivalent library use. Prior historical 512-row external benchmarks
were on different workload/system boundaries; retain only as historical
context, not a source of combined ratios.

## Measurement procedure (preregister before CLQ.1)

- Pin exact source revisions, language/compiler versions, build commands,
  integer libraries, CPU architecture, affinity, core/thermal/environment
  and workload variants. Native Linux AMD64 first, physical Fold ARM64
  separately if authorized/available. No concurrent timing or background
  compilation; same allowed CPU and independently scheduled replication.
- **Prepared/warm**: already loaded/compiled/verified function, repeated
  runtime inputs, independent expected-result check outside or identically
  included in all lanes. Use calibrated repeat count and elapsed batch
  cost rather than timer on nanosecond kernel alone; no mixing language
  dispatch across process boundaries. Native compiler optimizations on,
  JIT warm-up and tier behavior recorded. If benchmark harness differs
  across languages, measure matched harness overhead/no-op, don't
  subtract noise mechanically; don't mislabel inability to compare.
- **Fresh in-process**: CHECK/lower/verify/prepare/execute for SIC; report
  what a conventional language actually does when source is entered or
  function invoked. Distinguish precompiled native function vs interpreter
  parsing/compilation and JIT costs. Separate amortized preparation and
  execution, don't charge C/Go build to every invocation or omit SIC
  preparation from fresh lane. If full admission is not comparable, report
  separately without implying one performed equivalent checks.
- **Fresh OS process**: identical input arguments/read and small output,
  process launch/import/JIT/initialization included for every language;
  include native binaries, not repeated compilation. Record build cost
  separately. Run no-op control and distinguish startup from computation.
- Measure latency/throughput, allocated bytes and events when reliably
  available, peak/retained memory by consistent measurement boundary
  (RSS and retained heap are not interchangeable), startup, admission,
  source complexity and correctness. No inference about energy without
  measurement. No language-wide ranking on one metric.
- Mandatory exact same reference-v-reference noise controls for each
  important boundary. All compared labels run in balanced order, at least
  two independent sessions, longer preselected replication for marginal
  gains. Rotate/reverse or Latin square for multiple lanes. Discard
  designated warmups, preserve all raw records and failures. Report paired
  median, session medians, order splits, variability, wins and uncertainty.
  An apparent 2% benefit is credible only if repeatable beyond placebo.
- Reject invalid/different results or unqualified guarantees before timed
  comparisons. Report negative, neutral and unsupported results, not
  selected wins. A candidate with a meaningful performance advantage
  and missing guarantee remains labeled lower-contract. Do not conflate
  source readability with human comprehension without independent
  cold-reader testing.

## Staged delivery

CLQ.1a: small raw and numerically matched exact workloads across first
available toolchains, one explicit same-host baseline table. CLQ.1b:
separate startup/admission and wide-domain coverage, promotion/refusals;
where applicable exact wide libraries. CLQ.2: governed fixture
comparators, independent prefix and state oracle, transparently scoped
which source-level contracts are actually implemented. CLQ.3: broaden
toolchains and workload domains (JSON/policy, services, concurrency only
as Runic coverage permits), replicate on physical Fold. Each isolated
measurement package pinned and reviewed; no evaluator changes or main
merge. User asked to compare soon; first actual CLQ baseline is the next
separate work item, not a claim that data have already been collected.

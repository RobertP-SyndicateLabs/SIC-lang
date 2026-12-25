# CLQ.1a — First actual comparative language baseline

**Disposition: baseline measured; no language-wide superiority established.**
R.3b.1a remains an experimental research candidate and the optimized
canonical and original Runic references are preserved. No production
changes or main merge.

Measured on the same Linux AMD64 AMD EPYC 9V74 host, sequentially pinned
to CPUs 0 and 8, Go 1.26.4 PGO disabled; Python 3.12.16, Node 24.24.0
(V8), GCC/G++ 14.2.0, GMP 6.3.0. See ENVIRONMENT.txt, METHODOLOGY.md,
QUALIFICATION.md and reproduce.sh for exact scope, sources and procedure.

## What the first comparison actually says

- The full-governance SIC PC evaluator is still substantially faster than
  optimized canonical SIC on the established bounded workloads. At
  10,000 outer iterations in the nested WORK, fresh PC Runic includes
  full admission and is 5.62x faster on median paired observations.
- Against raw, preloaded conventional implementations there is still a
  substantial computational gap. Python's raw warm execution wins all
  six 10k shapes; its median paired advantage is 6.54–9.89x. Node and Go
  have much larger advantages on small native-width arithmetic. This is
  a real performance result, not an equivalent-governance comparison.
- GCC/G++ reduce the counter and nested workload to a constant-time
  result (see native-asm.txt). Their tiny measured values include a
  validated invocation/check; they are not a per-iteration execution
  rate. This is permitted for a raw result-only contract but not a
  substitute for SIC's mandatory charge and lifetime checkpoints.
- The pilot OS process experiment is encouraging for short-lived work:
  two nested512 calls in the PC test harness took 8.10 ms including
  launch, while Python took 13.91 ms and Node 73.69 ms. The harness
  also prepares reference lanes before these two calls; this is an
  exploratory process-boundary result, not a production CLI comparison
  or a like-for-like source admission claim. Native C/C++/Go are faster.
- The initial targeted positive-wide ceiling confirmation appeared to
  favor PC Runic over Node by 1.086x and 1.097x. Further source review
  found the JavaScript comparator recomputed the negation of its
  65,536-bit limit on each check. Hoisting that immutable negative limit
  is semantically identical and avoids unnecessary work. A separate
  corrected comparison follows below. The initial result is retained
  as a methodological finding, not evidence of superiority. Corrected
  Node is 7.48x and 7.60x faster than PC respectively at 512 and 10k;
  Python is 4.39x and 4.04x faster. All five corrected external
  implementations won 14/14 in both sampled sizes under this scoped
  numerical contract.
- The positive-wide ceiling experiment is an important first step toward
  matched numeric obligations. It checks both addition intermediates,
  but not a general externally qualified INTEGER domain. No external
  comparator performs SIC's full live authority, diagnostic provenance,
  cancellation, logical accounting, fidelity verification or restoration.
- These data show where to direct Runic research: keep the strength in
  fidelity and governance while decreasing recurring dispatch, exact
  arithmetic and accounting overhead. A properly designed CLQ.2
  comparison must demonstrate equivalent charge/poll/refusal/commit
  behavior, not merely add an artificial delay to another language.
  For pure native performance, future verified specialization/native
  targets may matter, but no speedup from those is assumed.

The rounds are intentionally distinguished: pilot generic name dispatch,
primary per-shape functions, then targeted positive-wide ceiling
confirmation and its corrected comparator rerun. Preserve raw observations including warmups, contrary
results and identical-code placebo. Small speed differences are not
qualified by this short-batch dataset; the large raw differences are
clear. All samples checked complete values, including mandatory exact
step count and restoration in SIC. None failed.

The primary matrix has 1500 raw / 1200 retained samples, pilot 2400 /
1920, targeted confirmation 224 / 196 and corrected ceiling confirmation
224 / 196; total 4348 raw / 3512 retained.
This is a same-host baseline for the experimental bounded INTEGER
subset only. Full policy/JSON, native Fold qualification and full
governed comparators remain outstanding.

The following tables are emitted by report_tables.py from the raw CSV
records. Ratios are paired unless explicitly noted; numeric medians
are rounded, exact rows and session splits are in the summary CSVs.
## Primary prepared results, median microseconds per validated call

### n=512 (alternating n and n+1)
|WORK|canonical|original|numeric|pc|python|node|go|c|cpp|
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|counter|372.8931|113.2149|106.6753|101.4692|10.0798|0.1640|0.1758|0.0018|0.0019|
|accum|575.0062|168.6488|153.5219|159.3715|17.2727|0.1718|0.1722|0.1425|0.1429|
|conditional|924.8148|235.1617|215.0510|206.4276|23.1251|0.2915|0.3448|0.1452|0.1462|
|local|1208.4059|306.2962|289.1279|259.3736|29.4653|0.1970|0.3157|0.0881|0.0885|
|nested|5393.1155|1091.8317|1075.3039|959.1739|87.4229|0.4720|1.1646|0.0018|0.0017|
|wide|794.8842|350.1891|344.8771|323.7281|53.6730|42.8156|13.3862|3.7213|3.8164|

### n=10000 (alternating n and n+1)
|WORK|canonical|original|numeric|pc|python|node|go|c|cpp|
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|counter|6540.3455|2382.5628|1921.4808|2105.6321|222.1848|4.4907|3.4087|0.0018|0.0019|
|accum|10764.1650|3313.4293|3179.1582|2766.2219|399.4425|6.8350|3.2291|3.1055|3.1384|
|conditional|18824.7610|4683.6545|3976.4359|3945.8411|466.8315|12.3876|6.1786|3.0692|3.0596|
|local|22341.6075|5413.9565|5414.3645|4844.1493|688.7664|8.7395|6.2336|1.6588|1.6472|
|nested|102763.0760|21242.7145|19405.2340|18387.1230|2021.3518|40.8265|24.2236|0.0017|0.0019|
|wide|15619.3180|6433.7662|6082.8652|6283.1767|922.2962|792.2446|264.7848|73.4160|73.7760|

## Primary paired ratios at n=10000
Raw external speedup over governed prepared PC Runic; >1 favors the external implementation. No equivalent-governance claim.
|WORK|Python|Node|Go|C|C++|PC vs canonical|
|---|---:|---:|---:|---:|---:|---:|
|counter|9.89|469.96|631.05|1250123.83|1063283.70|3.38|
|accum|7.19|448.50|859.74|922.61|935.86|3.74|
|conditional|8.58|315.06|638.75|1314.38|1278.09|4.66|
|local|7.00|562.13|794.98|3022.86|2965.16|4.54|
|nested|9.05|436.82|758.06|11086146.62|9524786.27|5.52|
|wide|6.54|8.09|22.04|84.43|81.60|2.58|

## Positive wide, ceiling checked; median microseconds
|n|Python|Node|Go|C|C++|
|---|---:|---:|---:|---:|---:|
|512|69.906|359.299|14.339|6.542|6.660|
|10000|1603.775|6751.239|294.829|139.057|134.210|

## Pilot complete fresh SIC admission, median milliseconds
|WORK (10k)|canonical|original|numeric|PC|paired canonical/PC|
|---|---:|---:|---:|---:|---:|
|counter|7.666|2.425|2.354|2.373|3.34|
|accum|12.076|3.759|3.617|3.229|3.94|
|conditional|20.042|4.872|4.581|4.224|4.55|
|local|22.408|5.723|5.533|5.231|4.17|
|nested|99.554|25.500|20.577|18.565|5.62|
|wide|15.184|6.775|6.416|5.989|2.66|

## Pilot OS process, median milliseconds per process (two validated invocations)
|WORK|canonical|original|numeric|pc|python|node|go|c|cpp|
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|counter 0|4.664|5.121|5.271|5.356|13.914|78.343|2.503|2.154|2.239|
|nested 512|17.603|8.635|7.957|8.097|13.913|73.685|2.461|2.015|2.162|

## Placebo
primary identical PC labels, cell median paired ratios 0.939–1.094, median 1.004.
pilot identical PC labels, cell median paired ratios 0.907–1.045, median 1.004.

## Targeted positive-wide ceiling confirmation, median microseconds
|n|PC SIC|PC placebo|Python|Node|Go|C|C++|
|---|---:|---:|---:|---:|---:|---:|---:|
|512|332.397|320.384|70.583|349.606|14.954|6.520|6.530|
|10000|6129.684|6161.063|1577.899|6892.103|311.227|127.648|130.570|

Paired external/PC ratios >1 favor PC (14 retained pairs).
- 512 pc-placebo: 0.967x; session medians 1.027, 0.928; PC wins 5/14; range 0.797–1.259.
- 512 python: 0.215x; session medians 0.232, 0.208; PC wins 0/14; range 0.170–0.256.
- 512 node: 1.086x; session medians 1.089, 1.082; PC wins 10/14; range 0.853–1.962.
- 512 go: 0.044x; session medians 0.045, 0.043; PC wins 0/14; range 0.040–0.082.
- 512 c: 0.020x; session medians 0.020, 0.020; PC wins 0/14; range 0.016–0.024.
- 512 cpp: 0.020x; session medians 0.021, 0.020; PC wins 0/14; range 0.015–0.030.
- 10000 pc-placebo: 0.944x; session medians 0.942, 0.945; PC wins 4/14; range 0.464–3.253.
- 10000 python: 0.254x; session medians 0.236, 0.255; PC wins 0/14; range 0.103–0.423.
- 10000 node: 1.097x; session medians 1.060, 1.240; PC wins 11/14; range 0.441–1.467.
- 10000 go: 0.048x; session medians 0.047, 0.057; PC wins 0/14; range 0.021–0.075.
- 10000 c: 0.021x; session medians 0.020, 0.022; PC wins 0/14; range 0.009–0.030.
- 10000 cpp: 0.020x; session medians 0.020, 0.021; PC wins 0/14; range 0.009–0.128.

## Corrected positive-wide ceiling confirmation, median microseconds
|n|PC SIC|PC placebo|Python|Node (hoisted)|Go|C|C++|
|---|---:|---:|---:|---:|---:|---:|---:|
|512|330.307|311.366|72.788|43.708|15.225|6.344|6.538|
|10000|6137.660|6149.634|1479.156|816.419|280.501|126.090|139.864|

Paired PC/external ratios >1 favor external (14 retained pairs).
- 512 pc-placebo: 1.051x; session medians 1.050, 1.052; PC wins 4/14; range 0.891–1.485.
- 512 python: 4.394x; session medians 4.209, 4.406; PC wins 0/14; range 3.839–5.143.
- 512 node: 7.484x; session medians 7.399, 7.569; PC wins 0/14; range 4.246–9.186.
- 512 go: 21.463x; session medians 20.672, 21.903; PC wins 0/14; range 16.088–27.135.
- 512 c: 51.971x; session medians 53.074, 51.635; PC wins 0/14; range 35.847–63.602.
- 512 cpp: 50.953x; session medians 53.476, 48.998; PC wins 0/14; range 37.334–61.937.
- 10000 pc-placebo: 1.024x; session medians 1.058, 0.978; PC wins 6/14; range 0.895–3.400.
- 10000 python: 4.035x; session medians 3.951, 4.095; PC wins 0/14; range 2.778–17.679.
- 10000 node: 7.603x; session medians 7.048, 7.610; PC wins 0/14; range 5.756–23.012.
- 10000 go: 21.731x; session medians 21.338, 21.971; PC wins 0/14; range 19.044–102.944.
- 10000 c: 50.138x; session medians 47.948, 51.646; PC wins 0/14; range 41.665–200.335.
- 10000 cpp: 43.378x; session medians 42.450, 43.590; PC wins 0/14; range 33.082–202.561.

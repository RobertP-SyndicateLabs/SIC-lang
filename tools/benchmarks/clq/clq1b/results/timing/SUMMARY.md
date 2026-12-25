Raw rows: 720; retained: 648. Positive nonzero timings, unique keys verified.

Median of measured lane observations (ns/call), followed by paired external-over-PC speedup (PC latency / comparator latency) and PC wins. Ratios above 1 favor the comparator. The PC placebo is the identical evaluator under a second label.

|Group|Lane|Median ns/call|Paired external/PC speedup|Session 1|Session 2|PC wins|
|---|---|---:|---:|---:|---:|---:|
|signed-transition|canonical|3,116.5|0.627×|0.651×|0.608×|17/18|
|signed-transition|original|2,410.0|0.849×|0.844×|0.855×|13/18|
|signed-transition|pc|2,032.3|1.000×|1.000×|1.000×|0/18|
|signed-transition|pc-placebo|2,110.0|0.974×|0.960×|0.977×|12/18|
|signed-transition|python|328.3|5.967×|5.900×|6.034×|0/18|
|signed-transition|node|65.1|28.682×|32.184×|27.606×|0/18|
|signed-transition|go|146.4|13.424×|14.548×|12.988×|0/18|
|signed-transition|c|81.3|26.298×|25.902×|26.936×|0/18|
|signed-transition|cpp|66.5|27.823×|30.801×|26.871×|0/18|
|wide|canonical|3,015.9|0.632×|0.584×|0.656×|16/18|
|wide|original|2,136.1|0.898×|0.970×|0.837×|12/18|
|wide|pc|1,913.2|1.000×|1.000×|1.000×|0/18|
|wide|pc-placebo|1,920.1|0.924×|1.143×|0.885×|11/18|
|wide|python|403.4|4.703×|4.394×|4.786×|0/18|
|wide|node|101.6|19.500×|20.889×|18.798×|0/18|
|wide|go|209.8|9.537×|9.566×|9.508×|0/18|
|wide|c|82.7|22.670×|22.906×|22.208×|0/18|
|wide|cpp|85.0|22.973×|23.740×|22.766×|0/18|
|limit-success|canonical|7,356.5|0.850×|0.726×|0.925×|13/18|
|limit-success|original|6,205.9|1.018×|1.008×|1.029×|8/18|
|limit-success|pc|6,173.2|1.000×|1.000×|1.000×|0/18|
|limit-success|pc-placebo|5,333.9|1.105×|1.213×|1.071×|7/18|
|limit-success|python|5,765.6|1.055×|1.086×|1.032×|6/18|
|limit-success|node|3,048.0|1.961×|2.080×|1.926×|0/18|
|limit-success|go|2,217.8|2.546×|2.514×|2.569×|0/18|
|limit-success|c|1,351.8|4.259×|4.707×|3.972×|0/18|
|limit-success|cpp|1,355.0|4.370×|3.571×|4.473×|0/18|
|intermediate-refusal|canonical|6,140.9|0.675×|0.678×|0.590×|16/18|
|intermediate-refusal|original|3,598.6|1.033×|1.021×|1.041×|7/18|
|intermediate-refusal|pc|3,611.1|1.000×|1.000×|1.000×|0/18|
|intermediate-refusal|pc-placebo|3,713.2|1.016×|1.004×|1.060×|7/18|
|intermediate-refusal|python|3,157.9|1.095×|1.019×|1.164×|6/18|
|intermediate-refusal|node|5,386.9|0.671×|0.659×|0.676×|16/18|
|intermediate-refusal|go|2,433.6|1.586×|1.565×|1.607×|1/18|
|intermediate-refusal|c|1,542.0|2.375×|2.243×|2.450×|2/18|
|intermediate-refusal|cpp|1,575.9|2.442×|2.436×|2.460×|0/18|

Raw rows: 168; retained: 144. Positive nonzero timings, unique keys verified.

Median of measured lane observations (ns/call), followed by paired external-over-PC speedup (PC latency / comparator latency) and PC wins. Ratios above 1 favor the comparator. The PC placebo is the identical evaluator under a second label.

|Group|Lane|Median ns/call|Paired external/PC speedup|Session 1|Session 2|PC wins|
|---|---|---:|---:|---:|---:|---:|
|limit-success|pc|4,956.5|1.000×|1.000×|1.000×|0/12|
|limit-success|pc-placebo|4,918.1|1.054×|1.059×|1.029×|5/12|
|limit-success|python|5,645.2|0.833×|0.862×|0.790×|9/12|
|limit-success|python-status|5,469.7|0.887×|0.875×|0.897×|9/12|
|limit-success|node|3,062.6|1.686×|1.667×|1.686×|0/12|
|limit-success|node-status|3,046.0|1.668×|1.564×|1.779×|1/12|
|intermediate-refusal|pc|3,954.4|1.000×|1.000×|1.000×|0/12|
|intermediate-refusal|pc-placebo|4,157.8|1.026×|0.902×|1.049×|5/12|
|intermediate-refusal|python|3,786.7|1.090×|1.009×|1.150×|5/12|
|intermediate-refusal|python-status|3,104.8|1.251×|1.251×|1.409×|2/12|
|intermediate-refusal|node|6,338.4|0.654×|0.655×|0.654×|9/12|
|intermediate-refusal|node-status|1,821.8|2.136×|2.219×|1.988×|0/12|

## noise
- PC → lazy fresh=false: median cell 0.970x; min/max 0.952–0.998; 19/48 paired wins; 0/4 both session medians favorable
- PC → lazy fresh=true: median cell 0.994x; min/max 0.962–1.074; 24/48 paired wins; 1/4 both session medians favorable
- original → lazy fresh=false: median cell 1.001x; min/max 0.980–1.032; 24/48 paired wins; 2/4 both session medians favorable
- original → lazy fresh=true: median cell 1.007x; min/max 0.884–1.076; 24/48 paired wins; 1/4 both session medians favorable
## matrix
- PC → lazy fresh=false: median cell 1.078x; min/max 0.967–1.180; 251/348 paired wins; 21/29 both session medians favorable
- PC → lazy fresh=true: median cell 1.041x; min/max 0.875–1.158; 211/348 paired wins; 14/29 both session medians favorable
- original → lazy fresh=false: median cell 1.213x; min/max 0.991–1.453; 292/348 paired wins; 25/29 both session medians favorable
- original → lazy fresh=true: median cell 1.084x; min/max 0.882–1.280; 217/348 paired wins; 17/29 both session medians favorable
|workload|n|boundary|PC ms|lazy ms|paired ratio|wins|session 1 / 2|
|---|---:|---|---:|---:|---:|---:|---:|
|counter|512|prepared|0.1050|0.0914|1.122|12/12|1.309/1.105|
|counter|512|fresh|0.2128|0.1971|1.060|9/12|1.054/1.060|
|counter|10000|prepared|2.1401|2.0718|1.119|8/12|1.277/1.027|
|counter|10000|fresh|2.2125|2.0726|1.049|9/12|1.066/1.049|
|accum|512|prepared|0.1886|0.1648|1.116|10/12|1.116/1.183|
|accum|512|fresh|0.3442|0.3236|0.981|5/12|0.981/1.014|
|accum|10000|prepared|3.1066|2.7627|1.155|11/12|1.125/1.227|
|accum|10000|fresh|3.4796|2.8733|1.158|11/12|1.158/1.187|
|conditional|512|prepared|0.2094|0.1870|1.115|12/12|1.115/1.132|
|conditional|512|fresh|0.3803|0.4160|1.019|9/12|1.014/1.064|
|conditional|10000|prepared|4.3556|4.0227|1.075|10/12|1.039/1.151|
|conditional|10000|fresh|4.4961|4.1786|1.065|11/12|1.044/1.090|
|local|512|prepared|0.3251|0.2743|1.081|10/12|1.070/1.159|
|local|512|fresh|0.5108|0.4942|1.054|10/12|1.054/1.040|
|local|10000|prepared|6.0436|5.6095|1.083|10/12|1.062/1.098|
|local|10000|fresh|6.8307|6.6688|1.026|7/12|0.965/1.122|
|nested|512|prepared|1.0597|0.9778|1.111|9/12|1.107/1.111|
|nested|512|fresh|1.4149|1.3506|1.057|8/12|1.057/1.069|
|nested|10000|prepared|22.3163|19.6109|1.180|9/12|1.216/1.074|
|nested|10000|fresh|24.6103|26.5433|0.939|5/12|0.897/0.976|
|wide|512|prepared|0.3280|0.3157|1.010|6/12|1.036/0.964|
|wide|512|fresh|0.4565|0.4503|1.052|8/12|1.252/0.995|
|wide|10000|prepared|6.3203|6.0726|1.033|6/12|0.979/1.117|
|wide|10000|fresh|6.4727|6.4284|1.021|7/12|1.041/0.976|
|empty-refusal|512|prepared|0.0611|0.0610|0.967|4/12|0.957/1.035|
|empty-refusal|512|fresh|0.1568|0.1665|0.929|3/12|0.852/0.986|
|empty-refusal|10000|prepared|1.0274|0.9126|1.059|9/12|0.992/1.059|
|empty-refusal|10000|fresh|1.1837|1.1122|1.072|7/12|1.082/1.031|
## focus
- PC → lazy fresh=false: median cell 1.062x; min/max 0.992–1.176; 85/120 paired wins; 6/10 both session medians favorable
- PC → lazy fresh=true: median cell 1.034x; min/max 0.974–1.083; 73/120 paired wins; 5/10 both session medians favorable
- original → lazy fresh=false: median cell 1.247x; min/max 1.130–1.297; 102/120 paired wins; 10/10 both session medians favorable
- original → lazy fresh=true: median cell 1.153x; min/max 1.009–1.215; 92/120 paired wins; 7/10 both session medians favorable
|workload|n|boundary|PC ms|lazy ms|paired ratio|wins|session 1 / 2|
|---|---:|---|---:|---:|---:|---:|---:|
|counter|512|prepared|0.1124|0.1004|1.176|12/12|1.183/1.171|
|counter|512|fresh|0.2538|0.2316|1.031|7/12|0.906/1.107|
|counter|10000|prepared|2.0705|1.8644|1.104|12/12|1.112/1.092|
|counter|10000|fresh|2.3032|2.0519|1.079|9/12|1.125/1.058|
|nested|512|prepared|1.3674|1.0305|1.159|10/12|1.103/1.159|
|nested|512|fresh|1.7026|1.4491|1.046|8/12|1.067/1.028|
|nested|10000|prepared|21.2778|18.8214|1.057|7/12|1.165/0.973|
|nested|10000|fresh|22.4536|21.5270|1.030|8/12|1.042/1.030|
|wide|512|prepared|0.3776|0.3701|1.027|6/12|1.038/0.960|
|wide|512|fresh|0.6371|0.6331|0.974|5/12|1.481/0.922|
|wide|10000|prepared|7.2566|7.2550|1.040|7/12|0.986/1.049|
|wide|10000|fresh|8.0031|7.8088|1.011|7/12|1.211/0.954|
|local|512|prepared|0.3839|0.3320|1.068|7/12|1.248/1.005|
|local|512|fresh|0.5663|0.5653|1.037|7/12|1.015/1.037|
|local|10000|prepared|5.6858|5.2060|1.070|9/12|1.116/1.006|
|local|10000|fresh|6.3731|5.8839|1.083|9/12|1.166/1.066|
|empty-refusal|10000|prepared|1.1544|1.0761|1.039|9/12|1.009/1.098|
|empty-refusal|10000|fresh|1.1799|1.1697|1.002|6/12|1.020/0.947|
|local|0|prepared|0.0019|0.0019|0.992|6/12|0.992/1.024|
|local|0|fresh|0.2059|0.1994|1.039|7/12|1.061/0.979|
## Crossover, fresh canonical versus lazy
- counter 0: 0.247x; 0/16 pairs; sessions 0.240/0.249
- counter 25: 0.480x; 0/16 pairs; sessions 0.507/0.457
- counter 100: 0.957x; 3/16 pairs; sessions 0.957/0.935
- counter 200: 1.317x; 13/16 pairs; sessions 1.357/1.246
- counter 300: 1.553x; 15/16 pairs; sessions 1.515/1.578
- counter 512: 2.070x; 16/16 pairs; sessions 2.046/2.138
- counter 10000: 3.976x; 16/16 pairs; sessions 3.717/4.091
- nested 0: 0.210x; 1/16 pairs; sessions 0.242/0.178
- nested 25: 1.140x; 12/16 pairs; sessions 1.153/1.110
- nested 100: 2.538x; 16/16 pairs; sessions 2.619/2.490
- nested 200: 3.432x; 16/16 pairs; sessions 3.413/3.483
- nested 300: 4.209x; 16/16 pairs; sessions 3.969/4.565
- nested 512: 4.454x; 16/16 pairs; sessions 4.463/4.297
- nested 10000: 6.537x; 16/16 pairs; sessions 6.794/6.246

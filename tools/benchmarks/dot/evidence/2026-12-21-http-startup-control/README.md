# HTTP dependency startup control (not a runnable distribution)

## Decision

Do not change the default build or split SIC into two user-facing
commands on this evidence. The scratch control intentionally has no
HTTP service, and is not a production candidate. It answers how much
startup the HTTP dependency adds on this machine, before any cost to
load an alternate backend is included.

Both control and baseline are built from `e406774c181df445fed404912ebd3a7234ce2173`,
tree `81147565db337ba733c5fa1e9f771db7286f839c`, using Go 1.26.4,
Linux AMD64, AMD EPYC 9V74, PGO off. In the scratch control only,
11 import sites resolve to a local shim. Header-key normalization
delegates to the same standard-library implementation; HTTP service
entry points trap. The control still links net, but no longer links
net/http or crypto/tls. The dependency count falls from 194 to 92
and executable size from 10.53 MB to 5.98 MB (~43%).

## Fresh process results

The first two passes used separate per-CPU sample orders, three logical CPUs per
pass, 41 measured paired blocks per CPU. Fixed GOMAXPROCS=1 and
inherited process affinity. Every timed execution checks exit code,
stdout and stderr. The OS page cache was not flushed.

| Workload | Primary paired change | Repeat paired change |
| --- | ---: | ---: |
| No arguments (no manuscript) | -4.78% [-11.27%, -2.58%] | -6.82% [-14.46%, -0.09%] |
| Launch + print | -11.02% [-17.78%, -3.13%] | -7.42% [-14.40%, +1.70%] |
| 512-row policy | -3.50% [-7.47%, +1.12%] | -2.70% [-5.74%, +3.61%] |

Paired estimates are medians of session medians, not ratios of lane
medians. Intervals resample blocks within the three fixed sessions;
they are not estimates across hosts. No-argument startup improved in
both passes, although the second interval only narrowly clears zero.
Launch and print favored the control in all six session medians, but
only one pass was conclusive. No reliable improvement was established
for the representative policy. Removing HTTP is not equivalent to
eliminating the general process startup cost.

The scratch control matched 56 exact CLI comparisons and all eight
H.71 pairs (the output-drift marker is a negative control). A valid
ALTAR manuscript traps without publishing output. Only the unchanged,
full-capability baseline ran the live H.7 SIGINT and rebind check.
These tests do not qualify an HTTP-disabled runtime for users.

## Reproduce

Run on Linux AMD64 with Go 1.26.4 and Python 3. Supply two groups of
three available logical CPUs. This creates private scratch copies
and binaries, changes neither checked-in production source nor the
default build, and activates a loopback test server only in the
unchanged baseline during the H.7 check.

```sh
bash tools/benchmarks/dot/evidence/2026-12-21-http-startup-control/reproduce.sh 1 3 7 2 4 6
```

The next candidate for meaningful policy gains is still the executor:
the previous stage timing put roughly 6.2 ms there, versus 0.35 ms
validating. Measure a different workload if optimizing for tiny
single-shot scripts rather than recommending a server refactor from
no-argument startup.

## Clean-export replay

The reproducer ran two more passes from fresh source exports with the
same two CPU groups. It repeated all parity checks and the service
trap. No-argument changes were -1.01% and -8.39%, both inconclusive.
Launch/print changes were -6.41% (inconclusive) and -10.70%
([-16.30%, -1.51%]). Policy changes were -0.90% and +3.10%, both
inconclusive. Across all four passes the small-script signal is
promising, but the policy result supports leaving the full runtime
as-is. This is a repeat on the same host, not a claim about Android.

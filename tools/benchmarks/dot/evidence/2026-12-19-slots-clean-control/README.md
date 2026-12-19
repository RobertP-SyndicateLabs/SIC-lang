# Compact loop-local slots versus the clean runtime

The [previous same-binary trial](../2026-12-19-loop-local-slots/README.md)
isolated the six-slot selector but used a shared storage layout that
differed from maintained Go source. This test adds a second binary built
from clean runtime files, holding the benchmark harness and Go version
fixed.

| Lane | Maintained code | What it isolates |
|---|---|---|
| Clean | Unchanged runtime source at `265d5f3`, benchmark test files only | Production-source comparator |
| Layout-only | Scratch overlay, six-slot selector off | Shared layout plus any separate-binary/code-placement difference |
| Six-slots | Same scratch binary, selector on | What the selector adds, independently of binary layout when compared against layout-only |

The clean comparison measures the net candidate effect on these builds.
It does not identify exactly how much of the difference came from Go
code layout versus the changed storage representation. Only the
within-overlay pair controls binary layout. No maintained runtime,
main-branch, or Runic changes.

The WORK-heavy guardrail takes one typed integer argument per call and
captures its result inside a loop. Both the ordinary one-argument
invocation and the original capture-loop frame are eligible for the
historical two-slot storage, exercising a hot path affected by the
layout change even where six-slot selection stays off. The checksum
is a separate control. The full 512-row JSON payload stays fixed for
all policy allowances, including early refusal.

## Reproduce

Go 1.26.4, Python 3.12, Linux AMD64 and a free logical CPU:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-slots-clean-control/reproduce.sh
```

The runner verifies the pinned tree and uses disposable checkouts.
Each lane verifies required values/refusals. The checked-manuscript
fingerprint compares 200 budget and cancellation combinations across
the same ten fixtures, including output, exact diagnostic text,
charged steps, and poll count. That is an additional observable
comparison, not a replacement for the prior scratch tests on
protection markers, provenance, and storage spills. The benchmark
uses 11 randomized screening blocks; 19 further blocks focus on
512-row success and 25k typed WORK calls. Each sample is at least
75 ms, taken in a single process and one logical CPU with live
cancellable contexts. Allocation figures are traffic, not peak RSS.

## Behavioral result

The maintained runtime files in the clean build matched the checked-out
source byte for byte. The three [fingerprints](results/fingerprints.txt)
also matched byte for byte (200 vectors). The benchmark setups separately
check exact WORK output against the closed-form sum. There was no
observed behavioral drift on these cases. This is Linux evidence only;
there is no native Fold run or new cross-language comparison.

## Performance result and decision

| Workload | Six-slots vs. clean, paired confirmation | Allocation traffic vs. clean |
|---|---|---|
| 512-row capacity policy | **-3.05%** time, 13/19 wins; interval -5.79% to +0.36% | **1,024 fewer allocations** (9,735 to 8,711) and 49,570 fewer allocated bytes per execution (3.63%) |
| 25k typed WORK calls | +0.36% time, 8/19 wins; interval -1.88% to +1.94% | Same allocation count, **800,016 more allocated bytes** per execution (3.91%) |

The capacity timing no longer establishes a win against the clean runtime.
The earlier same-binary allocation-count improvement does survive. The
WORK allocation-byte increase was present in both layout-only and
six-slots, despite the six-slot selector not activating for that workload.
The governed screening case also allocated about 8% more bytes against
clean. Short cases did not establish a timing win or loss. See the
[screening](results/timing.txt), [confirmation](results/confirm.txt), and
[raw confirmation blocks](results/clean-confirm.csv).

Do not promote the shared-layout candidate. Keep the six-slot idea as
evidence that the costly per-row allocations are avoidable. A follow-up
should preserve the size of the existing two-slot and fallback storage
representations, then prove the capacity savings do not charge WORK or
governed code the same bytes elsewhere. Report no new speed leadership
from this experiment.

# What the prepared SIC policy repeats per row

This is a diagnostic run, not a runtime patch or a new cross-language
comparison. It profiles the maintained H.8g runtime `ef70e8d` using
fixtures and tooling from the checkout at `7e49cd0`. The ordinary and
opt-in PGO builds use the same source; the four training manuscripts
exclude this policy. Native Linux AMD64 (AMD EPYC 9V74), Go 1.26.4,
GOMAXPROCS=1. Training on CPU 1; profiling on CPU 3. No Fold run.

Every measured operation checks the expected result/refusal and output.
The checked manuscript is reused, but its JSON literal is still decoded
inside each execution. Each allowance takes the same input array.
Zero through 256 rows stop on the expected budget OMEN; 512 completes.
Both builds pass the six-fixture oracle/cancellation comparison and
match all 36 source-execution fingerprints.

| Processed rows | Allocations per execution | Approx. bytes allocated |
| ---: | ---: | ---: |
| 0 | 2,082 | 428 kB |
| 17 | 2,348 | 456 kB |
| 128 | 4,065 | 640 kB |
| 256 | 5,837 | 839 kB |
| 512 | 9,455 | 1,247 kB |

Both builds produced the same allocation counts in all three repeats
at each limit. The difference between zero and 512 is 7,373 objects
and about 819 kB of allocation traffic (~14.4 objects and 1.6 kB per
processed row on average). Branch choices and the whole-manuscript
success path vary, so these are not counts for every individual row.
At zero rows roughly 99% of the PGO profile's allocation bytes
are charged cumulatively to the structured integer-array decoder.
That fixed work is different from the repeated binding work.

The CPU profiles are independent samples, not paired timing evidence.
The allocation profiles use 80 fixed operations for each lane/limit
and full allocation sampling in separate invocations. Their heavily
instrumented runtimes are not performance measurements. Allocation
traffic is not peak live heap. The 512-minus-zero pprof tables isolate
the incremental work approximately; setup and final output also differ.

## Reproduce

From the repository, using the pinned Go toolchain and two permitted CPU
IDs for training and profiling respectively:

```sh
bash tools/benchmarks/dot/evidence/2026-12-21-row-allocation-profile/reproduce.sh 1 3
```

The script works in a fresh scratch clone. It does not install binaries,
modify maintained source or turn on PGO by default.

## Decision

Start with how row-local values are stored, not another lookup shortcut.
Publishing typed bindings (including the storage work underneath) makes
up about 65% of the added allocation objects and 81% of the added bytes
in the PGO delta. The ordinary build shows substantially the same split.
In the PGO delta, allocating the value representation itself and writing
its storage account for roughly 6 and 4 additional objects per row,
respectively. The remaining traffic is mostly frames and their storage.
These figures identify where to test a better representation; they do
not mean 81% of execution time is spent publishing bindings. The CPU
samples put expression evaluation around 46–51% cumulative.

A narrow follow-up should change storage only in synchronous,
non-escaping row-local bindings. Keep fresh logical scopes and live
protection/admission, observe identical refusal order, accounting and
cancellation, and fall back to maintained storage for shared or more
complex scopes. Compare both held-out policy timing and an unrelated
workload before considering adoption. Do not infer a timing win from
allocation counts alone.

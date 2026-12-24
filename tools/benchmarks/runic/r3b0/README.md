# R.3b.0 — numeric record representation, no execution

Isolated test-only research, following the R.3a reviewed scope. R.3a checkpoint
2de79db5c459f41c1fd326faed99543d72ba48a7, original canonical ef70e8d,
original R.2b 1a4ed00, R.2c benchmark source ee68a41. No maintained compiler
source changed. No compact stream is executed; no production dispatch,
specialization, verifier-state rewrite, pooling, serialization, or RuneCode
opcode commitments.

## Reproduce

Linux AMD64, Go 1.26.4, Python 3, taskset, two distinct allowed CPU IDs:

```sh
bash tools/benchmarks/runic/r3b0/reproduce.sh /tmp/new-r3b0-evidence auto
```

Creates scratch copy from exact pinned source/tree and historical adapters.
Existing trace hook in disposable source is solely needed to compile the
unchanged R.2b research adapters; the compact stream is never connected
to it. Tests use CHECK, lowering, exact regeneration, independent source
fidelity and cycle-state checks. The final clean archive runs maintained
regressions without the hook. New format errors are `R.3b format:` errors;
valid-format but stale/meaning-changing plans retain the existing exact
regeneration rejection. The compact format is an internal Go record only.

Code split:
- codec.go.txt: encoder, independently enumerated numeric decoder,
  bounded private snapshot and admission on its actual decoded content.
- qualification.go.txt: all-opcode, 40 generated + 20 other checked
  structures, adversarial control, signed/width/boundary, classification and
  concurrent private ownership tests.
- timing.go.txt: admission-only measurement; no candidate evaluator.
- extra.go.txt: supplemental negative controls, literal and Unicode
  provenance distinction, unsupported vs invalid classification. Copied
  after the timing build, which preserves the exact timing source inventory.
- measure.py: validates key completeness/order and records all warmups,
  retained paired samples and separate memory probes.

## Interpretation

Fixed 16-byte unpooled numeric records, exact per-PC spans and constants.
Span and constant pooling remain explicitly deferred (R.3b.2); no measurement
attributed to either. Source comparison and compact record layout are separate
from executable architecture. Private admitted object holds one compact
record array, a private checked manuscript/work, exact provenance and
per-PC typed constants. No generic plan is retained. Temporary generic and
decoded plans during verification are accounted as preparation overhead.

Memory uses (1) reflect.Type.Size and backing capacity payload arithmetic
(excludes slice headers, AST/strings, limbs and allocator rounding), (2)
post-forced-GC HeapAlloc change with 64 retained plans, and (3) no-auto-GC
batch HeapAlloc change just before forced collection as a controlled
unreclaimed preparation high-water **proxy**. The last includes transient
unreachable objects and is not true peak-live memory, normal-GC peak or RSS.
The difference estimates temporary unreclaimed traffic in the batch; no
energy or native Fold measurements. Source literal text bytes are counted
separately, not claimed to equal heap size. All timing workloads have
ordinary small constants even when parameter-count workload is named wide;
maximum-width literal fidelity is tested separately, not timed.

Timing measures only source admission and representation operations. Two
sequential CPU-pinned sessions; all six orders of full preparation labels
including two identical generic controls, one warmup. Both generic labels
invoke the identical original verified preparation. No wall-time speedup
claim. A preparation cost increase cannot be offset by a hypothetical future
execution speedup, and R.3b.0 does not qualify a new executor.

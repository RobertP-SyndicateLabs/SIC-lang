# R.0: optimized canonical baseline for Runic

R.0 implements **measurement only**. There is no lowered code, opcode,
candidate execution engine, production change, PGO enablement, or merge.

- Optimized canonical source is the Fold-qualified `ef70e8d` tree
  `b212c327553c8b877734de411fd02b5c46175e29`; the full pins are in
  `build.sh`. Main stays at the authoritative Gate H revision
  `391e294`. Packed storage remains documented, deferred research.
- Fresh runs use a plain, unmodified pinned CLI build. Warm runs use
  an isolated test binary: check-only; validate and execute; or execute
  the reused checked tree with a fresh executor, state, and context
  lifetime per operation (the host cancellation context is reusable).
  Setup outside the timed prepared loop is deliberately not counted.
- The nine manuscripts cover policy success and refusal, launch/print,
  checksum, branch/WORK, governed execution, exact fractional
  arithmetic, 4096-bit integers, and scoped WORK capture. They are
  baseline workloads, not a claim that all fall in the first Runic slice.
- Fixture generation and the lock pin source hashes, reference statuses
  and outputs. The policy has an established rational oracle. Fresh
  refusal stderr (including span and code) and the 36 cancellation/output
  fingerprints come from the exact canonical reference, not an
  independent semantic oracle. Measured operations verify outputs.
  H.71 and H.7 exercise governed differential controls and live lifecycle,
  outside the timings. The H.71 drift marker is its intended negative control.
- Each session interleaves 13 timing boundaries/workloads after two
  discarded blocks; 11 measured blocks and three sessions. Prepared
  and full Go timings include an output check; fresh timings measure
  a whole subprocess with captured output, not cold disk. Medians
  are medians of session medians. No comparative speed claim or
  statistical conclusion from baseline-only timing. Record ns/op,
  allocations and bytes where applicable; these bytes are not peak heap.
- A future Runic candidate should add separate lowering, verification,
  prepared execution and cold-process measurements. Pair equivalent
  work on the same host, and never mix canonical fallback with Runic
  observations. Keep PGO as a separately labeled lane; no disk cache or
  future specialization is granted authority by this harness.

## Run

From the repository, with native Go 1.26.4 and Python 3:

```sh
bash tools/benchmarks/runic/r0/reproduce.sh 1 3 7
```

Use three available Linux CPU IDs. The harness also provides an
Android ARM64 path with OS-managed scheduling
(`bash tools/benchmarks/runic/r0/reproduce.sh android-managed`).
R.0 evidence here is Linux AMD64 only; the Android command is not
represented as executed. The existing H.8g Fold qualification is a
distinct source qualification, not an R.0 timing result.

The runner exports pinned snapshots to a scratch directory, checks
parity, and writes raw data and a summary. It does not install a binary
or change Git refs. Files under `results/` are the recorded Linux evidence.

**Next gate:** [independent architecture review](INDEPENDENT-REVIEW.md).
Do not start lowering based on baseline success alone.

## Review handoff

The Linux primary run and clean-export replay each record 429
samples. Both match the locked policy refusal and execution
fingerprints and pass H.71 and H.7. Package tests (including the
diagnostic registry) and vet also passed on the primary source
export. These are repeated baseline measurements on one host, not a
claim of independent review or a timing comparison between backends.

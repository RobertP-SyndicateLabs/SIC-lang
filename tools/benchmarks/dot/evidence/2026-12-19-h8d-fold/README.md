# H.8d: qualify the exact optimized runtime on a physical Fold

Run from a Termux shell on your physical Android ARM64 device. The
runner needs Git, Go 1.26.4, Python 3, Bash and ordinary shell utilities.
It stops rather than installing or updating any of them. The native
Go test suites are not run with the race detector on Android; the
earlier [H.8b Linux race evidence](../2026-12-19-h8b-runtime/README.md)
is separate. No system settings or existing branch refs are changed.

From a clean checkout containing this directory, on the Fold:

```sh
bash tools/benchmarks/dot/evidence/2026-12-19-h8d-fold/qualify-fold.sh
```

The script authenticates the two pinned Git trees, then builds both
CLIs in a fresh report directory under your Termux home folder. It
compares their exit status, stdout and stderr on 56 fixtures. By
default it runs 11 paired timing rounds before the candidate's full
normal Go test suite, vet, H71 differential and H7 shutdown checks.
It preserves logs, binaries and raw timing CSV; there is no automatic
cleanup. Use `--rounds 21` for more timing pairs or `--qualify-only`
to skip timings. The timing is unpinned on Android; avoid heavy
background use if possible. A timing result is specific to that device
and conditions, not a prediction based on Linux.

For a successful run, keep the printed `REPORT:` and `RAW:` paths
and share the end of the report containing the two revisions, timings
and `H8D_ANDROID_ARM64_FULL_PASS`. With `--qualify-only` the pass
marker is `H8D_ANDROID_ARM64_QUALIFY_ONLY_PASS`. If the run stops, share
the final error and the path already printed. The script does not
declare a Fold pass when run in Linux rehearsal mode.

The target is H.8a commit `3b9f461`, the exact tree used in H.8b.
The later evidence-only commits do not change the production runtime.
The report verifies that the runtime matches `e3e08e8` under the
canonical, compiler and CLI directories and the module file.

The [Linux rehearsal](results/linux-rehearsal.txt) passed the full
wiring with two smoke-timing blocks; those timings are not
performance evidence. The [platform guard](results/platform-guard.txt)
also confirmed the standard command refuses to qualify a Linux host.

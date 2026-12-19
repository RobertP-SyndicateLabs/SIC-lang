# Fold experiment: compare syntax-cache activation rules

Run in Termux with native Android ARM64 Go 1.26.4, Bash, Git, and
Python 3. The experiment uses the exact pinned source and the
[same-binary four-mode harness](../2026-12-19-delayed-syntax/README.md)
already used on Linux. It compares caching disabled, eager,
after one loop-body completion, and after 16. It checks exact
outputs, diagnostics, cancellation polls and cache activation
before collecting timing and allocation data.

```sh
bash tools/benchmarks/dot/evidence/2026-12-19-fold-syntax/run-fold.sh
```

The runner clones a verified revision into an isolated folder
under Termux home and applies the research overlay only there.
It installs no tools, changes no branch refs, and leaves the original
checkout and the H.8-qualified production runtime untouched.
Avoid heavy background work during the run. Do not change CPU or
thermal settings for the benchmark. This is an experiment, not
a new runtime release or merge qualification.

The final marker should be `DOT_SYNTAX_ANDROID_ARM64_PASS`.
The printed `REPORT:` file contains the timing and allocation
summary; the printed `RAW:` file contains individual benchmark
observations. If the run fails early, keep the reported error.

[Linux rehearsal](results/linux-rehearsal.txt) completed the wired workflow, and the [platform guard](results/platform-guard.txt) refused normal use on Linux. Neither is Fold timing or qualification evidence.

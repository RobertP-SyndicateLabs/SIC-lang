# R.3c.1b — Selective mathematical analysis (research only)

A nonauthoritative, allocation-free opportunity scan of the **already independently admitted** Runic numeric stream. It may decide not to commission an optional R.3c.1a proof. No input restrictions, new execution semantics, new proof rules, or runtime code changes are proposed.

- [Report and disposition](REPORT.md)
- [Candidate](selective.go.txt), [correctness qualification](qualification-selective.go.txt).
- [Four-lane measurement harness](timing.go.txt), [measured repeated-invocation amortization](amortization.go.txt), [selector and retained heap](memory.go.txt).
- [Reproduction script](reproduce.sh), [raw evidence and independently recomputable summaries](results/), [SHA-256 manifest](SHA256SUMS).

From a full SIC-Lang clone with pinned main and research commits available, Go 1.26.4, Python 3, and Linux taskset:

```bash
bash tools/benchmarks/runic/r3c1b/reproduce.sh /path/to/full/clone /path/to/new-empty-directory
```

The script constructs an isolated overlay; it must be run without concurrent performance campaigns. It never changes maintained source or a Git ref. R.3c.1a source and proof machinery are retrieved byte-for-byte from the pinned checkpoint. Timings are measurements of the isolated test entry points, not a public CLI or production dispatcher.

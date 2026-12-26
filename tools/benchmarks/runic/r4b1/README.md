# R.4b.1 — R.4b verified block regression profiling

Read [REPORT.md](REPORT.md) for independent paired timing, the all-singleton map ablation, sampled CPU analysis, limitations and disposition. The original generic and verified grouped executors are pinned and unchanged. Recreate with [reproduce.sh](reproduce.sh). Timing opt-in: `SIC_R4B1_MEASURE=1 bash reproduce.sh /path/to/full/clone`.

Original profiles and decoded `pprof -raw` outputs are retained as exact binary chunks, three per session. Concatenate each session's numbered chunks before extracting. The leaf-level CSV is gzip-compressed; all raw source positions and sample values are preserved. Check `sha256sum -c SHA256SUMS` from this directory before inspection. Research only; adoption rejected.

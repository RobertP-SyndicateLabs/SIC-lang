# R.4c.4a physical Fold evidence

Read [REPORT.md](REPORT.md). The public owner-evidence is a minimally redacted copy with a new SHA256SUMS.
The exact original ZIP and manifest remain private; the verified original
archive hash is recorded in REPORT.md. See REDACTION.md. Verify the
public evidence and recompute principal paired claims with:

    python3 verify.py
    (cd owner-evidence && sha256sum -c SHA256SUMS)

To recreate all summaries, copy owner-evidence/output/results into a new
temporary directory and run the pinned R.4c.4 summarize.py on that copy.
Do not overwrite owner evidence.

For a fresh physical Android/ARM64 reproduction using Go 1.26.4, Git,
Python3 and taskset, from a checkout containing this directory and full
pinned Git history:

    bash tools/benchmarks/runic/r4c4a/fold.sh "$PWD" "$HOME/sic-r4c4a-new" qualify
    # after qualification passes and the device cools:
    bash tools/benchmarks/runic/r4c4a/fold.sh "$PWD" "$HOME/sic-r4c4a-new" measure

Use a previously nonexistent/empty output directory for qualification.
This uses the exact original R.4c.4 setup, correctness, negative control,
trace, CLQ and measurement procedures. It only substitutes an independent
ELF symbol inspection step in a disposable copy; no repository files
are modified. Preserve all new logs and compare independently. This is
not an instruction to rerun the already qualified original owner benchmark.
Android race testing remains excluded.

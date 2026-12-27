# R.4m.0 independent memory and deterministic cancellation qualification

Research only. Uses original R.4c.4 and R.4c.6 routes, not R.4c.7, no maintained changes.
Source pin 53ad8c6da465849d6908f65bc61ec2f9c1a097a0, Go 1.26.4.

Linux from repository containing these artifacts plus pinned history:
    
    export R4M0_HOST_LABEL=linux-independent-amd64
    bash tools/benchmarks/runic/r4m0/reproduce.sh "$PWD" /tmp/r4m0-build /tmp/r4m0-evidence build
    bash tools/benchmarks/runic/r4m0/reproduce.sh "$PWD" /tmp/r4m0-build /tmp/r4m0-evidence cancel
    bash tools/benchmarks/runic/r4m0/reproduce.sh "$PWD" /tmp/r4m0-build /tmp/r4m0-evidence measure

Separate empty build and evidence directories. One package job, PGO off.
Memory executable uninstrumented; cancellation uses a separate trace copy
with test hook immediately before original ctx.Err. Wall-clock tests 1/2
workers separately retained. Uninstrumented memory one worker/child per
batch, 300 plan batches plus 3 zero-plan controls, absolute process RSS
not per-plan peak. Independent host label/seed/order/campaign, exact raw
outputs. Optional R4M0_SEED; R4M0_RESUME=1 with identical machine class,
benchmark/source/seed and original raw.jsonl only.

Future physical Fold reproduction in disposable checkout (not yet run):

    bash tools/benchmarks/runic/r4m0/fold.sh "$PWD" "$HOME/r4m0-build-fresh" "$HOME/r4m0-evidence-fresh" all

Go 1.26.4 and Python3, Git; actual Android ARM64. Own random seed and
fold-owner-android-arm64 host label. No device serial, hostname, unique
kernel suffix or personal filesystem path collected. Preserve original
owner evidence separately and share only approved redacted research files.
Android race not run.

Offline replay: python3 tools/benchmarks/runic/r4m0/summarize.py /tmp/r4m0-evidence/memory;
python3 tools/benchmarks/runic/r4m0/audit.py "$PWD" /tmp/r4m0-evidence/memory.
Verifies labels, rows and derives robust/OLS plan-count slopes/intercepts.
See REPORT.md for final disposition.

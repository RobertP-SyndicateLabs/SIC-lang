# R.4d.1 — Explicit preparation reuse (research only)

Read [REPORT.md](REPORT.md). This experiment adds a private **test-overlay**
registry around the independently verified conditional explicit-slot R.4c.4
preparation and existing invocation API. It does not modify the maintained
compiler, introduce syntax, add a process-wide cache, select strategies, or
merge other candidates.

Prerequisites: Git, Go 1.26.4, Python 3 and taskset on Linux. Check out the
research branch containing this directory and its exact historical objects.
Use a new disposable output directory.

    here="$PWD/tools/benchmarks/runic/r4d1"
    (cd "$here"; sha256sum -c SHA256SUMS)
    W="$(mktemp -d)"
    bash "$here/reproduce.sh" "$PWD" "$W/run" qualify
    # only after the qualification passes; keep other jobs off pinned CPUs
    bash "$here/reproduce.sh" "$PWD" "$W/run" measure

The script extracts pinned R.4c.4 and builds from Integration I in scratch.
It includes regression, focused race (not Android), four negative controls,
and a separately instrumented trace/CLQ copy. Set SIC_R4D1_SINGLE_GATE=1
or SIC_R4D1_SINGLE_SESSION=1 to pause after each newly completed gate or
measurement session. Resume only authenticated outputs from the same
guarded source and benchmark. Freeze the benchmark hash before measurement.
No new physical Fold qualification is claimed.

Recalculate summaries without rerunning measurements:

    W="$(mktemp -d)"
    cp -a "$here/results/." "$W/"
    python3 "$here/summarize.py" "$W"
    for f in "$W/"*-summary.csv; do cmp "$f" "$here/results/${f##*/}"; done

Public logs redact only incidental scratch paths in two negative-generation
stack traces and the ephemeral Linux container hostname. Original raw
qualification and measurements are privately preserved; numeric rows,
observations, errors, source identities and benchmark hashes are unchanged.

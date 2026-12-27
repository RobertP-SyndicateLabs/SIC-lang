# R.4d.0 offline strategy analysis

Read [REPORT.md](REPORT.md). Design and existing measurement
re-analysis only. No Go build, newly timed operation, physical
measurement, runtime implementation, or automatic selection.

Reproduce using Python 3.9+ and Git, from a checkout containing
this directory. Use a separate evidence checkout pinned as follows:

```sh
here="$PWD/tools/benchmarks/runic/r4d0"
W="$(mktemp -d)"
git clone --no-checkout --branch dot/optimizations \
  https://github.com/RobertP-SyndicateLabs/SIC-lang.git "$W/repo"
git -C "$W/repo" checkout --detach 2bd46ce577629d374f13c19bd644b5ffd533ee43
(cd "$here"; sha256sum -c SHA256SUMS)
python3 "$here/analyze.py" "$W/repo" "$W/output"
diff -ru "$here/results" "$W/output"
```

The script authenticates the actual pinned public input manifests,
checks balanced raw timing/guard blocks and independently recomputes
all 105 timing cells per host including per-session paired ratios
and wins. Its cost model is a retrospective diagnosis trained on
one focus session and evaluated on actual batch observations from
the other; not a calibrated economic policy or formal bound.
The exact original private owner archive is not needed or read.

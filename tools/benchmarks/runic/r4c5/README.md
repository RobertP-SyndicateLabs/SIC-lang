# R.4c.5 — Direct conditional explicit-slot production

An isolated overlay combining the exact-size R.4c.2 producer with conditional
explicit-slot R.4c.4 specialization. No maintained compiler, grammar, evaluator,
guard, opcode or execution policy changes. It rebuilds the experimental compiler
in a disposable checkout from pinned history.

From a repository with the full pinned history and Go 1.26.4:

```sh
bash tools/benchmarks/runic/r4c5/reproduce.sh "$PWD" /tmp/sic-r4c5-new qualify
# Only after qualification passes and with otherwise idle host:
bash tools/benchmarks/runic/r4c5/reproduce.sh "$PWD" /tmp/sic-r4c5-new measure
```

Qualification requires Git, Python 3 and Go. Measurement requires taskset.
No native Android race testing is attempted. Historical R.4c.4 ARM64
evidence does not qualify R.4c.5. Re-run the summary including split raw files:
```sh
python3 tools/benchmarks/runic/r4c5/summarize.py /tmp/sic-r4c5-new/results
```

Prior source artifacts are retrieved by pinned SHA and original manifests checked.
The overlay adapts the direct verifier in a mechanical, asserted transform.
Read REPORT.md for dispositions and limits.

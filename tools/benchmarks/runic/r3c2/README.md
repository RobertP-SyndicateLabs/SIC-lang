# R.3c.2 - Conditional verified arithmetic specialization (research only)

This is an isolated overlay targeting Integration I and the separately qualified
R.3c.1a research candidate. It does not alter maintained compiler files or
authorize automatic dispatch in SIC. The research constructor elects to keep a
conditional projection only when a finite invocation-domain proof independently
passes, and retains the ordinary exact stream for every other valid invocation.
The ordinary preview's source admission remains mandatory in all lanes.

From a fresh full clone at or after this research checkpoint, using Go 1.26.4
Linux AMD64, Python 3 and taskset:

```sh
export PATH=/path/to/go1.26.4/bin:$PATH
bash tools/benchmarks/runic/r3c2/reproduce.sh "$(pwd)" /tmp/r3c2-repro all
```

For split runs use `qualify` then `measure` with exactly the same output
directory. Do not run timing while qualification or other research campaigns
are active. The reproduction script authenticates the exact Integration I,
fact-supply and R.3c.1a reference trees; temporary overlay diagnostics inventory
is reconciled without changing the identities, interpretation or recovery
rules, and a negative guard-omission variant must fail actual execution
qualification before the benchmark binary is generated.

`results/` contains raw per-observation outputs, paired CSVs and qualification
logs. Block zero is a designated warmup in each timing session. Do not interpret
allocated bytes as peak heap, or a paired timing ratio as a guarantee of
performance on other platforms or workloads. See REPORT.md.

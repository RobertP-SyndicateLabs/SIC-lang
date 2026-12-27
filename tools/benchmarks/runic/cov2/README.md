# COV.2a structural representation gate

Research only. Nothing in the maintained Runic preview is changed. Open
REPORT.md for exact scoped results and caveats.

Linux AMD64 with Go 1.26.4, Git, Python 3 and gzip:
```
bash tools/benchmarks/runic/cov2/reproduce.sh "$PWD" "$HOME/sic-cov2-review-01"
```
Use a full checkout including the exact maintained baseline/history and this
research directory. The command authenticates the manifest and pinned base,
archives to a new workspace, copies only two test source overlays, compares
raw deterministic JSONL rows, runs ordinary regression/vet, CLI and focused
race tests. It does not modify the checkout, publish, or activate calls.

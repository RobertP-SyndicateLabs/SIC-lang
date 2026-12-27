# R.4d.2 — prospective offline holdout

Read [REPORT.md](REPORT.md), the immutable [preregistration](PREREGISTRATION.md)
and `predictions.json`. No runtime selector and no maintained change.

## Recompute archived results without measurement

From this directory:
```sh
sha256sum -c SHA256SUMS
W="$(mktemp -d)"
python3 score.py "$PWD" "$W/replay"
diff -ru results/derived "$W/replay"
```
The overhead observation is an input to scoring, not remeasured on replay.
Both session files are deterministic gzip containers of exact original
text rows, with SHA256 of uncompressed raw text alongside. Warmups are
retained in raw, excluded only by the predeclared rules.

## Reproduce frozen predictions

Pin a separate source checkout at
`53ad8c6da465849d6908f65bc61ec2f9c1a097a0`. Run
`python3 freeze.py "$REPO" "$W/freeze"`, comparing the two new JSON
files byte-for-byte with corpus.json/predictions.json. Never regenerate
into the archived data directory. FREEZE_SHA256SUMS and
PROTOCOL_SHA256SUMS verify the original preregistration and harness.

## Fresh research reproduction (not needed to check the result)

A new measurement is a replication, not a newly unseen holdout. Keep
the original evidence intact. Copy this directory to disposable scratch,
remove only the copied results directory, check the frozen/preregistered
files, prepare a separate build dir and use pinned Go1.26.4. To reproduce
coordinator build resource limit, prepend a scratch wrapper `go` to PATH:

```sh
#!/usr/bin/env bash
export GOMAXPROCS=2 GOFLAGS='-p=1'
exec "$GO_BINARY" "$@"
```

Set GO_BINARY to the exact Go1.26.4 executable and run
`bash qualify.sh "$REPO" "$W/qualified"` through wrapper PATH.
It uses only the original R.4c.4 overlay in scratch, checks the pin,
regressions, exact proof/guard, traces and CLQ; do not measure after a
correctness failure. Restore ordinary Go bin PATH before measuring.
Run `bash measure.sh "$W/qualified"` in an exclusive slot; the runner
pins both available CPUs, GOMAXPROCS=1 and uses the predeclared 30ms
duration. For session-by-session preservation, see
results/session-segmentation.txt. Measure the offline advice overhead
only after both sessions via `python3 overhead.py`; score as above.
No physical-device results are claimed from this Linux packet.

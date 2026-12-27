# COV.1 isolated Runic research: exact INTEGER quotient and remainder

The maintained baseline is **e8c118f2e8ffba2c1f664214bd94b00d08883cb2**. The overlay is separate research, not Integration II and not a production or automatic execution route. This candidate extends only the ordinary INTEGER preview with existing quotient and remainder semantics. The exact source patch, added test/fixture sources, manifest and public-safe synthetic evidence are retained here. Read REPORT.md for scope, qualification counts, failures and limitations.

## Physical Fold correctness procedure (not performed at publication)

Use a full public Git clone with historical commits, the Termux native Go 1.26.4 Android ARM64 toolchain, Python 3.11+, git, bash, tar, gzip, sha256sum and sufficient free disk space. No installation, remote modification, or benchmark is done by the script. Use a new output directory under Termux HOME, not shared storage. Replace PUBLICATION_COMMIT below with the full immutable reviewed commit that contains these files.

```sh
git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git "$HOME/sic-cov1-fold-review"
cd "$HOME/sic-cov1-fold-review"
PIN=PUBLICATION_COMMIT
git checkout --detach "$PIN"
bash tools/benchmarks/runic/cov1/fold.sh "$PWD" "$PIN" "$HOME/sic-cov1-fold-evidence"
```

The driver checks the exact publication checkout and its manifest, both historical source trees, native Go host/target and candidate source/fixtures. A disposable baseline and candidate are rebuilt from the pinned maintained source. It executes the focused and full correctness suite, vet, deterministic synchronized cancellation at one/two Go processors, native CLI oracle, historical parity and live cancellation checks, independent ordered trace/CLQ replay, exact replay of the original deterministic JSONL witnesses, and actual deliberate defect controls in a separate restored copy. It preserves raw local evidence, including the report and binary digests. **Android race detection is deliberately not run.** A terminal success requires COV1_FOLD_PROCEDURE_COMPLETE and COV1_FOLD_CORRECTNESS_PASS; any failure remains a failed/incomplete run rather than a physical qualification. Do not publish local logs unreviewed.

For a Linux AMD64 correctness/research reproduction with the exact Go version:

```sh
bash tools/benchmarks/runic/cov1/reproduce.sh "$PWD" "$HOME/sic-cov1-linux-evidence" linux
```

Linux includes full race and focused race checks. It does not simulate phone hardware.

Evidence compression is lossless: four JSONL files are stored as gzip; DECODED_JSONL.sha256 authenticates their decoded bytes. The large pairs.jsonl.gz fixture is byte-identical to the original frozen fixture. Some logs have only incidental workspace/temporary paths replaced. Full historical verbose logs and private design remain privately preserved. No speed or complete formal-equivalence claim is made.

The new public Linux wrapper was run end-to-end successfully; see evidence/public-wrapper-linux.log and the final section of REPORT.md. The Fold wrapper remains prepared, not yet executed on physical Android.

# SIC-Lang opt-in PGO build for review

PGO uses runtime CPU samples to guide Go's build of the same SIC
source. This is a review-only command. It does not install SIC,
change the default build, turn on PGO automatically, or publish binaries.
It supports native Linux AMD64 and Android ARM64 with Go 1.26.4.
On Android it does not change CPU affinity.

Use a clean checkout pinned to the reviewed commit and tree. Choose a
new directory outside the checkout. For example, with `REV` and
`TREE` set to the full reviewed runner hashes:

```bash
bash tools/benchmarks/dot/evidence/2026-12-20-pgo-opt-in/build-opt-in.sh \
  "$REV" "$TREE" "$HOME/sic-pgo-review"
cd "$HOME/sic-pgo-review"
sha256sum -c SHA256SUMS
./sic-pgo run /path/to/manuscript.sic
# For comparison or rollback:
./sic-baseline run /path/to/manuscript.sic
```

The wrapper builds both executables from maintained source
`ef70e8da56827e913befd8228362f090f64dc88d`, using the same
four-specimen local training as the replicated study. The profile
is freshly sampled, not expected to be bit-for-bit reproducible.
Before creating the output directory it runs full PGO Go tests, vet,
H71/H7, 56 CLI comparisons, and 36 execution fingerprint comparisons.
Linux also runs the focused race suite; Android doesn't. Neither
binary is installed. SHA256SUMS covers both named binaries, the local
profile, the qualification log, and build metadata. An existing
destination is rejected, rather than overwritten. Scratch files are
left in the path printed as WORK for inspection.

## Independent review brief

- Check what the profile optimizes and that the build switches are
  explicit in both lanes. Confirm no default or source changes.
- Verify the qualifiers fail closed and test refusal ordering, output,
  and cancellation. Compare the retained ordinary build.
- Review the [first Linux run](../2026-12-20-pgo/results/summary.txt),
  [Linux replication](../2026-12-20-pgo-replication/results/linux-report.txt),
  and [Fold run](../2026-12-20-pgo-replication/results/fold-native.md).
- Warm policy, checksum, and exact arithmetic improved across all
  three experiments. Fresh-launch timing did not consistently improve;
  the CLI grew about 1% on Fold. Evaluate an opt-in build only; the
  evidence does not support making PGO the default.

The wrapper passed a Linux AMD64 build and end-to-end smoke test using
the two emitted binaries. The evidence shows the runner tested before
adding these documentation and result files. The Fold evidence is
from the same build and correctness components in the benchmark runner,
not a second run of this packaging wrapper.
[Linux replay](results/linux-verification.txt).

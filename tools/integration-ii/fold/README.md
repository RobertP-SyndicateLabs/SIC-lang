# Integration II PR #3 physical correctness gate

**Research procedure only.** No source changes, performance measurement, installation, automatic selection, merge, or release. The candidate is the exact open [PR #3](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/3) source, not the commit that carries this research procedure.

| Pin | Immutable revision | Tree |
|---|---|---|
| Maintained base | `e8c118f2e8ffba2c1f664214bd94b00d08883cb2` | `f78f1296a194f6fb205e61b4d47adcc7d8680825` |
| Reviewed candidate | `ebbba06b334db4eb73450c41c98d80c839313693` | `2f9f266fabee4aeafc204e3889376724c6423269` |

The script requires the candidate's **single exact parent** to be the maintained base. Its workflow qualified separately through [GitHub Actions run 52134254683](https://github.com/RobertP-SyndicateLabs/SIC-lang/actions/runs/52134254683), including Linux race checks. A successful physical run remains evidence only, not merge authorization.

## Physical Android ARM64

Prerequisites: native Android/ARM64 Termux environment; Git, Bash, GNU coreutils, Python 3, Go **1.26.4** with the matching native Go compiler, a working local native build (including C compiler if CGO is enabled), and adequate space for a clean source copy and Go cache. No package installation or root privilege is performed. Stop if any prerequisite is missing.

Use a **new full clone** of SIC-lang, check out the separately supplied immutable publication commit containing these procedure files, and explicitly fetch the candidate if absent. Do not operate on the existing working checkout. From that new clone, run:

```bash
git fetch origin ebbba06b334db4eb73450c41c98d80c839313693
(cd tools/integration-ii/fold && sha256sum -c SHA256SUMS)
bash tools/integration-ii/fold/fold.sh "$PWD"
```

The first command downloads the exact reviewed candidate, not a moving branch. The default output is a new directory under Termux HOME, named `sic-integration-ii.*`. Alternatively, pass an explicitly empty directory outside the supplied checkout as the second argument. The runner verifies both tree hashes, ancestry and the local procedure manifest before locally fetching the candidate and its parent into a separate disposable Git repository. No existing checkout is updated by the runner.

The script uses native `android/arm64`, requires `uname -m=aarch64`, sets `GOMAXPROCS=2`, local Go toolchain and offline module resolution, with explicit `-pgo=off` for supplemental builds and tests. There is no `default.pgo` in the pinned tree. It leaves the user-selected Go cache outside the evidence directory.

## Evidence gates

- Rebuild both maintained-base and exact candidate CLI using original Go source. Archive their executable SHA-256 values (not binaries).
- Run unchanged candidate H7/H6 qualification with `SIC_RACE=0`: formatting, compile-only tests, 8 H71 differential pairs and negative output control, live SIGINT/rebind, 14 named integration checks each at CPU settings 1 and 4, diagnostic registry, 21 named domain/cost/authority/effects checks and decoy rejection, full ordinary Go regression, vet, builds, 12 H66 CLI conformance cases. Required named gates must not silently skip.
- Run the generated oracle in disjoint explicit intervals [0,256) and [256,4352), requiring every seed subtest PASS and exact aggregate 4,352 seeds / 60,928 reported fingerprint comparisons. The 256 default seeds may also run in the full H7/H6 suite; those duplicates are not added to this total. This is a newly executed deterministic replay of the pinned generator, not an exhaustive program-space proof.
- Compare exact baseline/candidate process status, stdout and stderr for 96 H62 run/analyze cases, and 11 supplemental canonical default / Runic selection cases. Require 103 identical outcomes and precisely four intended missing-WORK diagnostic changes. Unsupported signatures remain unsupported, valid named WORK results and default canonical execution unchanged. Invalid source must be rejected before host selection.
- Execute the original pinned Runic live budget-refusal and live SIGINT test through the actual candidate binary, preserving the real outcome. A scheduling-sensitive live witness failure is not automatically excused: preserve its logs and review; never convert a failing run to PASS.
- Reauthenticate exact candidate source tree, clean checkout and executable hashes after all gates.

## Output and disclosure

Success is the exact marker:

```text
SIC_INTEGRATION_II_ANDROID_ARM64_CORRECTNESS_PASS e8c118f2e8ffba2c1f664214bd94b00d08883cb2 ebbba06b334db4eb73450c41c98d80c839313693 (race not run)
```

Review `evidence/status.txt` (`exit_status=0`, `mode=fold`), the marker in `evidence/report.txt`, and `(cd evidence; sha256sum -c SHA256SUMS)`. Both must be intact. The evidence directory includes raw H7/H6 logs; both generated seed-test logs; exact synthetic process observations as JSONL; live Runic refusal/cancellation output; executable fingerprints; and a manifest. Outputs remain local even if a command fails; nonzero exit is not qualification. Keep failed or interrupted evidence rather than overwriting it. Use a new output directory for a retry.

Keep the original evidence directory **private until reviewed and redacted**. Terminal paths/diagnostics and process output may reveal local paths. Share only the result marker, counts and evidence manifest for initial review; do not publish raw output automatically. There are no benchmark timings, Android race results, broader security claims, or new execution features in this procedure. The regular Go suite includes optional timing/observation tests that remain disabled by default; no live device observation scope is requested beyond the existing synthetic cancellation checks.

## Linux procedure replay

With native Linux AMD64 and the same Go version, pass a fresh output directory and the explicit third argument `linux`:

```bash
bash tools/integration-ii/fold/fold.sh "$PWD" "$HOME/sic-integration-ii-linux-check" linux
```

This uses the same non-race gate, but prints a different success marker and does **not** establish physical Fold qualification. See `LINUX_PROCEDURE.md` for the actual procedure-validation disposition.

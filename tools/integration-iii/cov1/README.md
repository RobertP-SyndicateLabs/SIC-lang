# COV.1 separate integration candidate

This reproducibility overlay is **not merged**. It reconstructs the exact
candidate source tree on Integration II main and independently rechecks the
public COV.1 oracle, execution traces and admission/effect boundaries. The
canonical runtime remains default; Runic remains explicitly selected. This is
not an activation of any other experimental candidate or a new grammar.

For review: IDENTITY.txt identifies the local one-parent commit and exact tree.
The patch applies only to the named Integration II main checkpoint. Additions
contains exact previously published frozen COV.1 test source/data. No private
user/device evidence is included.

From a full clone at the exact reviewed publication checkpoint containing
this directory, with Go 1.26.4, Python 3.11+ and ordinary command-line build
tools, run:
```bash
PIN=REPLACE_WITH_EXACT_REVIEWED_PUBLICATION_SHA
test "$(git rev-parse HEAD)" = "$PIN"
W="$(mktemp -d "$HOME/sic-cov1-int.XXXXXXXX")"
bash tools/integration-iii/cov1/fold.sh "$PWD" "$PIN" "$W/results"
```
The output directory must be new and outside the source checkout. It stays
private, preserves raw evidence and executable hashes, and includes a manifest.
The candidate source tree is verified after local reconstruction and again at
completion. The Android wrapper only runs on native physical Android ARM64 with
CGO enabled, not Linux or Android cross-builds. No package installations or
remote writes, no race claim on Android, no performance campaign. A successful
terminal marker is COV1_INTEGRATION_ANDROID_ARM64_CORRECTNESS_PASS. Do not
publish raw local/device paths.

Linux counterpart: use reproduce.sh with the same arguments and final
argument linux. Linux additionally runs the full H7/H6 race checks and repeated
synchronized race witnesses. No physical run of this combined candidate is
claimed here.

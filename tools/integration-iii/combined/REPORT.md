# Integration III — exact FR.1 + COV.1 common-parent candidate

**Disposition:** separately staged combined capability candidate, not merged,
not activated and not published from this workspace. Linux qualification is
for the exact combined tree. **Neither separate physical ARM64 qualification
establishes combined physical qualification.** A pinned Termux reproduction
procedure is provided; its Android run remains outstanding.

## Exact source authority

| Item | Identity |
| --- | --- |
| Maintained Integration II parent | `30230221b2756b8c6f06f5acd48bf062596802d5` |
| Maintained parent tree | `2f9f266fabee4aeafc204e3889376724c6423269` |
| Independently qualified FR.1 commit | `2199bef463c7b21f089c88bcc5d5a9f19d2e0ff4` |
| FR.1 tree | `1fa68decff73cd8cb98781de52943d3103348fb7` |
| Independently qualified COV.1 commit | `fc67dda857579bc58162da806d8c210db79357ed` |
| COV.1 tree | `4553684569eef609f65f02329392fa81b768e3e7` |
| Local combined commit | `95f73abf9db32a604dfd22aa0d2efcafcdd579c0` |
| Exact combined tree | `a8d0c3141fdcef23e1568e30e0c44c27472c588a` |
| Pin of input overlays used in Linux replay | `e165f68f2fe89254a14d288b2e36d7d5adfff041` |

Independent reconstruction from the two published integration overlays
establishes the exact separate trees and rechecks each path manifest. Both
candidate branch commits have the same one-parent Integration II base. The
combined tree is a single-parent sibling, not a wholesale merge of a
development branch. Nineteen changed paths are the exact set union of seven
FR.1 and thirteen COV.1 changes minus one common metadata file. Every
non-overlap path has the exact bytes from its separately qualified tree.

The sole common path is
`docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json`. The three-way
textual merge uses the two qualified versions and their shared maintained
base. An independent structured checker verifies that its entire JSON
content equals the FR.1 version with **only** the COV.1
`compiler/runic_preview_evaluator.go` source hash substituted. It also
independently recomputes all listed source/registry hashes, and confirms
all 53 diagnostic codes are unchanged. Thus the FR.1 registry/hash and its
source-reference count updates are preserved along with COV.1's evaluator
hash; no combined grammar, runtime algorithm, diagnostic meaning or
authority semantics have been rewritten.

`CHANGED_PATHS`, `CANDIDATE_CHANGED_PATHS.sha256`, `DIFFSTAT.txt` and
`H61_COMBINED.patch` enumerate the entire union. The public reconstruction
script asserts the exact candidate tree and the exact hash of every changed
file. The local reconstructed commit hash can differ; tree and parent may not.

## Narrow meaning

- FR.1: explicit exact normalized `TEXT(FRACTION)` realization as `n/d`
  including `0/1` and whole fractions with `/1`. Existing explicit INTEGER
  conversion and TEXT-as-JSON-string transport remain distinct. No native
  typed JSON FRACTION domain, implicit coercion, inverse parsing,
  approximate decimal conversion or new grammar.
- COV.1: explicit opt-in Runic selected ordinary INTEGER WORK supports
  existing exact signed quotient and remainder, including truncation
  toward zero, remainder sign following dividend, wide promotion and
  existing zero-divisor refusal. No protected values, nested calls, new
  public grammar or automatic execution selection.
- Canonical remains default, Runic remains explicit opt-in. All existing
  independent verification, logical charging, cancellation and source
  CHECK precedence remain. No unrelated candidate, no production adoption,
  no formal-proof, side-channel or performance claim.

## Combined qualification

On native Linux AMD64, using Go 1.26.4 (CGO=1), Python 3.12.16, the
complete procedure reconstructed exact combined tree at local commit
`9582c8be801049894baa59910c8681fa8ac0c7f5`.

| Gate | Result |
| --- | --- |
| Exact separately qualified source trees | Both reconstructed; 19-path byte-exact union; 53 unchanged diagnostic identities |
| FR.1 arithmetic and transport | 1,308 independent exact GCD/sign/decimal oracle cases; 18 refusal/transport subcases; two 39,460-byte max values |
| FR.1 accounting and ownership | Four budget cutoffs, six mutation polls, seven cancellation prefixes; 32 independent executions, 64 CHOIR captures; focused protection/ownership gates pass |
| Combined historical FR.1 CLI | 134 exact pairs, 129 identical, 2 FR.1 admissions, 3 COV.1 opt-in transitions |
| COV.1 independent Python oracle | 361 matrix + 2,048 seeded operand pairs, 202 zero pairs; max 65,536 bits |
| COV.1 focused signed arithmetic | 4,818 complete fingerprints/API comparisons; 4,414 successful operator results, 404 required zero refusals |
| COV.1 prefix and admission | 1,979 budget/cancel/competing-prefix comparisons; 319 malformed or semantic rejections, 55 independently rejected fidelity controls, 36 structural negatives; 256 concurrent invocations |
| COV.1 ordered trace | 1,979 traces, 116,652 events, 1,589 binds, 2,773 mutations committed, 336 scope clears |
| Historical CLQ | All 6,157 independently archived witnesses match |
| Deterministic evidence | Oracle, prefix and ordered-trace JSONL files exactly byte-identical to historical COV.1 rows |
| Actual CLI | 20 new COV.1 cases, 20 old subset refusals, 56 historical exact CLI pairs, six policy budgets; 107 PR3/process pairs exact identical |
| Live cancellation | Actual quotient and ordinary Runic budget+SIGINT; 10 repetitions of four synchronized cancellations at each of CPU1/CPU2 ordinary + race |
| Generated differential | 60,928 comparisons over 4,352 distinct disjoint seeds, 193 expected ceiling refusals; independent seed verification |
| H71/H7/H6 | Eight H71 paired checks + drift negative; H7 signal/rebind; 14 checks at CPU1/CPU4; 21 named contracts and decoys; H66 12 process cases; whole ordinary, vet/build and Linux race suites passed |
| Deliberate defect controls | All eight actual COV.1 disposable defects detected and restored; directory byte comparison passes |
| Rollback | exact maintained-base checkout and exact combined-tree restore in disposable copy |
| Additional same-manuscript integration witness | Five independent exact CLI observations, described below |
| Runner exclusions | Linux rejected by Fold wrapper; wrong pin and output within source rejected |

The additional same-manuscript fixture was separately executed against the
same checked executable hashes. The maintained base correctly refuses the
new explicit FRACTION-to-TEXT source at CHECK; the combined full source
checks, and its canonical MAIN prints -3/4 and -5. Explicitly selected
ordinary INTEGER Runic WORK computes -5 without executing MAIN, while
selecting MAIN through Runic still refuses. This was a separate supplemental
test of the unchanged qualified binary, now included in the Fold wrapper
after the full procedure. Linux reproduction and the supplemental witness can
be repeated using the two explicit commands below.

No runtime source changes occurred during qualification. The final Linux
runner marker is `INTEGRATION_III_COMBINED_LINUX_CORRECTNESS_PASS
tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a (race passed)`.
Raw evidence is archived privately. Public logs and exact safe CLI rows,
compressed generated seed logs, and deterministic digest comparisons are
retained; incidental local paths in the report/live output are redacted,
and raw encoded temporary paths or failing disposable logs are not public.

The 134 historical FR.1 process cases use the already corrected
Integration II baseline (the four qualified missing-WORK diagnostic rows
remain exact in both lanes). Exactly five intentional combined differences
are frozen: two FR.1 admissions, three COV.1 opt-in quotient/remainder
transitions, including exact C1-R010 runtime refusal. The other 129
rows must be identical. The derivation uses independent signed-magnitude
arithmetic, not captured candidate output, and compares all candidate and
baseline status/stdout/stderr bytes to frozen expectations.

The original separate physical proofs and redacted summary remain pinned to
those separate trees. No device result is inferred for this union. Private
raw device evidence and nonpublic guard-omission tests are neither copied
nor reconstructed in this package.

## Reproduction and rollback

Use a full exact reviewed research checkout containing the original published
`tools/integration-iii/fr1` and `tools/integration-iii/cov1` inputs and
this packet. The independent procedure fetches the maintained base locally,
verifies each overlay manifest, reconstructs and authenticates each separate
tree, resets only its fresh disposable checkout to the base, builds their
exact union, and runs all gates. It verifies original publication pin and
candidate source identity at completion. No package installation, network
fetch, remote write, real side effect or timing campaign occurs.

Linux counterpart:
```bash
PIN=REPLACE_WITH_EXACT_REVIEW_PUBLICATION_COMMIT
W="$(mktemp -d "$HOME/sic-integration-iii.XXXXXXXX")"
sha256sum -c tools/integration-iii/combined/INPUT_MANIFESTS.sha256
bash tools/integration-iii/combined/reproduce.sh "$PWD" "$PIN" "$W/results" linux
python3 tools/integration-iii/combined/coexistence.py "$W/results/baseline-cli" "$W/results/candidate-cli"
```

On native physical Android ARM64 with Go 1.26.4, CGO=1, Python 3.11+
and existing Termux build utilities:

```bash
PIN=REPLACE_WITH_EXACT_REVIEW_PUBLICATION_COMMIT
test "$(git rev-parse HEAD)" = "$PIN"
W="$(mktemp -d "$HOME/sic-integration-iii-fold.XXXXXXXX")"
bash tools/integration-iii/combined/fold.sh "$PWD" "$PIN" "$W/results"
echo "REPORT: $W/results/report.txt"
```

The destination must be new and outside the source checkout. Expected
positive terminal marker:
`INTEGRATION_III_COMBINED_ANDROID_ARM64_CORRECTNESS_PASS tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a (race not run)`.
The wrapper additionally requires the five same-manuscript witnesses and emits `INTEGRATION_III_COMBINED_FOLD_PROCEDURE_COMPLETE (race not run)`. Linux is separately qualified with Linux race enabled. Android race is not
performed. Any nonzero exit, absent marker or changed source identity is not
a pass.

Rollback is rehearsed only in a disposable copy by checking out the exact
maintained base/tree and restoring the exact union/tree. The original
maintained checkpoint is unchanged in Git history. No force update,
main merge, public branch creation or independent physical reproduction of
this combined tree was performed here.

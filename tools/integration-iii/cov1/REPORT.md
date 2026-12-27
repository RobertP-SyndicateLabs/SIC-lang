# COV.1 separate Integration III candidate — Linux correctness gated

**Disposition: PASS for separate candidate review.** Not merged. Not combined
with FR.1, COV.2 or any other experiment. This does not enable automatic Runic
selection or alter canonical execution. Physical Android qualification of
this exact rebased tree is outstanding; no performance campaign was undertaken.

## Exact source and scope

- Integration II maintained parent: `30230221b2756b8c6f06f5acd48bf062596802d5`
  (tree `2f9f266fabee4aeafc204e3889376724c6423269`).
- Local COV.1 candidate: `b8a61834f77cde943ee6e38ca018c6a2b6240614`,
  tree `4553684569eef609f65f02329392fa81b768e3e7` and only one parent,
  Integration II. A separate Linux wrapper replay reconstructed the exact same
  tree at a different local commit. Tree identity, parent and changed-file
  SHA-256 values were rechecked.
- The exact qualified original COV.1 overlay is public at
  `d3dbdc51f7e88747a07357f4d1a82cf676c1920d`,
  `tools/benchmarks/runic/cov1`. Its physical Android witness is public in
  the redacted four-gate report at
  `493c242b44867bc50a5d1014fa1d623f2ff97994`,
  `tools/integration-ii/fold-results`. That older physical witness does
  not replace physical qualification of this new integration tree.
- Rebase applied cleanly; 13 changed files (603 additions, 11 deletions,
  plus the exact frozen compressed binary fixture). 9/13 changed files are
  byte-identical to the qualified original. Remaining four are the codec's
  explanatory comment (not executable), PR3-overlap lowering and differential
  tests with both changes preserved, and merged documentation. See REBASE_AUDIT.csv.
  No other source or fixture changes. COV1-INTEGRATION.patch contains only
  changed tracked paths; additions/ contains the unchanged COV.1 test and
  four fixture files. CHANGED_PATHS and CANDIDATE_CHANGED_FILES.sha256
  identify the exact candidate.

Runic admits exact ordinary INTEGER quotient and remainder only inside its
existing explicitly selected named non-contextual INTEGER WORK subset.
Quotient truncates toward zero, remainder has the dividend sign, division
by zero preserves C1-R010 and the source span, and MinInt64/-1 promotes to
exact +2^63. The existing canonical quotient/rem helpers and integer result
adapter are reused. No new charge or poll, effect, grammar, call, protected,
ephemeral or FRACTION coverage. Whole-source CHECK precedes selected WORK
admission; the corrected PR3 missing-name host diagnostics remain intact.
Existing private record format v2 and numeric IDs 28/29 retain exact
regeneration, independent decoding, source fidelity, structural/cycle checks
and ownership. Old v1, unknown kinds (including 24–27), malformed or stale
streams are refused; this is not a public serialization format.

## Observed qualification

Linux AMD64, native Go 1.26.4, CGO=1, Python 3.12.16. Reproduction from a
disposable local source checkout, no remote writes. PGO disabled for directed
focused checks, deep differential replay, explicit CLI build and trace replay;
maintained H7/H6 unchanged (no default PGO profile in source tree). Bounded
GOMAXPROCS=2, with separate one/two-processor synchronized cancellation and
maintained one/four-processor H7 checks. Individual test elapsed values in
logs are not performance comparisons.

| Gate | Actual result |
| --- | --- |
| Independent fresh Python arithmetic on frozen pairs | 2,409 exact; 361 matrix, 2,048 seeded, 202 zero pairs, 65,536-bit maximum |
| Directed fingerprint/API and arithmetic oracle | 4,818 cases: 4,414 successful operator results, 404 expected zero refusals |
| Budget/cancellation/competing cutoffs | 1,979: 28 success, 26 zero, 5 numerical limits, 1,263 cancellation, 657 budget |
| Malformed/meaning-altering admission | 319 rejected, 55 independent fidelity rejects, 36 structural rejects |
| Concurrency and ownership | 256 concurrent calls, wide immutable literal ownership and submitted record/position mutation controls |
| Repeated real synchronized cancellation | 80 ordinary + 80 race, 1/2 Go processors, beyond focused/full suite |
| PR3 generated differential replay | 4,352 disjoint distinct seeds, 60,928 comparisons, 193 expected INTEGER ceiling refusals; existing generated subset, not a division generator |
| Maintained H7/H6 | 14 integrated tests at each CPU=1/4, 21 named domains, 12 CLI cases, full regression/vet/build/full Linux race passed |
| Process CLI parity against Integration II | 107 exact old pairs, no differences (96 H62 plus 11 direct host/selection checks including all four PR3 missing-name witnesses) |
| Actual new Runic division/remainder CLI | 20 new cases with Python expectations, all old-subset refusals, signed/zero/wide, canonical default, budget and real cancellation |
| Historical CLI and policy gates | 56 exact historical pairs incl 14 refusals, 6 independent row-budget limits; H71 and H7 signal/restore |
| Old maintained preview live CLI | budget refusal and asynchronous SIGINT observed (130, C1-R018, no stdout) |
| Historical independently specified CLQ oracle | 6,157 exact replay matches |
| Actual ordered execution prefixes | 1,979 traces, 116,652 equal events; 1,589 binds, 2,773 commits, 336 lifetime clears |
| Archived deterministic bytes | actual oracle, prefix and ordered-trace JSONL identical to the previous qualified public COV.1 files |
| Actual disposable defect controls | all eight detected; restore verified by comparing fresh exact source copy |
| Artifact integrity | candidate and baseline binaries checked against recorded hashes; exact candidate tree and files reauthenticated |

This independently retained all maintained generated and source-selection
tests. No skipped unsupported feature has been made executable. The only
new execution capability is the previously qualified ordinary INTEGER
quotient/remainder.

## Evidence and reproduction

Reproduce via README.md. The unchanged runner was exercised end-to-end
in a fresh local publication-shaped checkout whose archived Integration II
main reconstructs the same candidate tree. It verifies its exact supplied
publication pin (replace that with the reviewed public commit when available),
all overlay hashes, exact candidate tree, invokes H7/H6 and focused tests,
deep generated replay, actual CLI checks and original deterministic trace
comparison. The negative/instrumented copies are disposable, not the
candidate; candidate source and binary hashes reauthenticated afterward.
The newly added report and observed evidence were kept separate from the
procedure validation source manifest; the final stage manifest covers both.

The frozen data and archived oracle/prefix/trace JSONLs are exact unchanged
public research artifacts. The new `linux-evidence` directory includes
actual observed H7/H6, generated subtests, CLI/trace/cancellation/defect
records and redacted wrapper log, and independently recomputed deterministic
byte hashes. Generated subtest logs are compressed losslessly; actual
process records are represented by exact status/stdout/stderr equality
flags, labels and exit statuses rather than raw hex strings which encode
temporary paths. Incidental absolute paths in the local wrapper and
live-preview logs were redacted. Private original observed output/JSONLs
remain archived separately. The independent frozen Python re-evaluation
script and result are in evidence/. The original COV.1 arithmetic data
can be audited without model trust. These are finite correctness tests,
not a formal general compiler correctness theorem.

No pushes, PR, maintained-tree edits, branch protection change or production
adoption. No new physical Android run and no claim of Android race
qualification. No changes to existing historical evidence or automatic
execution strategy. Obtain independent review and physical qualification
of this exact candidate tree before any separate Creator decision to merge.

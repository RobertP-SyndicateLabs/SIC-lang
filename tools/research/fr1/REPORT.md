# FR.1: Explicit exact FRACTION realization

**Research candidate, not adopted.** The maintained main checkpoint is
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`
(tree `f78f1296a194f6fb205e61b4d47adcc7d8680825`). This isolated overlay
contains the exact patch previously qualified on Linux AMD64 with Go 1.26.4.
Original local candidate commit `702c278955381060b6b069a77b26b876ac33d21b`
and candidate tree `a66025898d1e195da421942d13ba2e3e8a475441` are
pinned as historical identities. The reconstruction commit may differ,
but its parent and entire candidate tree must match. No source or runtime
change is activated by publishing this directory.

## What it does

Explicit `TEXT(fraction)` returns signed canonical ASCII numerator, slash
and positive denominator, reduced to lowest terms. For example:

```text
-6/8 -> -3/4
0/3 -> 0/1
6/2 -> 3/1
```

Whole FRACTION retains "/1"; this differs from explicitly converting it to
INTEGER and realizing that INTEGER as text. No approximation, new spelling,
grammar, implicit coercion, inverse parsing or native typed JSON FRACTION
representation. Ordinary TEXT can already be transported as a JSON string;
explicitly serializing `TEXT(f)` does not create a rational-domain encoder.
The existing TEXT(INTEGER) route and canonical diagnostic identities remain.
For accepted normalized owned components of at most 65,536 bits, at most
19,729 decimal digits each plus a possible numerator sign and slash yield
39,460 bytes, below the ordinary TEXT ceiling. This does not guarantee
timing, peak memory, constant-time behavior or full noninterference.

The extension uses existing checked source, normalized fraction constructors
and existing exact realization, with independent diagnostic and domain
metadata. Protected fractional dependencies remain excluded. No changes
to numerical bounds, logical charges, lifetime checkpoints, commit,
observation metadata, ownership, Runic dispatch, or CLI default selection.
The private raw descriptor path is not a public importer or independently
verified arbitrary malformed-memory representation.

## Previously observed qualification

Original selected Linux evidence is in `evidence/linux-original/`;
all included historical evidence files are unmodified byte-for-byte.
All fixtures are synthetic, not production or private data.

| Gate | Observed result |
|---|---|
| Independent GCD, sign and decimal oracle | 1,308 cases (1,117 inline, 191 expanded, 2 reaching 39,460 bytes) |
| Transport and refusal cases | 18 pass |
| Budget and lifetime-prefix behavior | Four budget cutoffs; six mutation polls and all seven cancellation-prefix positions tested |
| Protected-preservation qualification | Ten synthetic source refusals; no output; additional private ownership/defense tests passed |
| Concurrent ownership and collective restoration | 32 independent executions, 64 CHOIR captures, 12 failed collective controls |
| Historical process differential | 134 exact process comparisons; 132 unchanged, two intentional TEXT(FRACTION) admissions |
| H62 historical contract | All 48 existing outcomes retained; no historical deletion or renaming |
| Diagnostics | All 53 existing identities retained and source registry reconciled |
| H7/H6 | Full Linux regression, vet, build, process and live signal checks, full Linux race pass |
| Prior isolated source-mutation sensitivity controls | Six caught; exact details and weakened variants retained privately, not distributed |

The first exploratory focused run had a fixture grammar typo and an
incorrect helper reference; the focused suite was corrected without
changing the qualified production behavior. The earlier unqualified
patch and raw exploratory failures remain in private archival evidence.
No original evidence was silently rewritten. The public subset excludes
the private design packet, local incidental metadata, weakened-safeguard
scripts/diffs and raw failure evidence. The public patch includes the
unchanged qualified candidate, its ordinary synthetic tests and existing
guard-preservation tests. The public runner intentionally does not
re-execute the six private source mutations. The source-candidate tree
is exact nevertheless.

## Reproduce: pinned public overlay

Prerequisites: Git, Go 1.26.4, Python 3, Bash, sha256sum and standard shell
utilities. Obtain the exact published overlay commit and full history
from the public repository, verify the pin and run from a disposable
checkout. Keep the output directory outside that checkout. The runner
verifies every checksum, reconstructs the exact candidate from the
pinned maintained source, runs focused tests, exact CLI parity against
the archived 134 comparisons, the runnable example and the maintained
H7/H6 runner. It records the full raw local results and binary hashes.
The original candidate commit's hash need not equal the reconstruction
commit; candidate tree identity must be equal. Linux enables race
detection by default; set SIC_RACE=0 for non-race Linux procedure tests.

On Termux on physical Android ARM64 with Go 1.26.4 and the exact published
overlay checked out, substitute the actual full reviewed overlay commit:

```bash
PIN=REPLACE_WITH_EXACT_PUBLISHED_OVERLAY_SHA
test "$(git rev-parse HEAD)" = "$PIN"
W="$(mktemp -d "$HOME/sic-fr1-fold.XXXXXXXX")"
bash tools/research/fr1/fold.sh "$PWD" "$PIN" "$W/results"
echo "REPORT: $W/results/report.txt"
```

Do not use a moving branch name as the pin. The output directory must not
already exist. The script does not change main, contact external services
beyond any setup you perform, install packages, push, or merge; the
candidate is built only in the disposable output directory. Retain the
results privately and share the report for independent review. No
physical Android run has occurred yet and Android race is not performed.
The positive terminal marker is
`FR1_ANDROID_ARM64_CORRECTNESS_PASS (race not run; no performance qualification)`.
A nonzero exit, missing marker or changed tree is not a pass.

## Public-procedure validation

The final public procedure and exact patch were successfully exercised in a
disposable Linux AMD64 checkout (Go 1.26.4, non-race). It reconstructed the
exact qualified candidate tree, passed all focused cases, reproduced the
134 archived CLI comparisons and sample output byte-for-byte, and completed
the maintained H7/H6 gate. The Android wrapper refused Linux, and the
runner refused a wrong pin and an output inside the source checkout.
These results are documented separately in
`evidence/linux-procedure-validation/`. They are not physical Android evidence.

## Disposition

A narrow correctness-qualified Linux research candidate, eligible for
independent review. Physical Android qualification, maintained adoption
and performance characterization remain distinct gates. Do not merge,
automatically dispatch, or extend this into other domains based on
these finite witnesses.

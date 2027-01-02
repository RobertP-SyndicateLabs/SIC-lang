# COV.5 — exact FRACTION in independently admitted typed Runic

**Isolation:** local candidate on exact Integration IX main. No remote writes,
merge, default dispatch, new syntax, externally submitted records or physical
device run. This is bounded research, not general numerical-language or
compiler certification. Exact Linux ordinary, full race and focused race qualification passed.
Full H7/H68 completion is recorded in evidence/h7-race.log.

| Identity | SHA |
|---|---|
| Maintained base | `614f54126fe32f0f36cdc6933395a2702ff63637` |
| Base tree | `0ba90bf28df4f0129e211b371dc56841a6611012` |
| Prebind | `eb51adeab6bd12dcb72b7f4c09a65a0079c23163` |
| Prebind tree | `c825939b7955913b34253136865ecb19cb4112fc` |
| Exact candidate | `eed00a6f0612fb8cc2b970c6b4e05924c20b1995` |
| Candidate tree | `5465c3631571723aa19f09e67becc820c2467e8a` |

16 paths, +3,142/-128. The separate v5 research implementation derives its
structure from v4; this deliberate source isolation preserves v3/v4 files
byte-for-byte but incurs duplicate implementation maintenance. The only
shared runtime change is a nil-by-default explicit dispatch branch in the
canonical invocation boundary and explicit CLI selection. Canonical grammar,
fraction arithmetic primitives, v3/v4 source/record/evaluator and their CLI
routes remain unchanged. H60/H61/AIC identity files are rebound and no
diagnostic code or meaning is replaced.

## Admitted boundary

`sic runic-fraction-research <file.sic> <WORK> [typed arguments ...]`
independently admits a complete canonical source and selects a bounded
ordinary (nonsealed, noncontextual) named acyclic WORK, not MAIN. The host
uses integer and Boolean spellings as before; FRACTION accepts signed decimal
pairs (e.g. -6/8), with no whitespace, noninteger components or zero
denominator. Each component is parsed within the 65,536-bit INTEGER ceiling;
the pair length is bounded, denominator positive and reduced result exact.
The host spelling is not manuscript syntax.

FRACTION construction `FRACTION a OVER b`, exact whole `INTEGER(f)`, unary
minus, arithmetic + - * /, and six same-domain comparison operators are
represented by distinct v5 numerical opcodes 41..53. INTEGER and BOOLEAN
retain distinct stack domains. Parameters, local bindings, mutation,
branch-local slots and by-value nested WORK capture all retain their
checked types. Independent numeric decoder and source matcher verify the
source digest, WORK identities, operands and exact source spans; typed
flow checks validate stack joins, scoped access, return/capture and staged
call regions; independent closure check and exact regeneration are required.
The evaluator uses the existing canonical numeric primitives for exact
arithmetic and reduction and the common execution lifetime and invocation
boundary. Thus these comparisons prove finite correspondence, not an
independent proof of those shared arithmetic implementations.

The same C1-R001 reduced-component ceiling, C1-R010 division-by-zero and
C1-R003 exact-conversion refusal, source span and logical charge/poll ordering
are preserved. Arithmetic intermediate cross-products may be wider than
stored components; the retained reduced result must meet the existing bound.
There is no automatic numeric mixing, FRACTION remainder, TEXT decimal
conversion, TEXT/BYTES/collections, recursive or effectful WORK, protection,
ephemeral/contextual/sealed/altering WORK, general observation renewal,
arbitrary external effects, external record interface or automatic fallback.
AIC remains static CHECK only.

## Focused and independent evidence

Go 1.26.4 Linux AMD64, CGO=1, Python 3.12.16. Focused ordinary (5.535s) and race (33.972s) tests passed;
H7/H68 all five packages ordinary and race passed (compiler 93.793s
ordinary, 220.370s race), with exact candidate identity and race=1. Each budget/cancellation observation compares the complete named
outcome including result or error code, exact cause/span/source, step/poll
counts, invocation accounting and absent output.

- Mixed typed branch/loop/WORK composition: 96 independent rational model
  outcomes and 103,254 exact canonical budget/cancellation observations.
- Four arithmetic and six comparison operators over signed, zero, normalized,
  compact-limit and expanded values: 640 exact rational model outcomes,
  3,356 canonical prefix observations.
- 11 wide/failure witnesses: construction, negative denominator, 65,536-bit
  negation, exact/nonwhole extraction, zero divisor, reduced component overflow,
  cancellation by reduction, wide comparison and short-circuit skip/execute;
  989 exact canonical prefixes.
- 64 generated manuscripts, 576 exact model/canonical comparisons; 64 concurrent independent calls.
- 955 corrupted submitted record/header/type/flow controls refused; five
  canonical-valid excluded profiles and three canonical-invalid exact errors;
  reciprocal v4/v5 version/policy refusal. Supplemental protected, temporary,
  sealed and caller-alteration source controls: 4/4 canonical valid, v5 refused.
- Prior v4 profile replay on v5: 18 mixed cases, 29,488 exact budget/cancel
  prefixes, typed Boolean shapes, 681 header/record mutations, 658 direct
  malformed flows, v3 exact comparison, 128 generated manuscripts and 1,152
  independent truth/model results. Original v4 route remains in full regression.
- Nine deliberately compiled faults detected: reversed constructor, omitted
  exact extraction lifetime poll, negation replaced by identity, subtract as
  add, divide as multiply, equality inversion, omitted compare lifetime poll,
  mixed fraction/integer equality flow, producer wrong add opcode (independent
  matcher refusal). No compile failures counted.
- Actual admitted numeric witness: two WORKs, 199 records, all 13 added opcodes.
  Test-only export performs real independent admission and executes named
  root (44/15); independent Python verifies the exact source hash, typed
  shape, operand/record fields, canonical literal representation and byte
  offsets/line/column of every span. Raw JSON 28,718 bytes, SHA-256
  `739b2eadf9afb012c5f27893e9a9393e18f5414cef4414b29c5c25518dce3c11`.
  Not a public loader or a full semantic proof of the record stream.
- CLI: 40 exact process cases versus Python Fraction and ordinary canonical
  source (including 1 division refusal), three legacy route refusals, six
  malformed host pairs and AIC nonexecution. A normal MAIN remains normal.
  CLI rows SHA-256 `e92b77ec7fa7addf2a113315868889554c020a043fade6eaf83da98053f4eac1`.
- H60 exact inventory: all 53 code identities preserved, two reviewed C1-R003
  references and one C1-R018 reference added for the isolated evaluator,
  36 H61 source fingerprints. Local build, vet and registry check pass.
- AIC: 135 source authorities, 31 static identities, 123 direct process
  comparisons (42 pass/81 canonical refusals), 57 malformed/stale/unsupported
  controls. All 180 IX response objects preserved exactly after removing
  only baseline commit/tree/manifest identity; 180 schema rows and six
  negative schema witnesses pass. Manifest SHA-256
  `a479ff529e1c52f0c3241a1e3005a9b46efec147e6565b33db507603c4290e40`;
  rows SHA-256 `ba5207766c7f72fdaec9bebab90095854ba22f0f3e783859960d41708f1c832e`.

## Reproduction and limits

Separate checkout exact reconstruction by indexed prebind/binding patches and
raw commit objects passed. Full patch and source inventory also supplied.
`bash reproduce.sh <repo-containing-base> <new-results-directory>` verifies
the packet manifest, reconstructs that exact tree, then runs build/vet,
focused/oracles, historical AIC parity, H7/H68 and Linux race/mutation controls.
Reproduction wrapper syntax checked; qualification components were executed
directly on the exact candidate, and the separate patch/commit reconstruction
was executed. No claim that the composed wrapper was independently rerun on a
second Linux host.

Physical Android (Go1.26.4 ARM64) uses `bash fold.sh <repo> <new-results>`.
It reproduces correctness, exact deterministic CLI/AIC and admitted-record
streams, ordinary H7/H68 and supplemental authority controls. It explicitly
does not establish Android race or Linux compiled mutation coverage. JSON
schema validation is conditional on Python jsonschema availability.

The 53 diagnostic and 135 authority commitments are specific to the exact
single-track tree; any integration/consolidation must rebind and requalify
those identities. There are no performance claims and no general guarantee of
resource safety, freshness, capability authorization, portability, or complete
source/target refinement.

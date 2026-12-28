# AIC.1b — Integration III requalification and matched-feedback design

## Disposition

Isolated research only. The previously qualified local read-only AIC.1
capability-discovery and CHECK protocol is rebound to the Integration III
commit `5799f03faa4d7e4491b0a76b1af3b824d3070f25`, tree
`a8d0c3141fdcef23e1568e30e0c44c27472c588a`. Maintained source, grammar,
CLI, evaluator, native Runic admission, authority, automatic selection
and main are untouched. The complete prototype copies validated source
bytes into the same canonical.Check call as maintained
`sic analyze --canonical <file.sic>`. No execution, server, automatic
dispatch, language translation, repair recommendation or model call.

The former research pin was Integration II
`30230221b2756b8c6f06f5acd48bf062596802d5`, tree
`2f9f266fabee4aeafc204e3889376724c6423269`, public AIC.1 source
`bb6e4fdc11b0abb1c700208544fb4efa44720302`. Its old evidence manifest
was verified before staging. The 19 changed maintained paths are
preserved in evidence/baseline-diff.tsv. The sole change inside
canonical/ is the FR.1 validation branch admitting FRACTION operands
to explicit TEXT realization while preserving previous wrong-domain
behavior. All executable wrapper source bytes other than exact baseline
commit/tree constants match AIC.1. No new protocol version is required:
same sic-aic/1 envelope and response semantics, with exact changed
baseline, tree and manifest digest commitments. Both JSON schemas bind the
new identities. Previous clients must rediscover capabilities rather
than use old hashes. Explicit old commit, old tree and old manifest
requests each refuse with stale_capabilities.

## Capability fidelity

Manifest SHA256:
`368609bb02dd8ae3331d2b2f829744af535ecb19da3380aa33045d976f07704b`.
H61 registry SHA256
`186af773af1897425ec1e205e21d6fd933e0bae924990294e76f23d42c58f7e7`;
H60 source registry SHA256
`841231de6c2b83757b52c401f0c0901541fd5cc46032c898a9c32770efadab37`.
53 registry identities, 31 static CHECK identities (7 lexical, 7
structural and 17 semantic), all 29 registry source fingerprints, and
11 individually fingerprinted capability authorities verified. No static
diagnostic identity changed; the updated runtime registry is not falsely
exposed as CHECK coverage.

- FR.1 explicit normalized TEXT(FRACTION) is now an implemented
  Integration III language capability, including zero 0/1 and whole /1.
  No implicit conversion, typed JSON FRACTION, or automatic decimal
  approximation. Explicit JSON transport of ordinary TEXT is supported
  without native rational identity. The H62 markdown still says
  "candidate (not adopted)" in its historical FR.1 section; that stale
  disposition is superseded by the exact maintained source and
  Integration III qualification, not silently edited by AIC.1b.
- COV.1 ordinary INTEGER quotient and remainder are now supported in
  explicitly named, ordinary unsealed noncontextual Runic WORKs;
  signed quotient truncates toward zero, remainder follows dividend,
  zero-divisor runtime refusal remains. 65,536-bit integer ceiling,
  512 slots, 4,096 operation records, existing per-invocation limits,
  and no silent canonical fallback remain. Named invocation does not
  execute MAIN or reproduce caller authority. Nested WORK, protected,
  ephemeral, sealed/contextual, non-INTEGER, compound logic and effect
  restrictions are unchanged. No prototype operation invokes Runic.
- Experimental candidates are not claimed as maintained capability.
  A CHECK pass is not execution admission, runtime safety, mathematical
  correctness or authorized consequence.

## Qualification — Linux AMD64 Go 1.26.4

| Measure | Result |
|---|---|
| Direct canonical.Check comparison | 3,133 exact (223 pass, 2,910 refusal) |
| Corpus | 45 tracked manuscripts, 3,072 deterministic byte mutations (2,048 historical, 1,024 focused new FR.1 expression), 1 valid FR.1 mutation base, 15 boundaries |
| Distinct direct diagnostic identities observed | 19 (not exhaustive reachability) |
| Actual canonical CLI process comparison | 91 exact (20 pass, 71 refusal) |
| Malformed/stale/unsupported process controls | 41 |
| Historical process evidence | all 113 rows identical after removing only baseline_commit, baseline_tree, manifest_sha256 |
| Current deterministic process rows | 132; decoded SHA256 1e692c31cb751445a24b7433917931506d8f3c35001b445659a1bbf0ee21ae13 |
| Independent JSON Schema 2020-12 validation | 132 response rows, valid request, 6 negative shape controls |
| In-process I/O/limit controls | read/write errors, partial write, bounded output, discovery |
| Full ordinary repository regression | PASS |
| Go vet | PASS |
| Focused prototype Linux race | PASS |

Direct tests compare actual canonical.Check against the wrapper with
full exact byte offsets, start/end lines/Unicode code-point columns,
first diagnostic code and message, successful work count, status,
source and capability commitments. The process comparison uses actual
maintained static CLI, including exact start coordinates, work count,
diagnostic message/code, stdout/stderr and exit status. Historical
rows have no unexplained semantic drift; prior duplicate case labels
are compared as a multiset of complete normalized rows, not overwritten
by a dictionary keyed by labels. Two COV.1 tracked specimens and 14
new focused FR.1/COV.1 cases account for the 16 new source comparisons.
The 3 new stale controls independently test the old actual commitments.

The new explicit negative/whole/zero fractions, explicit JSON text,
static division and remainder examples pass as expected. Raw/typed
fraction JSON and implicit concatenation are refused; static CHECK of
a zero divisor or nonwhole runtime INTEGER conversion passes, as
expected. This confirms scope boundaries, not runtime outcome correctness.
FirstLight client returns work_count 2 and no arithmetic result.
No SIC program is executed by the prototype demonstration or comparison
harness. The maintained full test suite independently exercises runtime
behavior, which is outside the read-only tool.

## Protocol and privacy

The AIC.1 source transport and safeguards remain: one strict ASCII JSON
object, EOF, exact string field set, no duplicate or unknown keys,
canonical padded base64, source hash and baseline/tree/manifest binding.
6 MiB request, source 4 MiB + 1 byte (the extra byte permits the native
parser limit refusal), 64 KiB response, 4096-byte message cap. Unexpected
or unknown diagnostics are tool errors, not fabricated source refusals.
Full exact canonical diagnostic spans, fixed synthetic source label,
no path/command/URL/execute option. No request-level host actions.

The canonical source diff introduces no arbitrary source diagnostic text.
10 synthetic source-sentinel witnesses (8 replayed, 2 new FR.1
wrong-domain and unknown-reference cases) do not leak source sentinel
or host path in tool stdout/stderr. This is finite evidence, not a
general privacy proof: exact canonical message text is data and still
preserved without redaction, and classifications, counts, positions
and hashes can disclose source-derived information. Future diagnostic
changes need independent review. Source bytes are not encrypted by
base64. Only approved source may be sent to the caller's tool.
No authentication, service or OS confinement is supplied; caller must
enforce process memory/CPU/wall-clock limits, EOF, and own permissions.
No safety oracle, exhaustive reachability or compiler/backend proof.

## Separately proposed matched-feedback stage

MATCHED-CHECK-DESIGN.md is a design only for three comparable local
static feedback adapters (SIC CHECK, Python compile-only, Go parser and
type check), equal interaction budgets and neutral presentation.
It expressly recognizes that native static coverage differs, and
proposes one initial choice/source, one check, one revision, independent
outcome grading in a separately reviewed harness, fresh frozen tasks,
balanced orders, clear tool-error/unsupported dispositions and no
hidden-test disclosure. Python and Go adapters, sandbox, and study
have not been implemented or run. No model, private study prompt, grader
or result was accessed. No preference or superiority claim.

The complete reproducible runner authenticates 550 Integration III
tracked blobs and checks unchanged source after qualification. See
README.md. No physical ARM64 test, full race suite, native execution,
performance or deployment qualification is claimed. Future capability
claims must be explicitly versioned against their maintained pin.

Fresh disposable reproduction completed independently from the frozen
staging manifest: exact 132 process rows and client response were
byte-identical, all qualification gates reran, all 550 tracked baseline
blobs authenticated before and after, and exactly three prototype files
were added. Scratch candidate Git tree
`ea3eb6bc2c9d9ba2889bde9ec4a221164119d851` (three files, 753 insertions)
is a local qualification identity, not a maintained or published ref.

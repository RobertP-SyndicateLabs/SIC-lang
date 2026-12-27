# Fleet Reserve Audit E.1a — bounded application qualification

**Disposition: PASS for the authored synthetic canonical example.**
No external data adapter, production adoption, real decisions, changes
to main, or performance claims. The supported use is a fixed, readable
offline SIC manuscript with an explicit authored row count and schema.
Pinned maintained commit e8c118f2e8ffba2c1f664214bd94b00d08883cb2,
tree f78f1296a194f6fb205e61b4d47adcc7d8680825, exact unchanged runtime.
The original private qualification archive and its complete manifest were
verified before public packaging. The public fixture file is a compact JSON
projection retaining the exact 33 qualified fixture objects and the omitted
14-case E.1b transport count; it is not byte-identical to the original full
design fixture. The three authored manuscripts, template and focused Go test
are byte-identical to the original. The Python oracle differs only in how it
reports the omitted transport count.

## Application evidence

- Three actual authored manuscripts in deliverable/: normal,
  reserve-equality boundary, and late-invalid. All are fixed instances of
  the same template, no production source changes or grammar additions.
- 30 literal/domain fixtures (14 successes, 16 refusals) plus three
  native extraction fixtures (three refusals) executed through the
  compiled public `sic run` CLI, Go1.26.4 Linux AMD64. Exact status,
  stdout, stderr, and failure source line/column matched an independent
  Python integer prefix-sum/priority-predicate oracle and the pre-existing
  design answers. All 19 refusals produced zero stdout.
- 33 distinct disposable instrumentation witnesses insert a marker
  immediately after the actual application row-allowance decrement.
  Observed attempted-row counts exactly matched the frozen expected
  counts, including failed rows and budget-before-malformed precedence.
  These intentionally produce markers and change engine costs, and are
  not the actual demo's publication behavior.
- Two supplementary native malformed source/data controls fail before
  output; one invalid JSON runtime refusal, one parser refusal.
- Nine actual intentionally defective manuscript variants execute and are
  detected: evidence bypass, cap bypass, strict reserve equality,
  reserve bypass, double debit, premature publication, validation before
  allowance, and reverse row order on two conflicting input orders.
  No parse-only mutation counts as a caught policy error.

The normal example's exact budget is 100,000 cents, reserve 20,000,
individual cap 50,000, six requests. It produces two simulated eligible,
two deferred, one limit refusal and one reserve refusal, an exact
simulated debit of 80,000, and ending balance of 20,000 cents. The
changed-reserve fixture (30,000 cents) produces an exact ending balance
of 69,999 cents. This is direct application evidence rather than an
interpreter benchmark.

## Governance and execution boundaries

The independent H63 logical-cost formula was authored from the frozen
template before the bounded executor run. Startup 108 steps, each row
78 plus classification/counter/evidence-specific costs, finish 80.
It matched the successful totals for all 14 fixtures exactly, including
844 steps for normal and 14,908 for the 128-row specimen.

- 1,207 resource-exhaustion prefixes: every permissible allowance below
  success for normal and boundary, and zero/one/mid/final two for other
  successful fixtures. Every tested limit consumed exactly the declared
  step allowance, then C1-R001, no policy output.
- Normal execution reference recorded 1,720 real lifetime poll checkpoints;
  deterministic cancellation introduced at each individual poll produced
  C1-R018, with identical pre-cancellation steps and no publication.
  All 844 real charge boundaries independently checked coincident
  cancellation and step exhaustion; cancellation took precedence.
  Private executor scope ends with invocation, so this trace does not
  claim post-publication cancellation rollback.
- 8 real context cancellation trials from a separate goroutine after
  actual executor entry (synchronized start, no fixed poll threshold).
  All refused C1-R018/no output. The deterministic prefix controls and
  live cancellation trials are separate evidence; the latter are not
  an unsynchronized physical-SIGINT campaign.
- 64 concurrent independent public API invocations, alternating two
  independently admitted sources, produced exact expected outputs.
  No prepared cache, persistent state, or shared transaction implied.
- Deliberately failing host writer shows actual C1-R007 at final SAY with
  exactly one write attempt and partial bytes "FRA". Application buffering
  is **not** atomic stdout, nor rollback of an external transaction.
- All above executor gates requalified under Linux race detection.
  Full ordinary Go suite and vet passed. Full-suite race was not repeated
  for this application-only addition; focused qualification race passed.
  Only a private test file was added to a disposable checkout. Tracked
  maintained source diff empty; no branch/ref publication.

All packets are ASCII. The exact conservative maximum length accounting
for maximum permitted decimal fields, row count and reason lengths is:
header <=65 B, each row <=61 B, summary <=56 B, END <=4 B
(65 + 128*61 + 56 + 4 = 7,933 B < 32,768 B). The actual frozen 128-row
specimen produced 5,090 B. The runtime checks LENGTH(packet)+1 before
final SAY; the +1 counts its final newline. This is a bound on the
authored application packet, not a general JSON or memory-cap claim.

## Limits and next steps

All 14 E.1b external transport cases remain explicitly unrun. No arbitrary
input can be submitted to the example: the list length must match the
separately declared count; exact object field sets are an authored
contract, checked for the sealed fixtures by the test harness. A manual
edit to N or addition of extra fields is outside scope. The independent
oracle verifies the fixed fixture sources; it is not an external input
adapter. E.1b would validate actual external UTF-8 bytes, JSON duplicate
keys/limits/count and framing, without independently choosing policy.
E.1c reader test, actual Fold qualification and CLQ.3 real application
comparison remain separate gates. No external users or devices contacted;
no human-readability or speed ranking asserted. Canonical CLI remains
the execution path; Runic does not yet implement the required complete
JSON, TEXT, and named-call functionality.

See README.md for build/run and modification instructions.
Public evidence includes exact CLI records, generated manuscript hashes,
independent oracle and test sources, ordinary/race logs, and maintained
baseline and binary hashes from the original Linux run. Generated manuscript
bytes are reproducible via the supplied fixture-only harness. Original full
archives, design materials, unrun transport fixtures and host-local workspace
information are not part of this public research preservation.

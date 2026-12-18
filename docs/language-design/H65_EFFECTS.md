# H.6e - Effects, publication, coordination and lifetime

Candidate contract at c3459c5. Each JSON source is a complete canonical
manuscript for the ordinary host API. Compare output including final LF,
terminal runtime code and named OMEN. Empty code means normal completion.
Only unordered-lines cases sort complete LF-delimited records before
comparison, retaining multiplicity. Other output comparisons are byte exact.

## Observable effects

SAY emits a line. SCRIBE includes the diagnostic prefix. Protected output
is redacted. Protected BESTOW fails with C1-R012. Missing observation
authority prevents publication of the affected reading. Prior accepted
bytes survive later failure. Writer errors preserve their cause under
C1-R007 unless the lifetime check observes termination first (C1-R018).
A host writer can accept a prefix before failing. There is no general
output rollback or retry guarantee.

## Scope and coordination

The EPHEMERAL predecessor is restored before matching OMEN recovery and
on normal exit. An unrelated OMEN and arithmetic failure escape the tested
handler. WEAVE invocation effects occur in source order and failure stops
later invocations. Earlier captures remain available. CHOIR joins its
workers before collective publication. A failed group withholds captures
even when worker output is visible. Writes are synchronized with no
general source-order guarantee. Among ordinary named failures in these
probes, source order selects the reported failure. Host termination and
resource precedence are separately covered by existing coordination tests.

## Service ownership

Ordinary execution rejects ALTAR without an owner before MAIN effects.
After activation, the host retains the service handle even when MAIN
raises an OMEN. The loopback probe exercises the frozen registration
snapshot, generic private and failed responses, a following successful
request, and explicit shutdown. Cleanup also runs on assertion failure.

## Limits

The JSON corpus covers manuscript behavior. Separate Go probes exercise
partial writes, cancellation, frame visibility and actual host ownership.
These checks preserve historical freshness and reachability safeguards.
They sample scheduling and cancellation boundaries. They do not prove
race freedom, physical timing equivalence or all possible interleavings.
No syntax, runtime policy, retirement or branch adoption change is made.

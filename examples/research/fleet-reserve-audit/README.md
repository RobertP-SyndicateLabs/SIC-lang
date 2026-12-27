# Fleet Reserve Audit — E.1a experimental example

**Simulation only.** This is a runnable, offline canonical SIC example.
It does not manage a fleet, authorize a purchase, make a vehicle safety or
maintenance decision, move funds, contact a server, inspect your device, or
write a financial record. All inputs are fictional public data. It is not
a production financial or fleet-management application.

## Try it

Requires Git, Go 1.26.4, and a shell. Python 3 is required only for the
optional qualification script. Build the maintained SIC executable from its
pinned public source:

```sh
git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git sic-e1a
cd sic-e1a
git checkout --detach e8c118f2e8ffba2c1f664214bd94b00d08883cb2
go version
GOTOOLCHAIN=local GOWORK=off go build -pgo=off -o sic ./cli
```

Use the `deliverable` directory of this research example from the pinned
research checkout (not the maintained checkout). Replace the absolute path
below with that directory:

```sh
DEMO=/absolute/path/to/research/examples/research/fleet-reserve-audit/deliverable
./sic run "$DEMO/FleetReserveAudit.sic"
./sic run "$DEMO/FleetReserveAuditBoundary.sic"
./sic run "$DEMO/FleetReserveAuditLateInvalid.sic"
```

The first command returns exactly:

```text
FRA1|SIMULATED|100000|20000|50000|128|6
ROW|1|30000|TRUE|SIMULATED_ELIGIBLE|70000
ROW|2|12000|FALSE|DEFER_EVIDENCE|70000
ROW|3|60000|TRUE|REFUSE_LIMIT|70000
ROW|4|50000|TRUE|SIMULATED_ELIGIBLE|20000
ROW|5|1|TRUE|REFUSE_RESERVE|20000
ROW|6|1|FALSE|DEFER_EVIDENCE|20000
SUMMARY|6|2|2|1|1|80000|20000
END
```

The fictional $1,000 budget admits $800 of requests while retaining the
mandatory $200 reserve. Two requests are deferred for incomplete evidence,
one exceeds its individual $500 cap, and one would breach the reserve.
The boundary specimen demonstrates equality at the reserve. The late
invalid specimen refuses with `C1-R008: OMEN: row_range`, exit 1, and no
stdout, even though an earlier simulated row had been eligible.

## Read and modify

The single JSON literal near the beginning of `WORK MAIN` contains the
policy and ordered requests. All money is exact integer cents. The named
`ClassifyRequest` WORK explicitly declares its return obligation
(`MUST YIELD TEXT`) and explains all four outcomes. MAIN checks the
domain, charges the declared application row allowance before processing
a row, calls the classifier, maintains balance/counters, checks the final
invariants, and publishes one complete buffered text packet.

Try making a copy of the normal manuscript and editing **only** the
number paired with `reserve_cents` from 20000 to 30000. Predict the result,
then run it. The fourth row is now refused and the fifth becomes eligible;
the final balance is 69,999 cents. The independent frozen fixture
`changed-reserve-30000` also establishes this exact result.

E.1a is an authored-source demo, not a JSON importer. The explicit
`rowCount` must equal the actual ordered list length, the object field set
must remain exactly as supplied, and each row's fields must remain typed.
Do not manually alter the count or add fields and assume completeness
validation. An external JSON transport adapter (E.1b) is intentionally
not implemented. A false evidence boolean is an explicit deferral, not
equivalent to a missing or null member. Malformed and wrongly typed
members trigger existing canonical OMENs; the row allowance is checked
before attempting to extract that row.

The FRA1 packet header is version, scope, budget, reserve, individual cap,
initial application row allowance and row count. Each ROW contains ID,
amount, evidence boolean, reason, and remaining balance. SUMMARY gives row
count, eligible, deferred, limit-refused, reserve-refused, total simulated
debit and ending balance. Complete successful output ends with END.

The row allowance is an application policy, not the engine's logical
step allowance. Canonical source admission, exact arithmetic, normal
resource bounds, host cancellation and diagnostic behavior remain
unchanged. The final SAY is one publication attempt: previous simulated
balance changes are private and non-durable, but a failing output writer
can emit partial bytes. Do not treat stdout alone as an atomic transaction;
require success status and a full END record.

Use `sic run`, **not** `sic runic`. This example requires named WORK calls,
JSON and TEXT, outside the maintained opt-in Runic subset. It changes no
language grammar, compiler or runtime. No performance or usability claims
have been made. Physical Fold reproduction and unfamiliar-reader study
remain outstanding.

## Reproduce the qualification

This public directory includes the 33 applicable frozen fixture objects,
the independently calculated Python oracle, and a disposable focused Go
test. Original Linux results are under `linux-reference/`; the later public
runner verification is under `linux-runner-reproduction/`, and the
result disposition is in `REPORT.md`.

From the root of the **pinned research checkout**:

```sh
bash examples/research/fleet-reserve-audit/fold.sh "$(git rev-parse HEAD)"
```

The script requires a clean example directory, authenticates its manifest
and the caller-supplied research revision, archives the exact maintained
baseline into a new disposable directory, and runs the public CLI fixture
comparisons, 33 row-attempt witnesses, 2 malformed inputs, 9 defective
policy variants, a direct reserve edit, focused governance tests, the
ordinary regression suite and vet. Use the exact published checkpoint
provided in the qualification instructions rather than a floating branch.
It writes the raw results locally and never pushes or modifies the source
checkout. Failed runs retain the scratch evidence. Physical Android logs
can include incidental local paths; retain privately for review.

Requirements: Termux native Android ARM64, Go 1.26.4, Git, Python 3,
Bash, coreutils (including sha256sum), and a working C toolchain for
Android CGO. The runner validates host and target, and uses PGO off.
Android race detection is intentionally not run. Linux AMD64 script
reproduction is available with a second argument `linux` (no race).
No benchmark or usability claim follows from these correctness tests.

The 14 unrun E.1b transport fixture objects and the original private design
are excluded from this public package. The public fixture JSON is a compact
projection of the original, retaining all 33 applicable cases and their
expected values unchanged. No E.1b adapter, real external data ingestion,
or new runtime feature is supplied. The Go test is stored with suffix
`.go.in` so it cannot enter a maintained Go package by accident; only the
runner copies its exact bytes to the disposable baseline.

# H.6c - Logical execution cost

Candidate contract for the canonical executor at H.6b. The companion JSON
contains complete SIC manuscripts and expected bounded execution traces.
A trace records its step allowance, actual steps consumed, output bytes and
terminal diagnostic code. Empty code means normal completion. The test
adapter runs admitted manuscripts through MAIN with a private bounded
executor. Successful cases also run through the ordinary public API.
No quota syntax or new public API is introduced.

## Unit and order

Charge one logical step on each WORK entry including MAIN, each executed
instruction and each evaluated expression node. Invocation entry precedes
the depth check. An ordinary SUMMON therefore pays instruction and WORK
entry separately, plus any evaluated arguments and the executed body.
Grouping parentheses add no node. Operand magnitude can affect resource
limits independently of structural charges.

REPEAT pays its instruction entry once plus one tick before every condition
evaluation, including the terminating false check. Charge evaluated nodes
of the condition and the executed body at their usual rates. Public AND
and OR skip unneeded right operands. For an admitted protected logical
decision with a skipped total BOOLEAN atom, charge that atom once without
executing it. Protected admission can fail before the expression entry.
Structural cost alone does not establish that an expression is total.

Each charge checks host lifetime first. An invalid or unaffordable charge
fails with C1-R001 and consumes none of that charge. Prior consumption and
prior external writes remain. Cancellation at the charge boundary is
C1-R018. Protected accounting invariant failures retain C1-R022.
Current default allowance is 1000000 steps with 128 active WORK calls.

## Coordination

WEAVE adds its instruction entry and executes its invocations in order.
CHOIR adds its instruction entry and a preparation tick for each undertaking
visited. For a valid group with R steps left and N children, child i receives
floor(R/N) plus one if its zero-based source index is below R modulo N.
Each child pays normal invocation instruction and WORK entry charges.
Unused allowance cannot be borrowed by a sibling. The parent records
actual child consumption, including failed children, after the join.

For the two-task probes MAIN, CHOIR and preparation consume four steps.
At allowance 15 the children receive six and five. LargeTask needs six
and SmallTask four. In that order they finish with 14 total steps used.
Reversing the order exhausts the second allowance after 13 total steps.
A failed collective does not imply rollback of arbitrary earlier effects.

## Scope

These are logical execution units. CPU time, wall-clock delay, allocation,
I/O volume, parser admission, Unicode processing and representation bounds
require separate measurement or rules. H.6b retains representation limits.
The fixtures cover selected control, arithmetic and coordination paths.
Physical timing equivalence, complete service lifecycle accounting and
cross-target qualification remain open. H.6d covers compatibility and
H.6e covers effects and lifetime. Existing publication policy is retained.

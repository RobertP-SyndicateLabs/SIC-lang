# R.3b.1b: lazy exact provenance

Isolated experiment on R.3b.1a, 3fab5584f4cf554949fe0a6bb6cc66700261d123.
The private admitted 16-byte records, exact per-PC span array, constants and
all existing admission/verification remain unchanged. No new representation
or source-binding authority. No runtime production changes.

The unconditional resident span copy moves into the operation paths which
actually consume it. Charges, explicit lifetime polls and publication checks
still receive the exact PC span even on success. Mutation trace paths and
failure paths fetch exact spans; pending aborted mutation captures the exact
begin span. Literal/load/bind/exit/back/jump/comparison require no span in
the verified evaluator. Arithmetic error still enters the original
integerResult helper with exact provenance: only its pure successful
valueFromInteger branch is used directly on success. No change to arithmetic,
ownership, step charges, mutation gate, guard, return or refusal precedence.

The checked source and private exact stream establish slot/index validity;
no unverified plan execution or lazy verification is introduced.

Trace-only overlay compares every PC replay against lazy execution (including
ordered slot traces, step/poll totals, structured errors, spans, return and
caller behavior), and instruments actual span fetches by kind. The timing
build contains no added tracing callbacks. Admission negative controls,
parallel execution, historical reference tests and race checks remain
separate. The timed matrix compares original Runic (0), PC (1), lazy (2);
noise executes identical PC code for all labels. Crossover additionally
includes canonical (3). The same admitted private type and preparation are
used by both PC and lazy; no memory reduction claim is made from deferred
loads alone.

# Pre-Runic reference

Use maintained source `ef70e8da56827e913befd8228362f090f64dc88d`,
tree `b212c327553c8b877734de411fd02b5c46175e29`, as the optimized
canonical reference until a separately qualified replacement is approved.
Its recorded native qualification is the Android ARM64 H.8g maintained
pass (race not run on Android). A benchmark-only commit is not a new
runtime reference. The authoritative default branch stays at Gate H
`391e294fb69601335d55c3451f3d49e74247a17c` until an explicit adoption
decision.

Keep ordinary stock compilation and the opt-in PGO lane separate.
The optional Linux/Android PGO evidence demonstrated warm gains on
specific held-out workloads, not reliable fresh-process gains. Do not
attribute a PGO compiler gain to Runic lowering. Compare plain builds
first with the same Go version, CPU, fixtures and measurement boundary;
if testing with PGO, add matched builds and training policy separately.

At minimum reproduce the policy (success plus early refusal), checksum,
exact arithmetic, governed execution, and WORK capture. Report native
fresh CLI and prepared warm execution separately. Pair runs on the
same hardware and publish both time and allocated bytes per operation.
Test exit code/stdout/stderr, exact values and refusal order, cancellation
checkpoints, resource accounting, observation evidence and publication
order. A speed gain with different permission or failure semantics is
not a faithful comparison. Preserve the canonical executor for
differential checks during Runic research.

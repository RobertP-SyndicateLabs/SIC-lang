# H.4d.7 R4 CLI and coordination contract

CLI batch cancellation remains a failure, with exit 130 for observed
canonical host cancellation (SIGINT or SIGTERM under the existing
NotifyContext abstraction). Signal-specific exit codes are deferred.
Only cancellation observed inside SUSTAIN ALTAR may become successful
termination after successful service cleanup. Activation alone does
not confer this exception. Cleanup failure remains exit 1.
Historical execution remains unchanged.

CHOIR retains collective completion, not implicit fail-fast.
Every dispatched undertaking completes or observes shared host
cancellation. Worker defects, host cancellation, resource exhaustion,
then ordinary source-ordered consequences determine failure precedence.
Capture publication follows collective success and validation; completed
external effects are not rolled back. Nested CHOIR remains serial.
A sibling failure does not independently cancel the shared lifetime.
An alternative coordination policy requires explicit semantic design.
No new grammar is introduced.

Native qualification and formatting verification passed at 8fa0728.
See H56_H4_QUALIFICATION.md for toolchains, evidence and limitations.

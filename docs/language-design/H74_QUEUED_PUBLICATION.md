# Gate H review and queued output

The independent AI review of cbda361 recommended holding Gate I. Run
50393548516 reproduced output after cancellation and after expiry for
both SAY and SCRIBE with the CHOIR lock held. Both fresh controls passed.
An earlier merge rehearsal on Linux ARM64 (50392971499) successfully
restored main and reapplied that older tree. It does not cover this fix.

A queued line is pending until host handoff. Keep the early checks.
After serialization and acquisition of the CHOIR output mutex, recheck
lifetime, historical scope and associated publication dependencies before
calling the host writer. An abort releases the lock and leaves prior bytes
intact. Blocking inside the host writer is outside this admission boundary.
There is no claim of interruptible host I/O or rollback of accepted bytes.
This change uses existing diagnostic paths and updates the reviewed bridge
fingerprint without moving diagnostic literals.

The H7 runner now requires 14 named integration tests per scheduler setting.
The queued test uses the Go mutex stack frame to confirm contention. If the
runtime format changes, failure to establish contention fails the fixture.
The H71 process pairs also require exact diagnostic bytes at the fixture
path. The native signal probe checks status and port reuse after process
exit. In-process lifecycle tests remain necessary to check explicit cleanup.

Keep H64 differences and H67 retention, historical publication and
conservative reachability. No generation cutover, promotion, grammar
adoption or public release is implied. Recheck the corrected tree before
adoption. Physical Android ARM64 execution remains separate from Linux
ARM64 and emulated Android. Human adoption approval is outstanding.

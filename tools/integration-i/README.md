# Integration Qualification I — review packet

**Historical review packet.** For the superseding decision, completed physical
qualification and Creator authorization, see the [final disposition](FINAL_DISPOSITION.md).
The original review packet itself did not authorize a merge or release. Original main
258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e and research head
1226de72ac4e476bb70347d746a0c4420374cc4b remain separate.

- I-A canonical source: dfb99ecd3c046931f5083b6b81a838176f290dc0,
  tree 042c67b335d4dc34191307c89abf3ef74e55f604.
- I-B opt-in preview source: 87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd,
  tree a961b886dc2d92a2423ec2953eeb43634daeb371, child of I-A.

The clean local source commits used in the Linux runs were 525fe84d
(I-A) and c6ff8577 (I-B); the GitHub-created commits above have the exact
same trees and respective reviewed parent trees. Different commit metadata
does not change any tracked bytes. Compilation used PGO off; source
archives and build-vcs=false test/CLI binaries do not embed the local
commit identifier. Logs preserve the original local labels.

Physical Fold reproduction: clone the public repository into a new
directory, fetch dot/integration-i and dot/integration-i-canonical plus
dot/optimizations, detach at the review packet commit and run
`bash tools/integration-i/reproduce/fold.sh "$(pwd)"` using the installed
Termux Go 1.26.4 and Python 3. The runner authenticates both full source
commits and trees, rejects other host/target combinations, never edits your
existing source checkout, performs exact default CLI and oracle checks,
native maintained suites and explicit Runic checks, and then conducts
sequential timing. Android race detection is not claimed. Preserve its
report and raw timing CSVs; the correctness marker is not a blanket
performance or production decision.

The first canonical timing attempt was stopped because a test executable
was launched from the repository root instead of its package directory.
The second attempt stopped at the result parser when Go reported an
additional MB/s metric. Both partial raw datasets and transcripts are
retained and excluded. The final reproducer uses the package working
directory and identifies metrics by units, restarting both sessions from
scratch without altering any benchmark workload or runtime.

A Linux AMD64 reviewer may run the same script with an explicit empty
output directory and third argument linux, which enables race suites and
uses a distinct Linux marker. It cannot issue physical Fold qualification.
The Android host check alone does not distinguish a physical device from
an emulator; the device owner must confirm physical execution.

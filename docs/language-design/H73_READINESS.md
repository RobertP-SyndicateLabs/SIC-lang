# Gate H integrated candidate review

H55 defines the exit conditions. Run bash tools/qualify-h7.sh from a clean
checkout with Go 1.26.4, Git and Python 3. Use SIC_RACE=1 with a supported
C toolchain for race qualification. GitHub runs that mode on Linux for
pushes to gpt/h6-qualification-* containing this workflow. Keep the
commit, tree, host and result together. A partial run grants no approval.

H.7a checks tracked Go formatting and compilation and invokes H68 for
unfiltered tests, vet, build, diagnostic registry and CLI conformance.
H.7b adds eight process pairs to the historical/canonical H64 corpus.
Each pair checks its expected status, output and diagnostic identity,
then compares both complete streams at the same path. A false output
oracle must fail. H.7c requires 13 named tests under one and four logical
processors, including cost, cancellation, ownership, live ALTAR cleanup,
publication and concurrent expiry. These samples do not prove timing
equivalence, exhaustive diagnostic coverage or universal race freedom.

## H.7d review handoff

H.6f Android evidence covers 373aaa2aa547183f261a935f890befb2bfd966ef.
Linux H.6g-h run 50385419259 covers 6089e32691e8e3972767fdcacfa3a6311699a2af.
Record fresh host evidence for the exact H.7 candidate. A reviewer
independent of the implementation should examine the oracles, H64
differences, H67 retention policy, service cleanup and observation limits,
then record a decision and unresolved exceptions against the reviewed tree.
Automated execution alone cannot provide that decision.

Keep historical publication and conservative reachability. Do not activate
generation replacement, retire commands or change grammar by qualification.
Gate I readiness remains pending native evidence and independent review.
The linguistic Creator gates and broad release require separate decisions.

Before promotion recheck all branch tips and ancestry, inspect the entire
main diff and retain a recovery ref for the approved pre-promotion tree.
If any tip diverges, requalify the reconciled tree. To abandon this isolated
candidate leave the existing branches untouched. After an approved merge
use a reviewed revert of the merge relative to its first parent, verify
the intended tree and run regression again. Never rewrite shared history.

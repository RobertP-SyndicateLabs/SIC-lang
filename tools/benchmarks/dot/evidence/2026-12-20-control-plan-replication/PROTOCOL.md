# Replicate the local-control result

Primary workload: the warm 512-row capacity policy using a checked
manuscript. Four lanes, all built from the same pinned Fold-qualified
source and the exact prior scratch overlay:

1. Maintained baseline, no overlay.
2. Trial binary with the new guard route off.
3. The same trial binary with the guard route on.
4. Trial built with the switch replaced by a compile-time true constant
   (no runtime flag). This is a shipping proxy, not an adopted runtime.

The comparisons answer different questions: (3)/(2) isolates the
shortcut in one binary; (4)/(1) tests the net effect against maintained
source, including validation metadata and resulting code layout.
(3)/(1) and (2)/(1) are supporting comparisons.

Freeze six sessions, cycling three distinct allowed logical CPUs in
the order A, B, C, B, C, A, with two sessions on each. Each session has
31 paired blocks; every timed measurement uses a new test process
with one resident benchmark, fixed GOMAXPROCS=1 and CPU affinity.
Randomize lane order separately within each block. The first block is
discarded; never discard later rows or repeat a session selectively.
In seven blocks per session also run the full-source policy and the
checksum sentinel, with independently randomized lane order.
Check exact source fingerprints outside timing in all four lanes.

Compute paired percent time differences within blocks, medians for
each session and the median of those six medians. Approximate 95%
intervals resample session groups and paired blocks within groups;
they are not an assertion of independence across cores or across
machines. Count the sessions favoring each change. A small reduction
is credible for continuing production review if both primary
contrasts favor the change in at least five sessions, both interval
upper bounds are below zero, and no measured sentinel shows clear
regression of more than 2% against maintained. Otherwise keep the
result experimental. This rule is not a test of equivalence, and a
production decision still requires independent review and native
qualification on the exact proposed runtime.

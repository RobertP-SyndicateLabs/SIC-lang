# AIC.2f — offline process-isolation and chronology witness

**PASS for the measured, bounded offline mock and synthetic collector
tests. HOLD all actual model/host trials.** Maintained baseline
b7e080f0e00a842ed3f044d5045fb80a47498fb8 (Git tree
bacfb164c2b359230796e18a3aff9630d65ecaa2); parent research
9cbba716e935b05b079730980b132f1b61b72a22 (AIC.2e). Frozen AIC.2d
experimental baseline remains 5799f03faa4d7e4491b0a76b1af3b824d3070f25.
No changes to these commits, existing study materials, runtime or host
configuration. No external model calls or actual host sessions, binaries,
skills, installation, distribution, activation or credentials accessed.

## Actual Linux process witness (not synthetic Boolean inputs)

`isolate.py` launches five harmless Python child probes via bubblewrap,
three independently separated author-ON, author-OFF and grader fixtures,
and two intentionally weakened negative controls. It constructs a fresh
synthetic disposable directory; no user data is mounted. Each child's
mount and PID namespace differs from the operator process. System Python
and standard libraries are read-only mounted via /usr, /lib, /lib64; a
fresh tmpfs and disposable HOME, cleared environment, read-only isolated
role fixture, proc/dev, exact AS/CPU/file-size/open-file/core limits and
bounded subprocess timeout are used. Only synthetic sentinels are read;
no actual secrets or hidden graders are searched. Author and grader
each see their own fixture plus the same public reference bytes. Actual
absolute host paths of synthetic peer and outside sentinels are absent
unless deliberately mounted. Reference mutation fails and parent bytes
remain unchanged. Socket creation (IPv4, IPv6, UNIX) fails EPERM under
a libseccomp-exported filter loaded by bubblewrap; no connection attempts,
traffic, provider access or DNS. The filter also blocks multiple socket
and io_uring syscalls. Operator unfiltered positive controls create a
local socket and read only the synthetic sentinel. The first intentionally
weakened child omits seccomp and exposes socket creation; the second
adds one synthetic mount and exposes its sentinel. Both violate preflight.

36 positive checks (12 per child) and 4 negative-control assertions
passed; see ISOLATION.json (redacted: no path, PID or namespace IDs).
This proves these direct operations and observed limits in this execution
environment, not exhaustive sandbox security. No resource-exhaustion stress
test, actual hidden grader, independent VM, provider-specific egress or
trusted external collector has been qualified. The runtime mount contains
general binaries; shell denial is NOT established. No untrusted code is
executed. The stronger network-namespace setup fails with permission
denied (bubblewrap NETLINK_ROUTE initialization); do not bypass this
restriction or interpret syscall filtering as qualifying provider-only
egress. Other isolation prerequisites remain unknown. No live release
gate is met.

## Capture-side adapter prototype (synthetic only)

Pinned proposed host versions retain AIC.2e Codex CLI 0.176.0 and Gemini
CLI 0.74.0. `capture.py` binds strictly typed synthetic JSONL records to
host, version, session, arm, source classification, sequential ordinal,
strictly increasing mock monotonic time, and correlation ID. Verifies
a separately supplied whole-stream digest and maps accepted events to
byte offsets/lengths and distinct line digests. This is integrity binding,
not source authentication. Real telemetry schemas and provider-context
capture paths remain unverified; model output never supplies telemetry.
UI and provider-context metadata remain distinct; OFF contamination or
explicit discovery/visibility inconsistency rejects. Unknown or missing
metadata is HOLD; repeated inconsistent observations reject. Reference
directory access is independent of skill discovery.

Gemini skill read must follow matching request, approved consent and
successful activation result; a denial or pending request cannot authorize
a read; no later consent retroactively repairs earlier events. Codex
may have N/A consent in this synthetic contract; any recorded denial still
precludes success. Missing correlation, duplicate or reordered source
record, unmatched events and unknown states fail closed. 192 metadata
matrix cells, 58 chronological cases (all 24 permutations of four
correlated events per host plus explicit controls) and 20 binding/schema
mutations passed. 270 synthetic checks, not model sessions. These are
separate from 40 measured process-probe assertions.

## Reproduction

Run `bash reproduce.sh` on Linux with Python 3, /usr/bin/python3,
bubblewrap and libseccomp (native x86-64 tested). No download or network
is required; all files are public synthetic artifacts. On a host lacking
the tested primitives the witness reports HOLD; never silently disable
a required check. Manifest authenticates the packet, not the observer.
A different environment can legitimately have different OS outcomes;
the wrapper requires the archived measured result for exact replay.
The capture matrix is deterministic.

## Outstanding gate

Before actual experiments, prospectively amend the frozen protocol,
obtain independently verified native capture mappings and explicit
host/model/config/skill hashes and operator authorization, demonstrate
real independent grader separation and provider-only egress (no model
network/shell), check broker confinement and consent correlation, and
qualify all 20 original preflight predicates with external evidence.
No live readiness, skill distribution, preference result or production
activation is authorized or established by this research.

This packet was reconstructed following loss of a temporary workspace;
the same bounded checks were rerun and the normalized results reproduced.
The archive identity is new.

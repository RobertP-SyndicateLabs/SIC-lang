# AIC.2a -- matched static checking and prospective study design

**Qualified finite local research prototype. No model calls, study results,
production integration, automated selection, deployment or skill distribution.**

## Identity

Integration III 5799f03faa4d7e4491b0a76b1af3b824d3070f25,
tree a8d0c3141fdcef23e1568e30e0c44c27472c588a. AIC.1b checkpoint
a1adec02c86fb7fe3d9723e441f98ab58bb7fcd7: the original wrapper and
capabilities are copied byte-for-byte, not rewritten. The independent fresh
build authenticated all 550 maintained blob contents and adds only two
files to its disposable Go source tree (local overlay tree
c18eb45e9149ff2b419f3ad1f04d53b2298a112a). Host checker/orchestration
scripts and Go/Python native adapters are separate. None are maintained code.

## Matched protocol

One exact single-object UTF-8 ASCII-subset JSON request, caller-specified
language, schema/version, exact SHA-256 of the local manifest, exact source
digest, canonical padded base64. Reject unknown/extra/duplicate fields,
wrong versions, stale hashes, malformed data, source and request oversize.
The trusted local controller checks the manifest-listed checker files
against SHA-256 before dispatch. Manifest includes locally built artifacts;
tool binaries are not shipped. It is not a signature, remote identity,
or protection against an attacker controlling the local manifest itself.
A one-shot process binds one output to one accepted request; response
does not echo source hashes or native messages. Status and exit code match.
All three language choices use same source size, interaction and worker
limits; support profile is explicit, not a claim of equal semantics.

SIC uses exact pinned AIC.1b CHECK, no execution or Runic admission.
Python 3.13.5 parses for explicit imports, then compiles a single unit
without running it. It does not check undefined runtime names or types.
Go 1.26.4 parser + types.Check on one package with no importer or build
scripts; default gc AMD64 size semantics and pinned language version.
Single ASCII unit, empty external/standard-library import allowlist (no
explicit imports); Go compiler directives excluded conservatively. This
narrow profile does not qualify standard-library or multi-file projects.
Dynamic import calls in Python may compile successfully, but are not
executed. No path/URL/command options from source. One common diagnostic
category and fixed synthetic label, start location only where supplied,
native coordinate units explicitly identified. No native messages,
source excerpt, arbitrary code or repair recommendation in feedback.
Native static rejection is not runtime correctness, governance or safety.

## Enforced local worker boundaries

Linux AMD64 unshare user/network and bubblewrap PID/IPC/UTS namespaces;
private /tmp, read-only /usr/lib and runtime libraries and exact approved
checker binary/script mounts, no host workspace/home. Trusted host checks
request and chooses fixed argv; no user input becomes a process option.
One core via sched_setaffinity, GOMAXPROCS=1 for Go, 10 s worker wall time,
8 s CPU time, 2 GiB virtual address-space limit, 64 open descriptors,
no core files, 64 KiB combined worker output cap, 512 byte model feedback,
1 MiB source and 2 MiB request cap. The 256 MiB proposed resident-memory
cap is NOT implemented; virtual memory bound is different, selected because
Go uses reserved address space. No cgroup/RSS cap, peak-memory comparison,
or comprehensive sandbox security proof. Trusted caller must also bound
stdin completion/EOF and isolate/rate-limit the outer host. Unshare and
bubblewrap support required; no unsandboxed fallback. Host resource
supervisor explicitly identifies timeout/output flood as resource_limit,
direct resource signals when observable, missing worker/unknown or
malformed result as tool_error. Native OOM/namespace supervisor failure
may have indistinguishable tool_error, not a language refusal. No
performance comparisons claimed.

Trusted sandbox probe: no home/workspace, fresh empty tmp, separate network
namespace identity and no default route entries observed, single core.
Timeout, flood and missing process controls passed. No adversarial kernel
or syscall escape qualification. Python interpreter hash recorded as host
evidence (not re-authenticated each invocation); exact version required.
SIC/native output observed only in private comparison process; published
rows hold fixed normalized category/coordinates, status and source hashes.
Protected-value confidentiality is not qualified here.

## Results

187 actual local controller invocations: 104 pass, 50 static refusals,
9 unsupported, 6 resource_limit, 18 malformed/stale request errors.
Synthetic public cases and expectation frozen by qualifier, with native
raw-check outcome cross-check for admitted profile cases (same native
checker APIs, not independent implementation proofs). 128 additional
independent actual checks compared with native SIC canonical CLI and
direct CPython compile (64 each; no execution), all equal. Go native
checker parity is wrapper-versus-parser/types result with independent
expected synthetics, not a separate compiler or toolchain. Native
checking accepts Python runtime undefined names, Python raising/open
calls and Go initializer panic without executing them. Import and Go
directive restrictions exercised. Exact 1 MiB accepted for all three
(SIC additional boundary witness); over-limit refused uniformly. Source
sentinel not present in model feedback. Deliberate changed checker hash
blocked dispatch; unknown diagnostic/stderr injection mapped to tool_error.
No source executed on any native checker path. Rebuilt from fresh exact
baseline with separate cold Go cache: all 187 rows, manifest and namespace
probe summaries byte-identical. Row SHA256
a1307700f721881c98e6bfc37d825f7c5defd4eea60a20e3e98d062b94c67633.
Full ordinary Go regression and vet passed; no fresh race/Android runs.
No timing, cross-platform, independent formal correctness, or preference
claims. Reproduction entry in README, plus parity.py (build CLI in separate
scratch with pinned Go) and negative.py to replay supplemental witnesses.

## Prospective study and discovery

PREFERENCE-DESIGN.md separates initial informed choice, blind discovery,
assisted competence, randomized experience-driven preference and transfer.
It requires equivalent support, independent behavioral graders and frozen
conditions; no model calls. It sketches a standards-compatible official
Agent Skill (specification consulted); no installation/real skill loader
validation, deployment, or distribution. All later actual trial prompts,
grader, sample size and environment must be separately frozen before model
calls. The previous private study was not accessed, modified or reused.

# CLQ.1a methodology and boundaries

This is a first external comparison, not a language ranking. No production
runtime source, main, or qualified Runic reference changes. Pinned R.3b.1a
checkpoint and exact tree are enforced by reproduce.sh. That setup reconstructs
the existing trace-free test-only engines on the Fold-qualified optimized
canonical source. Go 1.26.4, PGO off, GOMAXPROCS=1, CPU-pinned sequential
sessions. Exact versions and host are in ENVIRONMENT.txt.

## Two rounds

The pilot used a generic workload function with name dispatch in the loop.
It measured six terminating WORK shapes at 512/10000 and counter/nested at
zero, with separate wide ceiling lanes, complete fresh SIC admission, and
exploratory OS harness launch. Inspection identified the repeated workload
name dispatch as avoidable in conventional implementations. That would
unfairly burden Python/JS/Go in particular. Primary reruns the warm and
wide-ceiling matrix with independent per-shape functions selected once;
the SIC engines and all mathematical result checks remain unchanged.
No data silently removed: pilot is preserved and separately summarized.
No averaging pilot and primary as if they were identical implementations.

Each session uses a different allowed CPU, shuffles cell order with fixed
seed, rotates implementation order and reverses direction in session two.
Each cell has one block-zero warmup and four retained blocks per session.
Each sample runs in a separate process with calibration to at least
approximately 8 ms batch time; JavaScript additionally executes at least
50 ms of warmup at its calibrated batch size. Timing is the batch of
invocations including a result check per call, excluding process startup,
input parsing, expected-result setup and initial SIC prepared plans.
Count and duration are preserved. The measured batch can be shorter
than calibration. These short timings and imperfect position balance are
screening evidence, not certification of tiny differences. Identical
PC evaluator labels are placebo for every SIC cell. Report session splits,
ratios, and raw rows; do not subtract placebo or harness overhead.

Input alternates between n and n+1 (0 and 1 in the no-work control).
All use same named WORK mathematics, seed 2 except conditional floor(n/2),
wide 2^1024, and independent closed-form expected outputs. The SIC harness
also verifies actual charged steps and restored invocation depth. All
external invocations check the complete result, not just a checksum.
No source-code constant folding of n: it comes from runtime arguments.
C/C++ use GCC noipa on the WORK function to keep the invocation boundary;
Go noinline. Compilers may optimize or even eliminate mathematical loops
within functions (see native-asm.txt); that is legitimate raw performance,
not evidence of comparable charge/poll semantics.

## Contracts

- Small external: Python int, JS Number, Go/C/C++ signed int64. The selected
  n<=10001, nonnegative counter/indices, h<=5000 and sums/intermediates
  conservatively below 2^31 in magnitude prove no overflow or JS rounding
  on these inputs. They do **not** implement general SIC INTEGER semantics.
  The C and C++ executables deliberately compile the same portable kernel
  with GCC and G++, respectively, using GMP; they are two toolchain lanes,
  not two independently authored algorithms or a C++ library contest.
- Wide external: Python int, JS BigInt, Go math/big, C/C++ GMP 6.3.0.
  Same 1025-bit seed and left-associated two additions per iteration.
  Big integer destinations may reuse execution-private storage. No shared
  mutable value or hidden numerical narrowing.
- Wide ceiling: each of the two wide addition intermediates checks the
  65,536-bit magnitude ceiling. This is matched for the **tested positive
  wide shape**, not a general numeric qualification; maximum-width,
  negative and promotion/demotion/refusal boundary testing remains CLQ.1b.
  The small counter bound is mathematically established, not a runtime
  charge. All SIC lanes retain their full existing exact domain and checks.
- External lanes implement no SIC resource, cancellation, refusal
  provenance, live admission, independent source fidelity or restoration.
  They are raw or scoped numeric comparators, never equivalent governed
  backends. The nonterminating empty-refusal case has no raw match and is
  omitted. CLQ.2 will require real charge/poll/commit/diagnostic controls
  and explicitly partial governed comparators; no fabricated cost.
- Fresh SIC lane includes CHECK, lowering, exact regeneration,
  independent fidelity and structural/cycle verification, preparation,
  invocation, and result validation. Canonical fresh is CHECK+execute.
  No duplicated native compiler cost per invocation; external raw
  functions measured preloaded/compiled. The pilot process boundary
  measures two validated calls plus launch, including initial SIC harness
  preparation of all reference plans; it is **not** production CLI
  startup, nor a like-for-like external cold-admission comparison.
  The n=0 alternating 0/1 workload is a low-work control, not pure no-op.

## Limitations

No peak memory/energy/GC equivalence, full policy/JSON workload, Fold,
external interpreter version sweep, or public claim. This stage addresses
one explicit bounded benchmark set. CLQ.1b needs exact wide refusals,
matched cold boundaries, and comparable memory measurement; CLQ.2 needs
governed counterparts. Later stages broaden toolchains and domains.

After inspecting the primary wide-screening results, a targeted paired
confirmation includes the verified PC executor and an identical PC
placebo in the positive-wide ceiling block, together with all five
external lanes (7 retained blocks per session, rotation/reversal; separate
from the original primary matrix). This follow-up is exploratory and was
chosen after observing the initial matrix, not a preregistered general
superiority test. The ceiling competitor is still only a bounded numerical
match, not a full governance implementation.

A later inspection found Node's symmetric magnitude test used `-limit`
inside the loop, recomputing negation of a 65,537-bit boundary. This
unnecessary cost produced an apparent SIC win. The corrected Node
comparator precomputes the immutable negative boundary once during setup
(node-hoisted.js). All other code, inputs and timing procedure are
identical. The full seven-lane ceiling confirmation is rerun and retained
as a fourth dataset; the corrected outcome supersedes the earlier Node
ceiling comparison. This is an explicit review correction, not discarded
negative evidence or a change to SIC. Raw Node measurements never
execute that test and are unaffected.

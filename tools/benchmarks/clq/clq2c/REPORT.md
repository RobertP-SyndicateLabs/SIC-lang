# CLQ.2c — expanded sustained governed language qualification

**Bounded prepared execution research, not full-language superiority.**
Canonical ef70e8d, preferred R.3b.1a direct-PC 3fab5584... and the complete
CLQ.2b predecessor 8d7df0ee2cc78abe49f4e9bd56e363f1429c01ab
(tree d90357ce79cc00dc673d6999584fb00bbac4b63e) are preserved exactly.
No language grammar, production source, evaluator, main or deployment changes.

## Corpus

The original CLQ.2b dictionary-coded oracle and roles are reconstructed
byte-for-byte and authenticated against their archived SHA-256 hashes.
Five sustained shapes: ledger mutations; nested threshold and iteration-local
establishment/expiry; signed-int64 mathematical crossing; 1024/1025-bit
magnitude crossing; late signed 65,536-bit ceiling refusal. All 35 shape/size
cells (0,1,10,100,512,1000,10000), all 6,157 existing resource/cancellation
cutoffs:

- 92 successes;
- 2,987 step-budget refusals;
- 3,055 numbered cancellation refusals;
- 23 exact numerical ceiling refusals.

Node is independently expressed direct checkpoint logic constructed from
the five fixture algorithms, not the canonical code, actual operation
stream or expected results. Numeric Number values are used only for
mathematically proven bounded inputs/values: native counter <=10,000,
local threshold <=10,001 and |balance| <50,015,003 (well within exact
integer Number domain). Promotion, wide and ceiling use BigInt from the
beginning; they match exact observable arithmetic, not SIC's internal
physical promotion representation. Wide limits are exact signed bounds.

C and C++ compile the same deliberately shared C-compatible explicit
checkpoint/GMP core in their respective frontends. They are two toolchain
results, **not two independent source algorithms**. Proven-range int64_t
for bounded values; GMP exact arithmetic for large values. The committed
value and computation destination are independent until the lifetime
checkpoint passes and pointers swap; the input seed is immutable. Native
prepared timing can reuse process-private GMP backing buffers across
invocations while resetting all semantic values; a separate native
fresh-scratch challenge clears/initializes those destination buffers on
each call, excluding prepared seed creation. The kernel is noipa to avoid
benchmark loop elimination across identical repeated invocations, but its
body is compiled -O3. JIT compilation, source code generation, native
compilation and source admission are outside these prepared timings.
Neither external implementation verifies arbitrary SIC source or Runic
plan fidelity; these are directly expressed algorithms for the fixed
witness contract. Cancellation is deterministic event injection, not
asynchronous scheduler behavior. Single non-nested external invocations
return call-depth zero by construction; not a model of nested WORK lifetimes.

## Qualification

Both observed and trace-free variants of JavaScript, C and C++ matched all
6,157 rows:
- structured code, cause, source offset span;
- exact logical charges, numbered cancellation observations, observable
  return/refusal and actual last committed mutation values;
- actual local variable scoped per iteration, last initialized value and
  birth/completed-expiry counts on observed variants (trace-only counters
  removed on the separately qualified timed variants);
- exact mathematical integer and intermediate ceilings.

These are 36,942 projected qualification invocations across six variants,
not additional unique witness configurations. Native C/C++ source is
shared. Independently implemented JS and C negative controls omitted the
pre-mutation checkpoint (1,811 changed outcomes) and terminal false-guard
charge (1,415 changed outcomes); the actual changed projections match the
CLQ.2b predecessor's archived negative controls exactly. Negative outputs
and complete observed/trace-free rows can be regenerated via reproduce.sh.
Full identical rows are already preserved in the pinned predecessor's
lossless oracle; this checkpoint preserves each original comparator output
hash and exact negative-control changed row indices, rather than repeat
the same data many times.

**Scope:** actual code tested on Linux AMD64, Go 1.26.4 and the recorded
Node/GCC/G++ versions. Prior CLQ.2b tested canonical/original/direct-PC
and Python/Go against the complete cutoff set; the exact oracle is reused
here, not relaxed for the new languages. Internal SIC source equivalence
remains governed by its qualified verifier. Physical fresh admission and
startup are different boundaries and not measured by the external prepared
comparison. No claim of arbitrary application behavior, asynchronous
cancellation, permissions/governance outside the supported subset or
whole-language superiority.

## Prepared steady-state performance

All eight lanes execute the exact same oracle-qualified witness/cutoff cells:
canonical, direct-PC Runic, identical PC placebo, direct Python, optimized Go,
Node, C and C++. Timed checks include the common return/refusal, steps,
numbered polls, code/cause/offset and invocation completion; actual committed
state is validated outside each timed block and through all projected cutoff
rows. Node and native hashes, decimal formatting, expected-data projection,
program compilation and process creation are outside timing; Node warmup is
outside the measured interval. Go/SIC allocation statistics are measured
with testing.Benchmark, no invented allocation comparison for Node or
native C/C++/Python. The native code inspection shows an actual noipa run
symbol and GMP operations, not a constant-result measurement. Legitimate
compiler/JIT optimization of known bounded deterministic cutoff logic is
allowed; this is not qualification of the cost of actual asynchronously
delivered cancellation. No physical representation matching is required.

Two sequential pinned CPU sessions (0,8), rotated eight lanes with reversal
in second session, one warmup + eight retained blocks/cell. 20ms target
samples, whole prepared invocation including its ordinary arithmetic and
governance checks. 19 cells: 0/512/10k for five shapes, plus late cancellation
and competing cutoff for ledger/threshold at 512. 2,736 raw observations,
2,432 retained, 304 complete paired blocks.

| 10k full outcome | PC median ms | Python | Go | Node | C | C++ |
|---|---:|---:|---:|---:|---:|---:|
| Ledger | 3.082 | 8.160 | 0.428 | 0.082 | 0.031 | 0.048 |
| Nested threshold | 6.179 | 14.242 | 0.860 | 0.162 | 0.054 | 0.082 |
| Promotion/demotion | 6.172 | 11.043 | 0.859 | 0.732 | 0.215 | 0.226 |
| Wide | 7.207 | 11.109 | 1.081 | 1.029 | 0.334 | 0.340 |
| Late ceiling refusal | 2.165 | 6.264 | 0.306 | 0.057 | 0.022 | 0.030 |

| 10k paired median | PC vs Python (PC faster) | Go vs PC | Node vs PC | C vs PC | C++ vs PC |
|---|---:|---:|---:|---:|---:|
| Ledger | 2.60x | 6.97x | 35.51x | 100.72x | 63.11x |
| Nested threshold | 2.38x | 7.31x | 38.04x | 113.39x | 74.43x |
| Promotion/demotion | 1.89x | 6.74x | 8.40x | 27.28x | 27.09x |
| Wide | 1.61x | 6.64x | 7.01x | 21.18x | 21.35x |
| Late ceiling refusal | 2.72x | 7.51x | 38.72x | 99.00x | 71.35x |

Ratios are paired medians, not ratios of displayed lane medians. The Python
advantage replicated (PC won **80/80** sustained comparisons; placebo
won 78/80). This is encouraging, but the much larger JIT and native
advantages are also real for these implementations and this selected
contract. C/C++ and Node execute direct, shape-specific code versus
Runic's generic verified stack interpreter, and can optimize check/count
logic under deterministic cutoff inputs. C and C++ reuse prepared GMP
destination capacity; the separate fresh-scratch experiment isolates the
effect of resetting that storage. Node's large integer loop is materially
more costly than its native Number loop. None of these results establish
full source-plan fidelity equivalence, external permission governance, or
general language-wide rankings. The next architectural performance targets
should be informed by the actual native and JIT cost gap rather than
assuming a small local optimization will close it.

### Native invocation scratch challenge

240 raw observations, 192 retained, four paired lanes (C reused private
workspace, C freshly initialized arithmetic destinations, PC, identical PC
placebo), six cells at zero and 10k (promotion, wide, ceiling). All timing
preflight projections still match the same canonical oracle; actual
arithmetic destinations are cleared/reinitialized per invocation in the
fresh lane with the same immutable prepared numerical seed.

| Shape | n | Fresh scratch / reuse time | PC / fresh C time |
|---|---:|---:|---:|
| Promotion | 0 | 2.376x | 35.14x |
| Promotion | 10000 | 0.964x | 29.46x |
| Wide | 0 | 1.957x | 33.66x |
| Wide | 10000 | 0.857x | 21.45x |
| Ceiling | 0 | 1.083x | 2.50x |
| Ceiling | 10000 | 1.013x | 99.94x |

Scratch reset imposes expected overhead on short native invocations; at
10k the full loop dominates the cost, and small apparent fresh advantages
are not evidence that resetting is faster (noise and different allocator
behavior). The very large native leads persist without relying on
cross-invocation retained destination capacity. This is not a claim of
identical physical storage, verified source admission or native ABI.

Total 2,976 raw timing observations and 2,624 retained. Full raw data,
paired summaries and original-output qualification hashes archived. No
runtime adoption or expansion of Runic semantics. Next comparative
qualification should investigate realistic applications and live
cancellation/authority obligations, while Runic investigates independently
proven direct execution and reduces generic dispatch and memory overhead.

Clean scratch replay CLQ2C_REPRODUCTION_PASS reproduced all archived comparator hashes, qualification summaries and negative-control indices byte-for-byte. Across all 304 prepared paired blocks (including zero iterations), PC won 228 against direct Python and placebo won 229. Go and Node each won 303/304 against PC; both C and C++ won 304/304.

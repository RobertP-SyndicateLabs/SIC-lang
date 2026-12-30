# Runic experimental developer preview

The single-WORK preview is the bounded, explicitly selected R.3b.1a direct-PC numeric executor
with COV.1 support for exact INTEGER quotient and remainder.
The canonical and historical execution paths remain unchanged by default.
Runic is a faithful experimental execution representation of admitted SIC
meaning, not a new source grammar, a RuneCode format or a general backend.

## Run a single named WORK

Build with Go 1.26.4 (the qualification toolchain):

```sh
go build -pgo=off -o sic ./cli
./sic runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85
# 35
./sic run conformance/canonical/valid/FirstLight.sic
# The core is stable.
# 35
```

The first command selects the named, independently checked INTEGER WORK
`Calibrate`, invokes it with two explicit ordinary decimal INTEGER values,
and prints only its completed exact return value. The complete manuscript
must pass canonical CHECK, including unselected WORKs. The named operation
does **not** execute MAIN, acquire caller context, or reproduce MAIN's
reserve policy, observable output or authority. For example the direct
invocation with demand 115 returns 5; the corresponding MAIN policy refuses.
Do not substitute a direct named computational invocation for the caller's
workflow or governance obligations.

```sh
./sic runic conformance/canonical/valid/FirstLight.sic MAIN
# Refused: unsupported WORK signature; nonzero exit; no stdout.
./sic runic conformance/canonical/valid/FirstLight.sic Missing
# Refused: WORK "Missing" not found; nonzero exit; no stdout.
./sic runic conformance/canonical/valid/FirstLight.sic Calibrate 120.0 85
# Refused: invalid INTEGER representation; nonzero exit; no stdout.
```

A missing host-selected WORK name is distinct from an existing unsupported
signature. The complete source CHECK remains first; source diagnostics keep
their original locations and identities.

## Single-WORK supported boundary

- Canonical `LANGUAGE "SIC 1.0". GRAMMAR CANONICAL.` manuscripts with
  named, unsealed, non-contextual INTEGER-parameter/INTEGER-return WORKs.
- Ordinary non-protected, non-ephemeral INTEGER local bindings, mutation,
  exact add/subtract/multiply/negation, INTEGER quotient and remainder, six integer comparisons,
  conditional branches, REPEAT WHILE and BESTOW. Branches and loops
  preserve guard and mutation admission/checkpoint order, fresh binding
  lifetimes and logical step charges.
- Input parameters are explicitly typed signed ASCII decimal integers,
  including normalized leading zero spellings. No coercion of SIC raw,
  text, protected or observation-bearing values is exposed.
- Integer magnitude is limited by the existing 65,536-bit exact ceiling.
  The selected WORK has at most 512 slots and 4,096 admitted operation
  records, with existing canonical per-invocation step and depth limits.

INTEGER quotient truncates toward zero; remainder follows the dividend sign.
Zero divisor is C1-R010 at the original expression span. FRACTION arithmetic,
compound logical expressions, non-INTEGER values,
other effects, protected or ephemeral bindings, sealed or context-acquiring
WORKs, nested invocation, parallelism, observation and external interactions
are unsupported within the selected WORK. Unsupported or invalid inputs
are refused before any execution effects, with no canonical fallback;
`sic run` remains available as its existing separate selection.

## Single-WORK admission and execution

The source is checked and lowered, then the version-2 private 16-byte numeric stream is
privately copied and independently decoded. Exact regeneration, independent
source fidelity and structural/cycle audit apply to the actual private
stream. No generic executable plan is retained. Numeric direct-PC span
access uses the independently verified span identity; all full source
positions are retained. Arithmetic, logical accounting, cancellation and
refusal operations use existing runtime helpers. Invocation state is private
and the original canonical invocation wrapper remains authoritative.

The CLI installs SIGINT/SIGTERM cancellation, checks the final host capture
boundary and prints only on success. Cancellation returns no value when
observed before that boundary; after the boundary, a completed result may
be printed. Bounded refusal and input error are nonzero exits. Source CHECK
and preview preparation are synchronous; live cancellation is observed
before execution and during execution, not promised at every parsing step.

The Go API `compiler.PrepareRunicPreview(source, file, work)` returns an
opaque prepared handle; `Invoke(ctx, []string)` returns exact decimal text
or an error. It does not expose the checked tree or stream. Independently
owned execution state permits concurrent invocation of an admitted handle.
The caller remains responsible for selecting the intended WORK; this is
not a general external service or authorization mechanism.

## Single-WORK scope and evidence

R.3b.1a is the preferred numeric **research** reference at
[3fab558](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/3fab5584f4cf554949fe0a6bb6cc66700261d123/tools/benchmarks/runic/r3b1a/REPORT.md).
That prior Linux research supported its bounded correctness and prepared
performance, not universal fresh noninferiority. This integration uses
that exact operation set, checks and direct-PC paths, without later
preparation/verifier candidates, lazy provenance, proof consumption,
specialized arithmetic, native compilation, serialization or PGO.
The [final Integration I disposition](../tools/integration-i/FINAL_DISPOSITION.md)
records the exact integrated source, Linux and physical Galaxy Fold Android
ARM64 correctness qualification, performance evidence, and Creator authorization.
Linux race qualification passed; physical Android race detection was not run.
The preview is opt-in and experimental; it is not a broad release.

## Nested WORK preview (Integrations IV and V)

```sh
./sic run examples/runic_nested_demo.sic
# 11
./sic runic-nested examples/runic_nested_demo.sic Parent 5
# 11
./sic runic examples/runic_nested_demo.sic Parent 5
# Refused: nested invocation unsupported by the single-WORK preview.
```

The separately selected nested route accepts a complete canonical manuscript,
a named ordinary INTEGER WORK and explicit decimal INTEGER inputs. Parent
invokes Child, captures the return, and adds one. The canonical MAIN happens
to invoke Parent with the same input, but a named invocation never replaces
MAIN's authority or workflow.

The reachable call graph must be acyclic, with at most 128 WORKs, 512 slots
and 4,096 records per WORK, 8,192 aggregate slots and 16,384 aggregate records.
The existing 65,536-bit INTEGER ceiling and logical execution limits apply.
Supported operations include ordinary INTEGER bindings, addition, subtraction,
multiplication, division, remainder, negation, comparisons, branches, loops,
named calls and return capture. Integration V extends the nested route to
exact signed INTEGER quotient and remainder: division truncates toward zero,
the remainder follows the dividend's sign, and a zero divisor refuses with
`C1-R010` and no result. Intermediate values remain subject to the numerical
ceiling. Ordinary guard expressions may combine INTEGER comparisons and
BOOLEAN literals with AND, OR and NOT. AND evaluates the right operand only
when the left is true; OR evaluates it only when the left is false. Skipped
operands are statically checked and included in the verified plan, but do
not execute or incur expression charges. BOOLEAN results are transient
guard values, not stored, passed or returned values. Recursion, protected
and ephemeral values, sealed/contextual WORKs, non-INTEGER bindings,
non-INTEGER comparisons (including BOOLEAN equality) and effects remain excluded; unsupported inputs refuse
without automatic fallback.

```sh
./sic run examples/runic_nested_arithmetic_demo.sic
# 21
./sic runic-nested examples/runic_nested_arithmetic_demo.sic Parent -7 3
# -21
./sic runic-nested examples/runic_nested_arithmetic_demo.sic Parent 7 -3
# -19
./sic runic-nested examples/runic_nested_arithmetic_demo.sic Parent 7 0
# Refused: C1-R010 INTEGER division by zero (no stdout).
```

```sh
./sic run examples/runic_nested_guard_demo.sic
# 8
./sic runic-nested examples/runic_nested_guard_demo.sic Parent 12 4
# 8
./sic runic-nested examples/runic_nested_guard_demo.sic Parent 12 0
# 0 (the zero-divisor expression is not evaluated)
```

Parent calls Child and Residue separately and returns the illustrative
`quotient * 10 + remainder` expression. This is not a change to canonical
division semantics or automatic dispatch.

`compiler.PrepareRunicNested(source, file, work)` returns an opaque prepared
handle. `Invoke(ctx, []string)` returns completed exact decimal text or an
error. The plan is independently verified against the checked source and
actual private numeric records. The canonical invocation wrapper handles
arguments, frames, cleanup and return obligations; the nested evaluator
preserves qualified charge, cancellation and continuation order. No result
is exposed when cancellation is observed before the final capture boundary;
preparation is synchronous. Independently owned invocation state permits
concurrent use of an admitted handle. The CLI prints only completed results.

### Qualification and performance limits

[Integration IV PR #5](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/5)
merged the exact COV.2d candidate. The [Linux qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/5c7c7219779c5af35b1fdcc595a6e70ba1869913/tools/integration-iv/cov2d/REPORT.md)
and [physical Android ARM64 evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/44e32c3c1595a5f722892b158345a1998de6e943/tools/integration-iv/cov2d/fold-results/REPORT.md)
cover bounded correctness, ordered traces, captured values, concurrent
invocation and cancellation. Linux race qualification passed; Android race
was not run. Prepared nested execution was 1.66–1.79x faster on Linux AMD64
and 1.55–1.96x on the Fold across four measured shapes. Short fresh invocations
were substantially slower; sustained fresh results varied by session.
These are workload-specific comparisons with canonical execution, not general
speed or native-compilation claims. Keep both Runic routes explicit, with
canonical as the default.

[Integration V PR #7](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/7)
merged the exact COV.3a candidate. The [Linux research qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae/tools/research/cov3a/REPORT.md)
and [physical Android ARM64 evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/9f991172c6b4ed857f154b2e301a2b3297277d81/tools/research/cov3a/fold-results/REPORT.md)
cover 1,576 arithmetic comparisons, 32,276 budget/cancellation comparisons,
1,568 ordered traces and 528 intermediate captures. Linux race qualification
passed; Android race was not run. Integration V establishes correctness of
nested arithmetic, not new performance claims.

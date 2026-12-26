# SIC-Lang — Sacred Index Code

**A language of intention, responsibility, and governed computation.**

[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

SIC-Lang is an experimental programming language for expressing computational
intent in readable manuscripts, with explicit rules for state, invocation,
coordination, failure, authority, and observable consequences.

**One language to master. One coherent architecture. One SIC.**

## Project status

| Layer | Standing |
|---|---|
| Maintained runtime (`main`) | R4 / C1 canonical developer preview, canonical optimization integration candidate |
| Canonical language | Implemented bounded subset, selected explicitly with `GRAMMAR CANONICAL` |
| Optimized canonical runtime | Pinned maintained canonical consolidation candidate |
| Runic | Explicit opt-in named INTEGER WORK preview (integration candidate) |
| RuneCode, native backends and cross-language distillation | Research/design objectives; not released |
| Broad public release | Pending Creator-defined gates |

The maintained runtime is built in Go and still executes SIC manuscripts
through its Go execution engine. The experimental Runic preview is explicitly selected with `sic runic`; ordinary `sic run` remains unchanged. See [supported preview boundaries and examples](docs/RUNIC_PREVIEW.md). See the [research progress and evidence index](docs/RESEARCH_PROGRESS.md)
for pinned checkpoints, reproduction instructions and limitations.

## Run a canonical manuscript

The repository declares Go 1.25.3 in [go.mod](go.mod); the recorded qualification
uses Go 1.26.4. From a clean checkout:

```sh
git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git
cd SIC-lang
CGO_ENABLED=0 go build -o sic ./cli
./sic analyze --canonical conformance/canonical/valid/FirstLight.sic
./sic run conformance/canonical/valid/FirstLight.sic
```

FirstLight expresses a simple capacity policy. It calculates the remaining
capacity, then reports a successful result only if the reserve meets the
threshold.

```sic
LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL FirstLight.
MODE CHANT.
PROFILE CIVIL.

WORK Calibrate
    WITH SIGIL capacity AS INTEGER,
         SIGIL demand AS INTEGER
    MUST YIELD INTEGER:

    BESTOW capacity - demand

CEASE WORK.

WORK MAIN:
    SIGIL capacity BE 120
    SIGIL demand BE 85

    SUMMON WORK Calibrate
        WITH SIGIL capacity, SIGIL demand
        TO YIELD SIGIL reserve

    DISCERN reserve IS AT LEAST 10:
        SAY: "The core is stable."
        SAY: reserve
    OTHERWISE:
        RAISE OMEN "insufficient_capacity"
    CEASE DISCERN
CEASE WORK.
```

Expected output:

```text
The core is stable.
35
```

Try changing the demand to 115 in a copy of the manuscript: it must not
report a stable core. The intended outcome is a named failure. This is an
example of SIC's distinction between correct computation and an authorized
successful consequence.

[FirstLight source](conformance/canonical/valid/FirstLight.sic) ·
[Convergence](conformance/canonical/valid/Convergence.sic) ·
[Harmony](conformance/canonical/valid/Harmony.sic)

## What the language is designed to express

- **Intention:** WORKs declare their computational responsibilities;
  `MUST YIELD` states a return obligation and `TO YIELD` identifies the
  caller's result binding.
- **Responsibility:** explicit failures, bounded execution, lifetime and
  ownership; mutation and publication have defined boundaries.
- **Orchestration:** sequential and concurrent work, scoped information,
  service interactions and explicit communication.
- **Clarity:** exact adaptive INTEGER arithmetic, readable expression and
  control vocabulary, and stable diagnostics.

The canonical engine and legacy engine coexist. A manuscript explicitly
selects the C1 canonical grammar before execution; a canonical failure
does not retry using the legacy engine. Historical manuscripts without
the discriminator retain the established legacy path. Canonical and
historical vocabularies should not be mixed casually.

For the exact admitted semantics and compatibility boundaries, consult
[canonical grammar](canonical/grammar.ebnf), [canonical semantic contract](canonical/SEMANTIC_CONTRACT.md),
[historical compatibility](docs/language-design/H64_COMPATIBILITY.md)
and [canonical inspection commands](docs/language-design/H66_CLI.md).
Implemented features are not a claim of comprehensive security, general
race freedom or all-domain semantic equivalence.

## A runnable application: Core Observatory Live

[Core Observatory Live](examples/CoreObservatoryLive.sic) is a canonical
SIC manuscript that requests actual memory and CPU thermal information,
evaluates explicit policies and provides nine HTTP endpoints. When
required observations are unavailable, it is designed to report an
indeterminate assessment rather than invent a measurement.

The observation capability requires explicit opt-in. Run it locally,
then query the loopback endpoint from another terminal:

```sh
./sic run --observe examples/CoreObservatoryLive.sic
# In a separate terminal:
curl http://127.0.0.1:15081/health
curl http://127.0.0.1:15081/report
```

Stop the local service with Ctrl+C. Actual provider availability depends
on the host. The historical qualification includes physical Android ARM64
execution on a Galaxy Fold; this is not a guarantee of every host or
sensor. See the [examples index](examples/README.md).

## Research: Runic and computational economy

SIC expresses the intention. Semantic authority establishes its meaning.
Runic experiments investigate how to distill that checked meaning into
a smaller and cheaper executable representation without removing its
obligations.

As of the December 25, 2026 research checkpoint:

- A bounded exact-INTEGER Runic executor supports local bindings,
  conditional control, mutation and nested iteration in research overlays.
- Compact numeric operation records are 16 bytes rather than 48 bytes
  in the earlier generic representation. The measured admitted-plan heap
  fell 24–35% across seven WORK shapes.
- A complete fresh nested invocation (including independent admission)
  measured up to 6.75x against optimized canonical SIC in one later
  paired campaign; this is a workload-specific result.
- In the sustained, prepared CLQ.2c comparison, 6,157 bounded governed
  outcome configurations matched. Runic was 1.61–2.72x faster than the
  tested directly expressed Python comparator at 10,000 iterations
  (80/80 paired wins). The tested Go, Node.js, C and C++ comparators
  remained substantially faster.
- The first independent computational fact checker verified inductive
  range certificates over 415 operation positions per domain. It did not
  introduce specialized execution or authorize unguarded input assumptions.

These are **experimental results**, not a language-wide ranking or a claim
that default SIC execution uses Runic, native machine code, or complete verified
cross-language distillation. Full external source-admission equivalence,
realistic application comparison and physical-device Runic reproduction
remain open. The current comparisons include bounded deterministic
cancellation and resource/commitment obligations, not every SIC capability.

Read [the pinned comparative qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/2126f6c5acfdb59ac977d2e05368ef9a7f154c32/tools/benchmarks/clq/clq2c/REPORT.md)
and [the complete research index](docs/RESEARCH_PROGRESS.md), which separates
qualified findings from deferred experiments. The design is documented in
[Runic architecture](docs/language-design/RUNIC_ARCHITECTURE.md); RuneCode
and native backends remain future work.

## Verification and compatibility

```sh
go test ./...
go vet ./...
bash scripts/run_examples.sh
```

The historical example script is an exit-code smoke suite, not proof
of full behavioral equivalence. For the maintained Gate H qualification
on the pinned source and supported toolchain, see
[H.7 qualification instructions](docs/language-design/H73_READINESS.md)
and [queued publication obligations](docs/language-design/H74_QUEUED_PUBLICATION.md).
Race qualification requires a supported host and C toolchain.

- [Development status](docs/development/CURRENT_STATE.md)
- [Roadmap](ROADMAP.md)
- [Research progress](docs/RESEARCH_PROGRESS.md)
- [Legacy R4 README at the preserved implementation checkpoint](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/391e294fb69601335d55c3451f3d49e74247a17c/README.md)
- [Security policy](SECURITY.md)
- [Contribution guidance](CONTRIBUTING.md)

## Philosophy and participation

SIC pursues comprehension, precision, coherence, economy, and character:
computational intent that is closer to how humans communicate, without
surrendering formal precision or disciplined execution. The ritual
vocabulary is intentional; it is meant to convey computational
responsibilities, not merely decorate familiar syntax.

Comparative superiority is an objective to demonstrate through evidence,
not an assumption. Researchers and developers are welcome to reproduce
the published experiments and examine diagnostic and semantic boundaries.
Formal contributions and broad release remain subject to the established
project gates.

Licensed under [Apache 2.0](LICENSE). If you wish to support further
development, see [GitHub Sponsors](https://github.com/sponsors/RobertP-SyndicateLabs).

# AIC.1c — Local read-only capability discovery and structured CHECK

## Disposition

Isolated **implementation candidate**, not a maintained release, public
publication or merge. The maintained Integration VI snapshot is
`f9963d434850457e7fa5917676a0bee28cb27471`, tree
`061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`. The exact candidate Git tree
is `0e4a551b33904c86fe5d3c8b7c1c111549fe7a89`. An additive patch
touches eight paths (six new files, two existing modifications), listed
precisely in CHANGED_PATHS. No canonical validator, runtime, Runic,
stream or diagnostic registry source was modified.

The ordinary executable gains two explicitly selected local commands:

```sh
sic aic capabilities
sic aic check < request.json
```

The implementation reuses the published AIC.1b wrapper and protocol
(`a1adec0`, sic-aic/1), now within a small internal/aic package linked
by cli/main.go. There are no compiler/runtime package dependencies in
that package (the static dependency inventory is archived). The complete
manuscript uses actual canonical.Check with a fixed synthetic source
label, identical to the static checker reached by
`sic analyze --canonical <file.sic>`. The adapter does not execute any
manuscript, assess selected Runic/stream admission, choose a backend, run
a model, install skills, contact external services or exercise authority.

Canonical remains the ordinary default; both Runic previews and the
native stream route remain explicitly selected. No research runtime,
interoperability engine or other track is incorporated.

## Discovery, protocol and maintenance

Manifest SHA-256:
`13e585d6513ce807602e0e4ce51b3d619c7d035a0b4e6e358f9a0989116bcaaf`.

The embedded capability object reconciles the H61 registry's 53 identities,
31 static identities and 30 registry source fingerprints. It separately
pins 110 authority paths (all non-test Go files in canonical, compiler and
cli, selected language contracts and Runic/stream documentation). A
maintained checkout test rejects an altered authority fingerprint or
a newly added Go source in those families. This deliberate release gate
requires regenerating/requalifying the manifest whenever these sources
change. **No automatic union with APP.3 or the Runic candidate is qualified.**
Both change fingerprinted sources and require explicit rebinding to the
combined source snapshot, manual review of capability/exclusion claims,
regenerated commitments and renewed qualification before promotion. The
baseline commit/tree fields identify the qualified language/runtime source
snapshot *before* the adapter, not the binary or self-referential
candidate/merge tree. The digest binds exact capability bytes. Runtime
requests do not inspect host filesystem data.

The packet includes `refresh_manifest.py REPO` as a deterministic,
check-only maintenance helper (exit 1 for changed commitments). It does
not infer capabilities. After explicitly reviewing descriptive semantics
against a verified source snapshot, the maintainer may use
`--write --baseline-commit SHA --baseline-tree TREE` to regenerate
identity constants, authority/registry digests and both schemas. The
helper refuses inconsistent H61/H60 registry fingerprints; its write
result is **not** qualification. Re-run direct/CLI/schema/protocol
evidence, regression/vet/race and independent review. The maintained
test continues to reject stale or additional source authority paths.

Discovery describes canonical exact INTEGER and explicit FRACTION-to-TEXT,
single and acyclic nested INTEGER Runic scope, exact signed quotient and
remainder, independent admission ceilings/exclusions, and native streaming
contract. It names stream's actual Begin/Accumulate/Conclude lifecycle,
JSONL transport and resource bounds and rejects claims of unrestricted I/O.
The discovery operations table is scoped to AIC itself: only capabilities
and CHECK are implemented; run, runic, runic-nested, stream, deploy,
translate and format are not offered by AIC. Readable documentation and
strict request/response JSON schemas are part of the candidate.

The envelope is one exact ASCII JSON object, EOF required; exact field
names/string values, no unknown/duplicate fields, canonical padded RFC4648
base64, lowercase SHA-256, exact manifest and qualified snapshot binding,
exact source bytes. Request limit 6 MiB, decoded source limit 4 MiB + 1 byte
(the extra byte lets canonical's native parser-limit refusal be reported),
response limit 64 KiB including newline, diagnostic message limit 4096
bytes. Refusals preserve actual first code, phase, message, byte offsets
and one-based line/Unicode-code-point columns, end-exclusive. AIC errors
are distinct from canonical refusals; unknown diagnostics and unexpected
faults become tool_error, not fabricated diagnoses.

## Qualification

Linux AMD64 Go 1.26.4, Python 3.12.16. Independent CLI parity tests compare
actual process exit status, stdout/stderr, exact first canonical
diagnostic, known span witnesses, work count and capability/source
commitments. Direct comparisons additionally match full source spans
against canonical.Check.

| Measure | Result |
|---|---|
| Direct CHECK | 4,161 exact comparisons (293 accepted; 3,868 refused) |
| Corpus | 49 tracked manuscripts, 4,096 deterministic byte mutations (2,048 FirstLight, 1,024 explicit fraction, 1,024 stream), 1 valid fraction witness, 15 boundaries |
| Distinct diagnostic identities witnessed | 19 (finite coverage, not exhaustive) |
| Actual CLI process parity | 100 (29 passed; 71 canonical refusals) |
| Malformed/stale/unsupported process controls | 53 |
| AIC.1b historical process evidence | all 132 prior rows preserved after removing only baseline_commit, baseline_tree, manifest_sha256, with multiplicity |
| Current process rows | 153; decoded SHA-256 6e3d708f87b6171ece16e4afba4e7c66d2e758118c384ffc27e9e253fc6018ec |
| JSON Schema 2020-12 | all 153 responses, valid request, six negative schema witnesses |
| Concurrency | 32 simultaneous independently owned source requests |
| In-process I/O limits | read/write errors, partial writes, bounded output, discovery |
| Dependency boundary | no compiler/runtime package dependency from internal/aic |
| Existing execution route compatibility | 5 real CLI probes (canonical, single and nested Runic, canonical nested, native stream) |
| Fresh patch reconstruction | exact candidate tree and byte-identical 153 process rows; complete fresh runner not rerun |
| Ordinary repository regression | PASS, all five packages |
| Go build/vet | PASS |
| Focused Linux race | PASS |
| Deliberate defects | 4 detected/restored: omitted source hash, duplicate-key gate, manifest binding, stale authority |
| Maintenance helper | exact check; changed-description check-only rejection; explicit rebind; restored original exact tree |

The AIC protocol process qualification runs only static tools. Ordinary tests
and five explicitly separate compatibility probes exercise the existing runtime
independently. Real external AI sessions, frozen
study materials, host adapters, private grading and public skill
distribution are untouched. Existing static-only zero-divisor, RAISE,
SAY and stream-ineligible examples establish that static CHECK acceptance
is not runtime admission or execution. Ten historical source-sentinel
witnesses plus additional static-only and argument/envelope controls
suppress test literals/identifiers/path names from AIC outputs. The exact
canonical diagnostic messages remain unredacted; these tests are finite
and do not guarantee absence of every future source-derived disclosure.
Diagnostic location, source digest and classification are themselves
derived data. Base64 is not confidentiality, authentication or encryption.

The interface is a caller-controlled local subprocess, not a sandbox or
networked service. No OS resource isolation is supplied. The caller must
bound wall time, CPU, memory and supply EOF; process-level fatal faults,
OOM or blocking input may produce no structured response. No general
formal compiler proof, performance comparison, Android race or physical
Fold qualification is claimed.

## Reproduction

Use an ordinary local clone that contains the exact baseline commit,
Go 1.26.4, Python 3 with jsonschema (4.26.0 used), Git, gzip, and SHA-256
utilities. Run `bash reproduce.sh CLONE NEW_RESULTS_DIRECTORY`. It
verifies the packet, reconstructs the exact candidate tree in a disposable
clone, runs actual static comparisons, schema validation, prior replay,
defect sensitivity, exact deterministic row comparison, ordinary Go
regression, vet and focused Linux race qualification. The maintained
clone and remote refs are untouched. See archived evidence and SHA256SUMS.

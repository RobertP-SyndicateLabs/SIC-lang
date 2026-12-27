# AIC.1: machine-readable SIC capability and CHECK prototype

Research-only local subprocess; no grammar, maintained executable, evaluator,
dispatch, authorization, or source interpretation beyond canonical CHECK
changes. No automatic selection. The maintained Integration II reference is
`30230221b2756b8c6f06f5acd48bf062596802d5` (tree
`2f9f266fabee4aeafc204e3889376724c6423269`).

## Reproduce on Linux AMD64

Prerequisites: Git, Python 3, Go 1.26.4 and bash, with the pinned commit
already available in a local SIC clone. No network dependency installation.
Optional independent schema validation uses an already installed Python
`jsonschema` package (4.26.0 in the qualified environment).
With a new output directory:

```sh
bash tools/research/aic1/reproduce.sh /path/to/SIC-lang /new/aic1-results
```

This copies the pinned baseline into disposable scratch and adds only the
research tool. It never edits or pushes the original checkout.

## Local tool use

Discover the read-only capability manifest:

```sh
/new/aic1-results/aic-check capabilities
```

Check an explicitly supplied public manuscript with the tiny local adapter:

```sh
python3 tools/research/aic1/example-client.py \
  /new/aic1-results/aic-check \
  /path/to/SIC-lang/conformance/canonical/valid/FirstLight.sic
```

Expected result: status `check_passed`, work_count 2, with exact source,
baseline and manifest digests. It does **not** print 35, run MAIN, or check
Runic eligibility.

The tool itself accepts only exact source bytes (canonical padded standard
base64 in a one-object stdin envelope). The adapter is host-side convenience
code, not a server, AI prompt, or runtime. It reads the explicitly named
file and discovers the manifest; the research tool never opens a submitted
path. The request and response schemas live under `schemas/`. Keep these
schemas with the exact capabilities manifest. SHA256 commitments bind the
request to the discovered manifest and source; they do not authenticate an
untrusted executable/provider or grant authority.

A useful future AI authoring workflow is: discover bounded capabilities,
write a manuscript, ask CHECK, inspect the exact structured diagnostic,
revise, re-CHECK. The response is data; it does not instruct a model to
prefer SIC or execute anything. A future experiment must independently
measure editor/model success on genuinely unseen tasks. AIC.1 itself
contains no model comparison, prompt injection, model persuasion, or
preference result.

See REPORT.md for finite qualification and limits. Static source admission
is neither successful runtime admission nor outcome/authorization proof.

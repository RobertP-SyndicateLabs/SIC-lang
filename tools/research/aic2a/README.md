# AIC.2a -- matched static checking
Isolated research only, not SIC maintained CLI or model integration.
Linux AMD64, pinned Go 1.26.4 / Python 3.13.5, bubblewrap and unshare.
Run from local clone that contains Integration III, with absolute paths:

    bash build.sh /absolute/SIC-lang /absolute/new-result /absolute/go/bin/go
    python3 qualify.py /absolute/new-result/bin /absolute/new-evidence /absolute/new-result/work/conformance/canonical/valid/FirstLight.sic

The host is a trusted local controller. It exposes capabilities and check
via `python3 matched.py capabilities` / `python3 matched.py check`.
The latter expects one strict ASCII JSON object on stdin with exactly
schema_version, language, manifest_sha256, source_sha256 and source_b64.
Use the manifest bytes' SHA256, and canonical padded base64 of exact bytes.
No paths, commands or options from submission. No models, source execution,
network, installation, automatic selection, deployment, or production changes.
Single ASCII unit, no explicit imports (empty allowlist), Go no compiler
directives. This restriction is for the common experiment profile, not a
restriction of any language. Python compile only (AST inspection for imports).
Go parser and type checking, no package importer/build. SIC exact AIC1b CHECK.
Root caller must ensure a bounded complete request reaches EOF before check;
worker process uses separate 10s wall cap. Native diagnostics do not leave
sandbox except as fixed categories/coordinates. No exact source excerpts.
Static checking does not imply runtime correctness, governance or safety.

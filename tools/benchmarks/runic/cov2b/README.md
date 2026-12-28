# COV.2b research reproduction

See [REPORT.md](REPORT.md). Test-only overlay, no production changes or
new evaluator. The runner expects the public repository to contain both
pinned Integration III and COV.2a commits; a full clone of its public history
is suitable.

With local Go 1.26.4 Linux AMD64, Git, Python 3, gzip and sha256sum:

    bash reproduce.sh /path/to/SIC-lang /path/to/new-output-dir

Use a new output directory outside the repository. The procedure verifies
this manifest, compares the original COV.2a overlays, authenticates every
maintained baseline blob, independently reconstructs the exact augmented
candidate tree, runs focused tests and compares five deterministic evidence
streams byte-for-byte, runs regression/vet/build and focused race, and
executes the public CLI witness. The ordinary CLI still refuses explicit
Runic calls. No external network or Android procedure is required after the
source repository and toolchain exist. This is not a benchmark or a
production adoption candidate.

# Public/private evidence boundary

The owner explicitly approved a minimally redacted public version of the
R.4c.4a evidence; the original byte-for-byte archive and its original
manifest remain private. The original ZIP's independently verified SHA-256
is recorded in REPORT.md.

Only six submitted text files were changed: compact-report.txt,
measurement.log, qualification.log, output/results/host.txt,
output/results/machine-size-original-nm.txt and output/results/machine-size.txt.
Redactions replace the local Termux workspace and Go cache paths, hostname,
device-specific kernel build identifier and exact wall-clock timestamps
(the measurement date, kernel family/version, architecture, OS and Go version
are retained). No timing row, memory row, correctness outcome, refusal,
negative control, symbol size, test duration, paired ratio, or source hash
was edited. All nine CSVs are byte-identical to the original owner evidence.
The original manifest is replaced with a SHA256SUMS for this public copy.
The original evidence remains privately retrievable by the owner.

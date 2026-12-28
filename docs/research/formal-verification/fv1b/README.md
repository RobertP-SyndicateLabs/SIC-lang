# FV.1b — exact bounded source, checked AST and governed meaning

See REPORT.md for the scope and qualification results. This is research only.
Nothing here changes SIC grammar, parser, CHECK, runtime, CLI, or Runic.

Reproduce on Linux AMD64 using the exact maintained source pin, Go 1.26.4
and official Lean 4.37.0 (same release used by FV.1a). The local Git clone
must contain the Integration II, Integration III and FV.1a checkpoint
objects. Fetch these exact objects before invoking the network-free runner.

    curl -fL https://github.com/leanprover/lean4/releases/download/v4.37.0/lean-4.37.0-linux.tar.zst -o lean-4.37.0-linux.tar.zst
    printf '%s  %s\n' 7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43 lean-4.37.0-linux.tar.zst | sha256sum -c -
    tar --zstd -xf lean-4.37.0-linux.tar.zst

    bash reproduce.sh /path/to/SIC-lang /path/to/lean-4.37.0-linux/bin /path/to/go/bin /new/disposable/output

The runner authenticates the archived material, constructs a clean
disposable copy, checks and independently replays proof declarations,
performs actual Go CHECK and canonical/Runic/API tests, validates source
and AST certificates, runs mutation controls and replays the historical
FV.1a wide boundary matrix. It ends FV1B_REPRODUCTION_PASS.

To inspect archived raw evidence without toolchains, decompress the
corresponding .gz files from evidence into a new directory, then run
python3 verify.py DIRECTORY. Verify the decoded content hashes using
evidence/DECODED.sha256. Deliberate negative proof logs contain successful
detection of deliberately broken source; they are not successful proofs.

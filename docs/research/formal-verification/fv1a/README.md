# FV.1a reproducible independent semantic witness

See REPORT.md for exact theorem scope and the empirical correspondence.
No external libraries beyond the pinned Lean release and maintained sources.

Official Lean 4.37.0 Linux AMD64 release (large archive; retrieve only if
you do not already have the exact toolchain):

    curl -fL https://github.com/leanprover/lean4/releases/download/v4.37.0/lean-4.37.0-linux.tar.zst -o lean-4.37.0-linux.tar.zst
    printf '%s  %s\n' 7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43 lean-4.37.0-linux.tar.zst | sha256sum -c -
    tar --zstd -xf lean-4.37.0-linux.tar.zst

On Linux AMD64 with Go 1.26.4, Python3, Git and standard shell utilities:

    bash reproduce.sh /full/local/SIC-lang /path/to/lean-4.37.0-linux/bin /path/to/go/bin /new/output-directory

The local repo must contain exact maintained 30230221b2756b8c6f06f5acd48bf062596802d5.
No new dependency installation, write to the checkout, release or merge
occurs. Reproduces selected proof modules and exact trace witnesses; Go
compilation may take time. Verify output includes FV1A_REPRODUCTION_PASS.

The evidence helper can independently compare the already archived model and
Go observations without installing Lean or Go:

    python3 verify.py

Unpack the compressed proof-export when independent checker review is desired:

    gzip -dc evidence/proof-export.ndjson.gz > proof-export.ndjson
    sha256sum proof-export.ndjson
    lean4lean --import proof-export.ndjson

The exported declaration digest and count are in evidence/validation-disposition.txt.
External comparator-based hostile-proof validation of a separately authored
trusted challenge is not part of this gate. The archived proof source,
theorem inventory, narrow model and implementation correspondence are explicit
review boundaries.

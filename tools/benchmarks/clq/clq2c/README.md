# Reproduce CLQ.2c

Use pinned history containing CLQ.2b and this folder, Go 1.26.4, Node,
Python 3, GCC and G++ plus GMP development headers.

```sh
bash tools/benchmarks/clq/clq2c/reproduce.sh /tmp/clq2c-qual
bash tools/benchmarks/clq/clq2c/reproduce.sh /tmp/clq2c-timing timing
```

The first regenerates and authenticates the exact CLQ.2b oracle, qualifies
each observed and trace-free comparator on every row and verifies
both omission controls against the prior archive. The optional second
command runs paired prepared comparisons and the C scratch-reset challenge
on separate pinned CPUs; reserve exclusive CPU capacity. No production
source modified. Split timing CSVs repeat the header: retain the first
header and append each part's data in lexical order to recover original
hashed streams. Summary scripts support split or unsplit files.

# R.3b.2c measurement-only admission profile

Run in an isolated Linux Go 1.26.4 environment with CPUs 4 and 5 available:

```sh
bash tools/benchmarks/runic/r3b2c/reproduce.sh /tmp/r3b2c-replay
```

component-summary.txt is generated from raw benchmark text. Stored raw
benchmark chunks concatenate in lexical order and reassemble to the hashes
in BENCH-SHA256SUMS.txt. Raw pprof files are base64 text chunks (concatenate
in lexical order, decode with base64 -d); SHA256SUMS in raw-profiles
identifies the resulting compressed profiles. CPU-only profiles have
clean-cpu in their names. The older combined CPU/alloc profiles are not
used for CPU attribution because memory profiling stack collection perturbs
CPU samples. The source-only benchmark adapter is not maintained runtime.

Raw Go benchmark and profile text headers have trailing whitespace stripped for repository hygiene. The original benchmark stream hashes are recorded separately; numerical observations unchanged. Raw compressed pprof files are byte-exact.

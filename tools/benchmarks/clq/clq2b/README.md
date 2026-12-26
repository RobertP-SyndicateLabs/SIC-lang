# Reproduce CLQ.2b

From a clean checkout containing the recorded research folder and historical
pinned refs, with Go 1.26.4 Linux AMD64, Python 3, and taskset available:

```sh
bash tools/benchmarks/clq/clq2b/reproduce.sh /tmp/clq2b-replay
bash tools/benchmarks/clq/clq2b/reproduce.sh /tmp/clq2b-timing timing
```

First command performs complete oracle qualification and negative controls.
Second also runs sequential paired prepared and separate fresh SIC timing
sessions. Reserve exclusive CPU capacity. It automatically pins the first
and last available CPU, with separate sessions. The trace-only scratch
patch is not included in the timing executable. All historical checkpoints
remain unchanged.

The direct Python program builds an explicit witness-specific list of source
statements, independently of the canonical operation stream; to inspect
the generated trace-free threshold witness:

```sh
cd tools/benchmarks/clq/clq2b
python3 -c 'from python import Writer; print(Writer("",False).build("threshold"))'
```

The Go trace-free timing variant removes only observation bookkeeping from
the fully matched implementation and uses the same mutation/checkpoint
functions. It is separately qualified on every projected cutoff row.

Lossless evidence format: concatenate spec chunks in lexical order; dictionary
index is zero-based across concatenated dictionary chunks. Oracle fields are
in schema.json, with indexed string/span fields. Negative control rows begin
with zero-based original oracle row index, followed by the actual changed
row. To reconstruct exact canonical JSONL:

```sh
python3 evidence.py results /tmp/clq2b-decode --decode >/tmp/clq2b-oracle.jsonl
sha256sum /tmp/clq2b-oracle.jsonl
```

Compare against expect.jsonl in results/SHA256SUMS.txt. Timing raw CSV chunks
repeat their original header; concatenate the first header and each part's
data lines in lexical order to recover the original hashed timing file.
The summary scripts accept split or unsplit CSVs.

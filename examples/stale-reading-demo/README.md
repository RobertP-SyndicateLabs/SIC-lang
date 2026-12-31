# Who remembers the rule?

A simulated job checks free memory, spends a few seconds getting ready, then announces whether it would start. No job or resource allocation is performed.
By then the reading may be wrong. The rule: never act on a reading more
than 5 seconds old.

Run it (takes about 20 seconds):

    bash demo.sh /path/to/sic

| Program | Wait | Expected result |
|---|---|---|
| `1_ordinary.py` | 6 s | Starts the job on an old reading |
| `2_careful.py` | 6 s | Refuses, because its author wrote the check |
| `3_slow.sic` | 6 s | Refuses, with no check written in the program |
| `4_quick.sic` | 1 s | Starts, because the reading is still fresh |

When the reading is at or below 300,000 kB, the ordinary and quick programs correctly report `NOT ENOUGH MEMORY` instead of starting. A busy host can also cause the quick run to expire; the script reports unexpected results instead of claiming success.

The lines starting with `^ In plain words` come from `demo.sh`, not from SIC.
The `[SIC] runtime error` line above them is what SIC itself prints.

## What this shows

Python can enforce the rule. `2_careful.py` does it with three added
steps. Leave them out and you get `1_ordinary.py`, which runs without any
warning. In SIC there is no step to leave out: the language tracks the
reading's age and refuses to act on it once it is too old.

## What this does not show

- That memory actually ran out. The demo shows an old reading being used,
  not a crash.
- That SIC is faster, or safer in every way.
- That SIC is flexible here. The 5-second limit is built in, and a program
  can't change it.
- Recovery in the ordinary execution route used here. Once a reading
  expires, that SIC run can't take a new one. You have to run the program
  again. The Python script could just re-read. Integration VIII maintains
  a separate [explicit bounded renewal preview](../../docs/RENEWAL_PREVIEW.md);
  it is not used in this demo and provides simulated historical events,
  not general recovery or a job executor.
- Protection for any data source. SIC does this only for its built-in
  observations, such as memory. It does not do it for ordinary input.

Needs Linux or Android (Termux), readable `/proc/meminfo`, Python 3 and a built `sic`. Run from the repository root with `bash examples/stale-reading-demo/demo.sh ./sic`. The wrapper checks actual exit status and reports unexpected outcomes with a nonzero exit status.

Original comparison programs supplied and tested on the physical Fold by the project Creator; this repository wrapper adds result checking and path handling.

# APP.2 - bounded native evidence stream implementation candidate

**Disposition:** isolated implementation, qualified on Linux AMD64 with Go
1.26.4 within the explicit canonical streaming profile. No main change,
remote publication/activation, automatic dispatch, Android or performance
claim. The candidate is reconstructible from exact maintained baseline
`b7e080f0e00a842ed3f044d5045fb80a47498fb8` tree
`bacfb164c2b359230796e18a3aff9630d65ecaa2`. Candidate tree
`061be9dad4c4bc05a8d6c5d84186b3197f8ff57e` (eight paths).
APP.1 research remains intact at b28702e1.

## Native execution, not just a design

```sh
# Once the isolated candidate is constructed and built:
sic stream examples/evidence_audit_stream.sic decoded-prefix.jsonl
sic stream examples/evidence_audit_stream.sic < decoded-prefix.jsonl
```

Both actual CLI entry points independently completed the original public
COV.3a 32,276-record archive (18,109,432 decoded bytes). Decoded SHA256
`2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8`.
The result is identical to APP.1 and the independent oracle:

```
EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32
```

| Outcome | Count |
|---|---:|
| Budget refused | 16,282 |
| Source-bound cancellation | 15,344 |
| Initial host cancellation | 554 |
| True successful return | 64 |
| Zero divisor refusal | 32 |

The application no longer creates temporary source, spawns 127 separate
processes, serializes batch-state between processes, or uses a Python
transport, classification or batching dependency. One explicit CLI process
owns native file/stdin JSONL reading, strict canonical JSON decoding,
explicit LF and EOF handling, and a bounded typed state. The 32,278
top-level lifecycle WORK invocations are fresh canonical execution frames,
with nested helper WORKs. This is not one uninterrupted MAIN frame or a
general language I/O expression. No new grammar is introduced.

A generic `sic stream` command dispatches a checked empty MAIN manuscript
with conventional Begin (CODEX), Accumulate (CODEX state, CODEX row ->
CODEX), and Conclude (CODEX state -> TEXT) WORK signatures. The actual
SIC application owns the exact nested record schema: typed EXTRACT,
INSCRIBE and MANIFEST reconstruct each admitted field; CODEX identity
rejects extra fields and compares complete actual/expected values. Grid
coverage, ordered (label,budget,cancel_at), classifications, aggregation,
state consistency and final decision remain in SIC. Only immutable native
CODEX state produced by a successful canonical WORK is carried; no host
or input-supplied initial state, no intermediate wire state, and no
batch-summary stdout. Host protocol owns the input descriptor and EOF.

The profile performs conservative whole-manuscript effect admission,
including unused WORKs. It excludes direct output, protected/lifetime/
authority/context behavior, observation, service/network effects, parallel
coordination, recovery and source calls to the lifecycle entry WORKs.
Ordinary run behavior and both explicitly selected Runic routes remain
unchanged. The profile has separate explicit finite budgets: 4,096
logical charges per lifecycle invocation (including nested WORKs),
67,108,864 total canonical logical charges, 65,536 records, 64 MiB input,
16 KiB record bytes excluding LF, 1 MiB source, 32 KiB measured state
payload / 2,048 nodes, and 4 KiB final TEXT. The actual public API completed
the entire archive with **19,651,541** canonical logical charges. No
canonical default ceiling is changed; transport decoding has independent
bounded work, not claimed canonical instruction charging.

## Qualification evidence

- Original decoded stream independently checked and recounted with all
  24 Cartesian case groups. Correct data matches the independent oracle.
- 34 actual CLI processes: four positive (entire file, entire stdin, generic
  exact sum exceeding 2^53, ordinary empty MAIN); 26 refusals with empty
  stdout (schema, malformed Unicode, duplicate decoded names, Boolean/
  float vs INTEGER, missing/duplicate/reordered keys, byte ceiling,
  late mismatch at record 1001, source effect and path restrictions);
  four live cancellation refusals with status 130 and empty stdout.
- One live cancellation supplies all 32,276 valid rows while withholding
  EOF, demonstrating no premature final output. Both SIGINT and SIGTERM
  exercised. An initial blocking inherited-stdin close experiment failed
  to interrupt the read; it was not reported as passing. The corrected
  process-only adapter uses one pending read with private buffer and
  cancellation-select. Main exits promptly even if the OS read remains
  until process exit; no retained goroutine on successful input. The
  library caller still owns and must interrupt a non-cooperative reader.
- Independent direct API charge count and exact full outcome; unit test
  additionally reconciles 96 charges in a separate small direct canonical
  invocation, with 32 concurrent independent stream invocations.
- Unit controls: 38 strict malformed/boundary negatives (each before
  and after a good row), three positive transport boundaries, ten
  budget/overflow/state/output/source limit subtests (one positive exact
  cutoff, nine refusals), ten pre-input admission refusals, cancellation
  and input-read-error controls. Actual API and CLI share canonical
  evaluator and strict JSON decoder.
- Two deliberately introduced SIC manuscript defects (omitted exact
  row shape and omitted outcome agreement) were separately detected by
  their specific expected control. No candidate mutation retained.
- Full ordinary Linux regression (four packages), vet, focused Linux race
  and build passed. Independently reconstructed baseline and candidate
  Git trees from archive and patch matched exactly. Initial positive run
  preceded cloud reset; recovered final source was explicitly rebuilt and
  requalified. Evidence has no physical Fold or performance claim.

## Reproduction

Use Go 1.26.4 and a clone with the above baseline and public COV.3a
research commit f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae. Python3
is needed only for the independent qualification harness, **not** the
application. Gunzip is needed to materialize the archived compressed
input before auditing; raw gzip input itself is not supported.

```sh
bash reproduce.sh /path/to/SIC-lang /new/output/directory
```

The wrapper isolates and reconstructs exact source, runs regression,
native CLI and independent oracle, API accounting and mutation controls;
reproduced deterministic CLI/API/mutant streams must match the archived
evidence. All constituent gates were run on the exact final candidate,
and exact fresh-tree reconstruction was separately verified. The frozen predecessor packet completed the uninterrupted fresh wrapper and emitted APP2_REPRODUCTION_PASS. Its deterministic CLI, API and negative streams matched byte-for-byte. For additive-safe publication, the candidate-only API witness was renamed stats.go.in and is copied to a disposable output Go file before execution; that exact final materialization and API replay were independently run and matched byte-for-byte. No semantic or candidate source changes were made. The final wrapper differs from the passing predecessor only in this materialization step (and the packet manifest); the full final wrapper was not rerun as one uninterrupted procedure. No H7 CI or physical Android qualification was run.

## Deliberate boundaries and follow-up

This is a functional implementation candidate toward a more useful
general-purpose language. It is not native arbitrary in-manuscript
file access, asynchronous observation replacement, arbitrary live state
or checkpoint resumption. Source and named input must identify regular
files; trusted host path selection is not an adversarial filesystem
sandbox (Stat/Open path replacement could race and block). Source reads
and external output must cooperate; the publication boundary is one
writer call after EOF/Conclude and cancellation check. No promise to undo
already accepted bytes or interrupt a noncooperative external writer.
A reader API does not own arbitrary host resources. Input parse errors
strip untrusted payload and provide ordinal record number; canonical
execution errors retain manuscript location. This is agreement, not
authenticity or release acceptance; the original checksums, independent
oracle, release qualification and human approval remain mandatory.
No claims of general noninterference or security against a malicious
source manuscript deliberately choosing its final ordinary TEXT.

# Historical renewal journal — isolated longer-running execution research

## Authority and disposition

Base is the maintained Integration VIII commit
`00141f30c62c8296606b12af1a67ad30ace3f3a6`, tree
`74dce856804b7e7d916855a3ef7adc803350f65b`. The prebinding source checkpoint
is `8f34ad14011fb1ac603b945013664fb60f7cf1c0`, tree
`47da07c9176b4cb7ff23f40717bd7a7691e25061`. The complete bound candidate is
`4a03573c46d61c3bf45b69179fdf6c59f908d1cb`, tree
`57f126aded7949cddbd8b47cc55035adad10f0f1`.
The patch modifies twelve paths only. No maintained repository or remote
branch was changed. This is a research candidate requiring independent
review and separate authorization before any integration or activation.

The research objective is distinct from one-sided decisions and live
output: allow more than 1,024 accepted historical simulated actions without
unbounded in-memory history or silent loss. The explicit opt-in route is

    sic renewal-journal-preview <manuscript.sic> <new-private-directory> <max-events>

The existing renewal-preview, canonical, Runic and stream routes remain
unchanged in scope. There is no grammar change, new provider, real action
authority, indefinite monitor, or general asynchronous output mechanism.

## Design and invariants

1. Admission is canonical CHECK, requiring an actual renewal site. A
   caller-granted private directory must be freshly created after CHECK,
   before provider reads. Explicit event quota is 1..32,768. The unchanged
   canonical 1,000,000 cumulative charges and five-second measured
   memory observation age remain separately enforced.
2. Each accepted action appends an existing RenewalEvent to a preallocated
   private 128-entry pending buffer. Total accepted count = committed scalar
   count + pending length. Moving history does not replenish event quota
   or computation budget. Event text is separately bounded by existing
   23,827-byte ceiling.
3. At a full-buffer boundary prior to accepting the next action, transfer
   the existing, immutable historical prefix to a temporary file in the
   private host directory. Each file is sequence numbered and carries
   its 1-based first event and predecessor digest. Write, close, then
   same-directory rename is the local cooperative filesystem commit
   point; no successful rename means no committed advancement.
4. On successful transfer the scalar digest/count/sequence advance,
   every consumed entry is zeroed (including text and deadline
   references), and the same backing slice is reused. No list of old
   records or digests is retained by the executor. Encoding allocates a
   bounded transient chunk buffer; the maximum payload for 128 records
   is 3,049,856 bytes before serialization. A conservative serialized
   chunk bound is 18,332,160 bytes (six-fold escape expansion and
   envelope allowances). Host disk usage scales with quota; its worst
   conservative envelope at 256 chunks is 4,693,032,960 bytes.
5. Transfer concerns *historical evidence*, not a live recommendation.
   It never refreshes expired authority. Existing lifetime and final
   freshness checks execute again before any new acceptance. Final
   drain is permitted even after cancellation or refusal, preserving
   earlier accepted events as history only.
6. A failed transfer aborts without retry and retains the exact pending
   tail. Committed files remain distinct from the returned uncommitted
   tail; the receipt has accepted_events, committed_events, chunks,
   head_sha256, event_limit, chunk_events, journal_status. Runtime refusal
   plus failed final transfer is a combined error. Existing receipt
   output can also fail and the CLI then returns failure.
7. Only the unchanged balanced-branch preview is supported. Because
   action counts and costs are balanced, ordinary event-slot capacity
   and transfer scheduling are independent of old observation values
   in the deterministic model. Historical output itself intentionally
   reflects past observations. Real IO timing/failure dependence is
   not covered. A future integration with one-sided decisions must
   maintain virtual reserved action slots separately from visible event
   count and ensure transfer scheduling/failure semantics do not
   reintroduce retired-reading influence. A future integration with
   live output also requires a separately reviewed publication contract.

## Executable evidence

The focused tests use deterministic memory fixtures and an independent
formula for provider reads, generation increments, action boundaries and
logical steps. For N completed cycles the prescribed monitor produces
N+1 readings/generations, 2N+2 events, and 19+26N logical charges.

| Cycles | Readings | Charges | Accepted records | Chunks |
|---:|---:|---:|---:|---:|
| 0 | 1 | 19 | 2 | 1 |
| 63 | 64 | 1,657 | 128 | 1 |
| 64 | 65 | 1,683 | 130 | 2 |
| 511 | 512 | 13,305 | 1,024 | 8 |
| 512 | 513 | 13,331 | 1,026 | 9 |
| 600 | 601 | 15,619 | 1,202 | 10 |
| 5,000 | 5,001 | 130,019 | 10,002 | 79 |
| 16,383 | 16,384 | 425,977 | 32,768 | 256 |

The maximum tested event count uses the declared finite quota, not an
increased in-memory cap. Every case verified contiguous sequence,
first-event ordinals, exact accepted history, deadline validity and
hash chain, private files, terminal receipt and empty zeroed pending
backing slice. The collector is test-only and can use growing memory;
its memory usage is not presented as executor usage.

Other focused checks:

- 75 exact logical-budget boundaries and 13 independent host event-quota
  boundaries across full and partial chunk edges.
- 11 changed-reading pairs at initial, later and chunk-boundary
  generations; all other generations exactly matched expected history.
- 10 cancellation/expiration/transfer/final-transfer/provider-failure
  controls at event 129 and event 257. An earlier committed prefix
  remained intact, the failed chunk retained all 128 pending entries,
  and dual cancellation+final-transfer failure retained the single
  pending entry without reporting success.
- 16 concurrent contenders for one directory: exactly one owner, no
  reads by losers; five invalid/preexisting-directory admission controls.
- Ten storage-only maximum-width payload chunks, including worst-case
  control-byte JSON escaping. All 1,280 transferred backing slots
  explicitly checked for zeroed values and cleared references. This
  is an ownership/retention bound, not a measurement of process RSS.
- Four direct deterministic parity cases with the old renewal-preview
  execution path.

The independent Python actual CLI oracle ran the measured memory monitor
with 0, 64, 600, 2,500 cycles and the explicit 1,024 event quota-failure case.
The 2,500-cycle case accepted 5,002 records, 40 chunks and exactly 65,019
logical charges. Both original and candidate old preview stopped at 1,024
events and 13,321 charges. Every measured decision was computed from
its own recorded reading, checked against an independent threshold oracle.

Actual Linux subprocess filesystem fault controls:

- Kernel regular-file size limit 1 KiB with SIGXFSZ ignored: a true
  write failure during the first chunk, zero committed files, exact 128
  events retained in receipt, terminal failure.
- Receipt stdout directed to /dev/full: terminal failure, all 1,202
  previously committed records preserved in files. Without a terminal
  receipt this is only an observed prefix, not a trusted completion
  attestation.
- Combined kernel write and /dev/full receipt failures: terminal failure,
  no committed file, and pending history cannot be recovered. This
  negative result is expressly outside the durability guarantee.
- Actual SIGINT after observing the first chunk: return status 130,
  prior history retained and no DONE.
- Five real CLI admission/ownership refusals.
- Six independent oracle archive controls caught (missing chunk,
  broken chain, wrong ordinal, rehashed wrong decision, rehashed late
  acceptance, rehashed duplicate event).

## Qualification

The prior 53 diagnostic identities and reference counts are preserved.
Positions and hashes refreshed for the moved diagnostic references.
AIC source authority rebind covers 118 files and 31 static identities.
All 118 actual static CLI comparisons and 57 malformed/stale/unsupported
controls passed, and all 175 process outcomes were exactly preserved
after removing the three deliberately rebound baseline identity fields.
Two additional direct requests for journal execution were refused by AIC.
Draft 2020-12 schema checks accepted all 175 rows and rejected six negative controls.
The exact bound process stream SHA-256 is
`fea89644cf7ccc5e125b67be0caaece55ec2adb12e449f5a5aa6547c1ecea91b`.
The journal is a separate CLI authority, not an AIC operation.

The patches and original local commit objects reconstruct both exact
trees/commit IDs from maintained main; independently tested in a fresh
clone.
The source-mutant campaign uses an isolated clone, not the qualified tree.
All eleven deliberate source mutants were caught by executed tests:
retained payload, lost prefix count, incorrect predecessor hash, reset
quota, ignored transfer failure, discarded tail, omitted final drain,
omitted chunk drain, lost exclusive ownership, omitted lifetime and freshness checks.
All seven focused test families passed both ordinary and Linux race runs.
Full clean-tree Linux/AMD64 H7 and H68 qualification passed with race=1
on Go 1.26.4 at the exact bound candidate commit, including all five
package suites, 12 H66 process cases, 21 decoy controls, vet and build.
The compiler full ordinary and race suites completed in 98.498 and
268.216 seconds respectively under concurrent workloads; these are
qualification runtimes, not performance comparisons.

## Required limits

No durable exactly-once or restart/recovery guarantee is established.
A crash or power loss can invalidate rename/directory durability; no
fsync/persistence claim is made. Cooperative local filesystem semantics
are assumed; hostile path replacement, symlink races, network/ambiguous
rename semantics and malicious host are outside this witness. Cleanup of
failed temporary writes is best effort; a .pending artifact may remain
on cleanup failure, and must not be interpreted as a committed chunk.
There is no authenticity claim from a digest chain alone, and reports
may include sensitive data. Do not interpret historical text as a live
action instruction. I/O may block on a slow or faulty filesystem;
there is no asynchronous cancellation guarantee for the host transfer
itself. No raw actual measured memory values are included in this report.
The test provider and fixture hooks are internal test mechanisms only,
not public user callbacks or action grants.

The reproduction script has a portable real-CLI mode (verified on Linux):
only kernel RLIMIT_FSIZE/devfull fault controls and Linux race/mutation
qualification are skipped off Linux; real reading cycles, quota, archive
controls, old cap, cancellation and ownership tests still run.
No physical Fold execution was performed for this candidate.

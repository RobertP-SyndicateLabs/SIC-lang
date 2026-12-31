# APP.5 — native bounded data/text/exact decimal research

## Identity and disposition

Executable isolated research on maintained documentation-only Integration VIII
main `5e346d7125f367e3ea2890ce1bf01167160fb0c1`, exact tree
`18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`.

Prebind `b5753d99f29133ede5c1d5c489f0eb48ce2442ba`,
tree `49d3f37ab66e3ceadcd67b45592077d569197f9e`; final candidate
`1266b471247fdc0390bb869e43eb02a79ed31f8e`,
tree `5234dd32d93d63fd0febd184fe36a746dcfea4b6`. 24 paths, +765/-118,
including AIC bindings, grammar, tests, documentation and one native
application. Exact two-stage reconstruction in a fresh local clone passed.
Full candidate patch SHA-256
`5700674aa0dec85380279c5eec559aef98594d163c39ee1f26f985353864380d`.

This is capability research, not broad language adoption. No maintained or
remote branch is changed; physical Android reproduction remains separate.

## Why it matters

The maintained structured primitives COUNT/KEYS/MERGE/EXTRACT and strict
JSONL source make bounded data workflows possible, but dynamic members and
lists traditionally need TEXT serialization and reparse to construct updates.
Decimal JSON scalar numbers are refused rather than approximated. These are
practical gaps when solving data tasks that Python users would expect to be
straightforward. APP.5 supplies four native, typed, composable operations
inside the candidate canonical executor, without a hidden Python implementation:

| Research syntax (not final grammar) | Actual typed operation |
|---|---|
| `FIELD(key,value)` | Construct a singleton immutable CODEX; exact valid TEXT key and existing JSON-domain member. |
| `APPEND(list,value)` | Construct a new immutable LITANY, preserving order and unchanged original. |
| `SPLIT(text,delimiter)` | Split on one exact Unicode scalar, keeping empty intervals, including an empty input. |
| `DECIMAL(text)` | Interpret ASCII signed exact decimal to normalized FRACTION. |

The contextual forms require immediate following parentheses. Names remain
ordinary bare identifiers; no new globally reserved keyword. See
GRAMMAR_PROPOSAL.md for separate literary alternatives and the associated
compatibility decisions. They have not been implemented or adopted.

The decimal lexical contract is `[+-]?[0-9]+(\.[0-9]+)?` with explicit
4,096-byte conversion ceiling; no exponent, whitespace, locale, non-ASCII
digits or approximate float. It preserves normalized exact fractions and
signed values, including zero normalization; numerical component ceiling
remains unchanged. FRACTION is not a JSON member domain. Ordinary strict JSON
and decimal/exponent number rejection are unchanged. SPLIT is a literal
single-scalar split, not a CSV parser, regular expression, Unicode
normalizer, or multi-delimiter tokenizer.

All expressions use canonical structural entry charges, operands in source
order, and bounded scanned/copy lifetime checkpoints. Retained observation
dependencies and consequential continuation marks survive. Protected
dependencies are conservatively rejected before evaluating operands,
including a sibling division by zero; runtime taint defense remains.
No new host effect or protected data functionality is claimed.

## Native practical application

The synthetic invoice pipeline, `examples/invoice_data_preview.sic`, consumes
LF-terminated JSONL with the sole field `{"invoice":"ID|price|tag"}`.
SIC owns field validation, trim, Unicode-scalar split, case normalization,
duplicate invoice detection, cents normalization, sign/range policy, and
aggregation. A price is parsed as exact FRACTION and multiplied by 100,
then INTEGER conversion refuses any sub-cent amount, not silently rounding.
Refunds are exact negative cents. Native FIELD/MERGE/APPEND construct all
state updates; only the initial empty structures use one MANIFEST literal.
Conclude inscribes final ordinary JSON once. No Python handles decisions,
state construction, or computation in this actual application.

The explicit `sic stream-data-preview source.sic [input.jsonl]` research
route widens the existing stream expression allowlist to these operations and
temporary exact fractions; original stream explicitly refuses it, while both
profiles still agree on previously admitted stream source. Existing file/stdin
and state/record/total/output limits remain in force, no broad I/O authority,
observations, protected state, effectful WORK, arbitrary CSV parsing,
external job actions, or implicit route selection. This example is intentionally
bounded to 100 invoice entries and single-currency integral cents; no financial
service or universal data processing claim.

## Qualification evidence

* Actual CLI executed 519 exact decimal forms with independent Python
  Decimal-to-Fraction oracle, including mixed signs/leading/trailing zeros and
  the 4,096-byte bound. 17 malformed/excess decimal forms refused. Exact
  decimal output stream SHA-256
  `a40441aad199171979a157838bf8fbd0b13f6baccd33b0e029d001aec758dec6`.
* 256 actual immutable collection original/new output pairs against Python
  list/object oracle; Unicode delimiters and exact Unicode keys, preserving
  empty intervals, no alias mutation. 96 generated invoice datasets (2,375
  records) against Python exact Decimal-derived cents, including empty and
  100-row boundary. Independent normalized result SHA-256
  `eaee35e84761549f392f7789401878745ca86b7caa16cd512531d463c7abbb80`.
  File/stdin replay identical on selected data; 18 malformed/application-domain
  refusals, all no partial stdout (including duplicate IDs, decimal JSON wire,
  sub-cent values, range, empty fields, missing LF and capacity).
* 72 actual base/candidate ordinary source comparisons using all four proposed
  names in lower/upper/mixed case, with immediate and blank-line mutations,
  FRACTION operands and SUMMON followed by ordinary mutation. 24 targeted Go
  name/mutation cases and 11 malformed/wrong-domain admissions.
* Exact/excess 4,096-byte decimal lexical limit, structured 65,536 nodes,
  4 MiB byte limit and depth limit, malformed UTF-8/separators and 32 concurrent
  immutable appends. No full heap or physical timing bound is established.
* Each operation verified at exact logical charge, all 11 sub-operation budget
  cutoffs and 37 cancellation prefixes (FIELD 3/6; APPEND 3/8; SPLIT 3/11;
  DECIMAL 2/12 charges/polls); checked protected cases pre-evaluation,
  stale provenance propagation and later publication refusal. The invoice
  witness retained 349 exact total budget cutoffs with no partial stdout.
* Maintained ordinary stream still refuses this new manuscript before input.
  Actual CLI old route and research profile agree on old stream sum.
  Single and nested Runic refuse the new decimal-bearing INTEGER WORK;
  no automatic fallback. The canonical ordinary route retains old behavior.
* Full prior AIC process reference: all 175 rows equal after removing only
  three rebound identity fields, 5 new rows (two static passes, three
  refusals), 123 direct CHECK comparisons and 57 malformed/stale/unsupported
  controls; schema validation 180 rows and six schema negatives; explicit
  AIC execution requests for the new stream operation refused twice. Exact
  stream SHA-256 `0f10c3190550d16dcec6e223dfb2913d506f639c2aa8f158d048177806784df3`.
* H60/H61 preserve 53 diagnostic identities, all original source-file and
  declaration-symbol sets and 32 source hashes. Three existing runtime
  codes add one reviewed reference each (C1-R001 resource limit, C1-R003
  operand/conversion, C1-R021 protection); no new identity. AIC has 118
  checked authority files and 31 static identities.
* All eight executable one-change controls caught: ignored decimal sign,
  incorrect decimal scale, dropped empty SPLIT interval, APPEND prefix
  overwrite, APPEND ceiling omission, pre-evaluation protection omission,
  native provenance omission, and weakened old stream admission. Mutants
  executed through Go overlays and never modified the candidate tree.
* Full H7/H68 Linux race=1 PASS on exact candidate, all five packages;
  compiler ordinary/race 98.337s/245.008s under concurrent research load,
  not a performance comparison. H68 named 21 contracts and decoy controls,
  H66 12 process cases, vet/build and clean-tree checks passed.

## Limits and follow-on

This is not a Python replacement claim, a decimal floating-point type,
a general data processor, an optimizing collection update algorithm, a
general I/O capability or a proof of language-wide confidentiality. Native
APPEND uses copy-on-update of the list spine, and all operations are bounded
by existing logical/resource policies. Repeated appends may cost quadratic
total host work even though entry charges are fixed. SPLIT and DECIMAL have
cooperative checkpoints; there is no real-time or host allocation guarantee.
Unicode case transformation for the application uses existing Go semantics;
Python oracle selected compatible specimens, not equivalence for every
Unicode case mapping. No Android timing, race or correctness result is
claimed here.

Future steps: decide literary grammar separately; extend exact decimal
formats (including deliberate exponent policy) only after controlled analysis;
broaden collection builders and indexing with bounded ownership; independent
practical file/stream workload families and measured performance; full
general-purpose libraries and cross-language distillation remain open.

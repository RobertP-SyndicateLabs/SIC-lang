# Integration VIII — contextual mutation compatibility correction

Independent reviewers identified an ordinary mutation immediately following a
SUMMON WORK invocation as a compatibility regression in the original FRESH.7
PR #14. The earlier ARM64 qualification and CI are retained as historical
evidence for the original tree only. This correction requires its own
physical and CI qualification.

## Exact identities and scope

- Maintained parent 540cd017fc7090c27f6e1944537b5027230982f7.
- Original public PR head b8cae96293d824d17b274dae8060b0c668a4b999,
  tree 603e2c2d16d5d411e0c0fc5240f478191e3bf5af.
- Corrected public head 6e270c615eb866539f1cf55f7fddee55d2783f43,
  tree 74dce856804b7e7d916855a3ef7adc803350f65b.
- Local deterministic corrected commit 9dcf900127e2008f5831bd0e23a6ebda5e500729
  with the same tree and original PR head as parent.
- Seven correction paths; only one production parser file changes behavior.
  One permanent test file added; H61, AIC and schema commitments rebound.
  H60 registry and diagnostic meanings remain unchanged.
- Combined PR: 23 paths, +1,489/-157 against maintained main.

The parser already has a contextual mutation recognizer, becomesMutation().
After the optional invocation lookahead skips newlines, a later-line
RENEWING identifier followed directly by contextual BECOMES is recognized
as the existing mutation instruction and lookahead is rewound. Same-line
malformed clauses are not reinterpreted; the explicit malformed-clause
diagnostic remains. Genuine multiline RENEWING OBSERVATIONS remains
supported. No evaluator, lifetime, scope, action ledger, Runic or other
execution semantics were modified.

## Differential evidence

Independent deterministic matrix: four spellings of the name, three
spellings of BECOMES, with/without argument, three physical line-break
variants, inside/outside a loop = 144 valid programs. Maintained main
accepted every case with exact output 7 then 8. Original PR failed every
case with C1-P002 expected OBSERVATIONS after RENEWING. Corrected candidate
accepted all 144 with exact output. All 144 also passed actual canonical
CLI execution, canonical analysis and AIC CHECK; malformed same-line
clause refused. This is separate from the external reviewer's million-case
experiment (not reproduced here).

Original FRESH.7 focused and supplemental tests and independent oracle
reproduced, including multiline clause and four malformed phrases, 98
budget cutoffs, 75 paired cases, 19 preinput refusals, 32 concurrent
invocations, three live waits, 294 opposite-decision prefixes, 1,024
changed-sample pairs and 1,301 generations. All 175 original AIC process
rows identical after stripping only the three rebound identity fields;
all 165 historical rows retained. 118 CLI comparisons and 57 malformed
or stale controls passed; 175 schema responses and six negative witnesses
passed. Source registry contains the same 53 identities and 32 source
fingerprints; manifest 116 authorities and 31 static identities.

APP.4 fresh replay rebound the original harness's two expected input
identities to the corrected tree and corrected full patch. Original
historical evidence remained unchanged. Both ordinary and race fixture
oracles matched 91 observations, 98 logical cutoffs; twelve oracle
selfcheck mutants caught. Real CLI checks covered 82 observations,
163 historical records and cancellation preserving three events. No
effectful external actions. Vet and build passed.

## Prebinding reproduction

Reconstruct the prebind snapshot by applying prebind.patch to the original
public PR head, then verify prebind.txt. The prebind commit uses the
original PR head as parent, author and committer SIC research
(research@example.invalid), dates 2026-12-31T15:03:00Z and message
"Integration VIII contextual compatibility before AIC rebinding".
The final repair.patch independently yields the corrected tree. The local
corrected commit used the same identities, dates 2026-12-31T15:04:00Z,
message "Integration VIII: preserve adjacent contextual mutation".
Public commit metadata is not claimed to equal the synthetic local ID.

## Physical requalification

fold.sh takes the repository, corrected public commit and a new empty
output directory. It independently verifies the exact tree, path lists,
prior immutable packet manifests, and reruns the main/old/corrected
compatibility matrix, corrected full focused tests and H7/H68, AIC,
build/vet, and APP.4 real and fixture replay. Android race and optional
schema validation are explicitly separated. Do not merge until the
corrected exact tree passes CI and Fold and separate authorization is
received. Interop.2 and FV.1i remain unchanged research, not integrated.

## Corrected Linux gate

Full H7/H68 ordinary and race qualification PASS on the exact corrected
tree (race=1), all five packages, Go 1.26.4 Linux AMD64. All eleven
original compiling evaluator/grammar mutants caught in fresh isolated
overlays. See evidence/h7.log and evidence/mutations.log. The Android run
remains required; no performance or production readiness claim is made.

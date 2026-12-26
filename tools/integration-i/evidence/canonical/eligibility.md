# I-A eligibility and exact-source boundary

Candidate parent is the exact main checkpoint 258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e.
Candidate 525fe84d237c9c9ab6bc67166049a575801e151a,
tree 042c67b335d4dc34191307c89abf3ef74e55f604.
Local only; no remote main, branch or release changes.

44 files (2659 insertions, 170 deletions): exact maintained canonical and
compiler directories and H60/H61 JSON files from donor ef70e8da56827e913befd8228362f090f64dc88d.
All 44 files are byte-identical to donor and every other tracked path
is byte-identical to pinned main, verified by both scoped git diffs.
CLI, go.mod, go.sum, lexer/parser/token vocabulary, public docs and
all research files remain unchanged. No Runic adapter, research overlay,
PGO profile/default or additional execution mode.

Maintained changes cover marker-free/private owned iteration reads,
conservative checked-tree guard planning and consequence routing,
lazy/compact binding storage, bounded small invocation arguments,
mutation-only loop/capture frame handling, exact integer and fraction
representations/arithmetic, and bounded structured JSON integer-array
fast decoding. The donor retains the original conservative paths when
a checked tree or marker-free ownership cannot be established. Unsupported
research variants (guard walk/fused guard/row writes) are not harvested.
See provenance.txt for the 18 source-touching commits and inventory.txt
for exact file list.

H60 comparison: all 53 diagnostic codes/families and per-source
reference counts unchanged; physical source coordinates refreshed.
H61 content apart from registry SHA and source SHA fingerprints unchanged.
The candidate registry Go package passed. No semantic taxonomy change.

## Prior evidence (not attributed to candidate without rerun)

- Donor's tracked maintained H.8g qualification and source boundaries:
  https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/ef70e8da56827e913befd8228362f090f64dc88d/tools/benchmarks/dot/evidence/2026-12-20-config-qualification/README.md
  The report describes actual maintained CLI policy/differential suite,
  Linux test/vet/race and prior timing screen; its owner Fold evidence
  specifically refers to the earlier generated overlay, NOT this candidate.
- H.8c dedicated JSON size/provenance qualification:
  https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/b95b738f894121da23f3b3d2161865e14e63554e/tools/benchmarks/dot/evidence/2026-12-19-h8c-json
- Donor exact source and review-follow-up:
  https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/ef70e8da56827e913befd8228362f090f64dc88d
- Owned-plan hardening evidence:
  https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/ef70e8da56827e913befd8228362f090f64dc88d/tools/benchmarks/dot/evidence/2026-12-20-owned-plan-hardening

Prior evidence is rationale for the narrowly bounded source selection, not
a substitute for testing the exact main-based tree. Native Fold and
noninferiority gate are separate pending obligations. No broad performance,
race-freedom, confidentiality, production-release or portable-host claim.

#!/usr/bin/env python3
"""Review-derived Integration VII capability text, then exact identity regeneration."""
import json,pathlib,subprocess,sys
repo,aic=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
runtime_commit="8fd59f3ab436cdb874e1015285748b79fbe56143"
runtime_tree="3f97d4c173b3582fedc967265b7e5c92a42fdb68"
f=repo/"internal/aic/capabilities.json"
m=json.loads(f.read_text());assert m["baseline_commit"]=="f9963d434850457e7fa5917676a0bee28cb27471"
b=m["language_capability_boundary"]
m["research_revision"]="AIC.1c Integration VII exact union"
b["runic_nested_preview"]="Explicit sic runic-nested named ordinary INTEGER WORK; acyclic reachable calls and ordinary return captures, exact add/subtract/multiply/negation/quotient/remainder (truncation toward zero, dividend-signed remainder, zero-divisor refusal), comparisons, branches and loops. Transient compound guards combine BOOLEAN literals and admitted INTEGER comparisons using AND, OR and NOT: short-circuit skips RHS execution/charges, but both operands undergo static CHECK and independent source/flow admission. Reached operands retain source diagnostics, numerical ceiling and cancellation/budget ordering. Complete manuscript CHECK required; MAIN is not executed by named selection; no automatic fallback."
b["runic_nested_exclusions"]=["recursion/cyclic WORK graph","protected or EPHEMERAL bindings","sealed/context-acquiring WORKs","FRACTION, TEXT and non-INTEGER data values; no Boolean bindings, arguments, returns or equality","COUNT, KEYS, MERGE or other collection operations","other effects, observation, parallelism, external interaction"]
assert "compound logical expressions" in b["runic_preview_exclusions"]
b["runic_preview_exclusions"].append("COUNT, KEYS, MERGE or other collection operations")
b["authorities"].append("docs/COLLECTION_PROFILE.md")
b["authority_sha256"]["docs/COLLECTION_PROFILE.md"]="0"*64
assert "INTEGER, TRUTH, TEXT" in b["stream_profile"]["input"]
b["stream_profile"]["input"]=b["stream_profile"]["input"].replace("INTEGER, TRUTH, TEXT","INTEGER, BOOLEAN (JSON true/false), TEXT")
b["ordinary_collection_expressions"]={
 "scope":"Canonical ordinary CODEX/LITANY immutable expressions; contextual vocabulary, no new global reserved words. Admitted by explicit stream profile in its otherwise ordinary effect-free scope; both Runic routes exclude these expressions.",
 "COUNT":"Immediate CODEX field or LITANY item cardinality as INTEGER; no recursive traversal.",
 "KEYS":"CODEX to LITANY of exact TEXT keys in ordinal UTF-8 order.",
 "MERGE":"Immutable shallow CODEX union; right same-key value replaces the whole left member, no recursive or in-place merge. Fresh owning slices, immutable nested members may be shared.",
 "governance":"Existing logical expression accounting, resource ceilings, lifetime and observation dependency checks; potential protected operands rejected before payload evaluation. KEYS/MERGE check lifetime for every component. No new I/O authority or generic sort/list mutation."
}
b["authority_note"]="The precise runtime and CLI sources, grammar, semantic contracts and qualified runtime-only Integration VII union snapshot govern supported boundaries. Historical isolated-candidate labels in H62/STREAM_PROFILE and README do not override the exact combined snapshot. Runtime eligibility is independent of static CHECK."
f.write_text(json.dumps(m,indent=2,ensure_ascii=True)+"\n")
subprocess.run([sys.executable,str(aic/"refresh_manifest.py"),str(repo),"--write","--baseline-commit",runtime_commit,"--baseline-tree",runtime_tree],check=True)
subprocess.run([sys.executable,str(aic/"refresh_manifest.py"),str(repo)],check=True)

from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
lane=sys.argv[2]
subprocess.run([sys.executable,"-B","-O",str(here.parent/"2026-12-20-private-row-reads/prepare.py"),str(root),"overlay"],check=True)
if lane=="baseline":sys.exit()
def patch(file,a,b):
    p=root/"compiler"/file
    s=p.read_text()
    if s.count(a)!=1:raise RuntimeError((file,a,s.count(a)))
    p.write_text(s.replace(a,b))
(root/"compiler/dot_private_writes.go").write_bytes((here/"writes.go.txt").read_bytes())
(root/"compiler/dot_private_writes_test.go").write_bytes((here/"writes_test.go.txt").read_bytes())
patch("storage.go","""sigils.mu.Lock()
	sigils.generation.Store(nil)
	defer sigils.mu.Unlock()

	if sigils.markerFree && (protect""","""if dotFastPrivateWrite(sigils,name,entry,protect) {return}
    sigils.mu.Lock()
	sigils.generation.Store(nil)
	defer sigils.mu.Unlock()

	if sigils.markerFree && (protect""")
patch("canonical_bridge.go","""if _, _, exists := frame.resolve(name); exists {
		e.fail(
			"C1-R002", span,""","""_, _, exists := frame.resolve(name)
    e.finishEstablish(frame,name,value,span,invisible,exists)
}

func (e *canonicalExecutor) finishEstablish(frame *canonicalFrame, name string, value sicValue,
    span canonical.Span, invisible, exists bool) {
    if exists {
		e.fail(
			"C1-R002", span,""")
patch("canonical_bridge.go","""case canonical.Establishment:
		if owner, _, exists := frame.resolve(instruction.Name); exists && owner.context[instruction.Name] {""","""case canonical.Establishment:
        knownOwner, _, knownExists := frame.resolve(instruction.Name)
        if knownExists && knownOwner.context[instruction.Name] {""")
patch("canonical_bridge.go","""e.establish(
			frame,
			instruction.Name,
			outcome.value,
			instruction.Span,
			invisible,
		)

	case canonical.Mutation:""","""if dotReusePrivateLookup && frame.sigils.dotOwnedRow && frame.sigils.markerFree {
            // Expression in the private-body allowlist does not mutate any
            // lexical table. Preserve duplicate refusal after evaluation.
            e.finishEstablish(frame,instruction.Name,outcome.value,instruction.Span,invisible,knownExists)
        } else {
            e.establish(frame,instruction.Name,outcome.value,instruction.Span,invisible)
        }

	case canonical.Mutation:""")
if lane=="count":
    patch("dot_private_writes.go",
        "sigils.entries[name]=entry","dotWriteHits++\n    sigils.entries[name]=entry")
    patch("canonical_bridge.go",
          "e.finishEstablish(frame,instruction.Name,outcome.value,instruction.Span,invisible,knownExists)",
          "dotReuseHits++\n            e.finishEstablish(frame,instruction.Name,outcome.value,instruction.Span,invisible,knownExists)")
    p=root/"compiler/dot_private_writes.go"
    p.write_text(p.read_text()+"\nvar dotWriteHits, dotReuseHits int\n")
    (root/"compiler/dot_private_writes_count_test.go").write_bytes((here/"count_test.go.txt").read_bytes())

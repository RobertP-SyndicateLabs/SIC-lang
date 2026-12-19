import subprocess
import sys
from pathlib import Path

d=Path(__file__).resolve().parent
root=Path(sys.argv[1]).resolve(strict=True)
subprocess.run([sys.executable,str(d.parent/"2026-12-19-same-binary-syntax"/"prepare.py"),str(root)],check=True)
p=root/"compiler/canonical_bridge.go"
s=p.read_text()
replacements = (
    ("type canonicalExecutor struct {","type canonicalExecutor struct {\n\tsyntaxRepeatAt int"),
    ("output, owner, true)","output, owner, -1)"),
    ("owner *CanonicalAltarService, memo bool,","owner *CanonicalAltarService, repeatAt int,"),
    ("if memo {\n\t\texecutor.syntaxShapes = make(map[*canonical.Expression]consequenceShape)\n\t}",
     """if repeatAt < 0 {
		executor.syntaxShapes = make(map[*canonical.Expression]consequenceShape)
	} else {
		executor.syntaxRepeatAt = repeatAt
	}"""),
    ("compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)\n\t\tfor {",
     """compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
		completedBodies := 0
		for {"""),
    ("""				canonicalIterationStorage(frame, needsFrame, compactCapture),
			)

			if result.returned {
				return result
			}
		}""",
     """				canonicalIterationStorage(frame, needsFrame, compactCapture),
			)
			if result.returned {
				return result
			}

			// Only a normally completed iteration witnesses a loop returning
			// to the same condition. This selects syntax memoization, never
			// permission, protected values, or the result of a live check.
			if e.syntaxRepeatAt > 0 {
				completedBodies++
				if completedBodies >= e.syntaxRepeatAt {
					e.syntaxShapes = make(map[*canonical.Expression]consequenceShape)
					e.syntaxRepeatAt = 0
				}
			}
		}"""),
)
for old,new in replacements:
    if s.count(old)!=1:
        raise SystemExit(f"unexpected source anchor: {old!r}")
    s=s.replace(old,new)
p.write_text(s)
(root/"compiler/same_binary_probe_test.go").unlink()
(root/"compiler/delayed_syntax_probe_test.go").write_bytes((d/"delayed_syntax_probe_test.go.txt").read_bytes())

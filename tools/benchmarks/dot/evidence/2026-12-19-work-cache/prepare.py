import subprocess
import sys
from pathlib import Path

here = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve(strict=True)
mode = sys.argv[2]
if mode not in {"timing", "counts"}:
    raise SystemExit("expected timing or counts")
holdout = here.parent / "2026-12-19-syntax-holdout"
subprocess.run([sys.executable, str(holdout / "prepare.py"), str(root), mode], check=True)

def replace(p, old, new):
    source = p.read_text()
    if source.count(old) != 1:
        raise SystemExit(f"unexpected source anchor in {p.name}: {old!r}")
    p.write_text(source.replace(old, new))

compiler = root / "compiler"
bridge = compiler / "canonical_bridge.go"
replace(bridge, "type canonicalExecutor struct {", """type canonicalExecutor struct {
    dotLastWork *canonical.Undertaking
    dotWorkRun int8""")
replace(bridge, "if repeatAt < 0 {", """if repeatAt == -16 {
        executor.syntaxRepeatAt = 16
        executor.dotWorkRun = -1
    } else if repeatAt < 0 {""")
replace(bridge, "\tincomingControl := e.controlObservation\n\tlocalConvergence := observationWorkConverges(work)", """
    // Research only: remember one admitted WORK identity, not seal, bindings,
    // authority, contextual provenance, outcomes or any runtime values.
    // Admit memoization on actual repeated entry, not after the final body.
    if e.syntaxRepeatAt > 0 && e.dotWorkRun < 0 {
        if e.dotLastWork == work {
            e.dotWorkRun--
            if e.dotWorkRun == -17 {
                e.syntaxShapes = make(map[*canonical.Expression]consequenceShape)
                e.syntaxRepeatAt = 0
                e.dotLastWork = nil
                e.dotWorkRun = 0
            }
        } else {
            e.dotLastWork = work
            e.dotWorkRun = -1
        }
    }
    incomingControl := e.controlObservation
    localConvergence := observationWorkConverges(work)""")
p = compiler / "delayed_syntax_probe_test.go"
replace(p, '"repeat16": 16}', '"repeat16": 16, "work16": -16}')
p = compiler / "holdout_probe_test.go"
replace(p, "[]int{1,128}", "[]int{1,16,17,128}")
replace(p, "    return result", """    source := canonicalTestHeader +
        "WORK A:\\nSAY: 1\\nCEASE WORK.\\nWORK B:\\nSAY: 2\\nCEASE WORK.\\nWORK MAIN:\\n"+
        strings.Repeat("SUMMON WORK A\\nSUMMON WORK B\\n", 64)+"CEASE WORK.\\n"
    result["alternating"] = capacityProfileCase{source:source, output:strings.Repeat("1\\n2\\n",64)}
    return result""")
if mode == "counts":
    replace(p,'"work-1","work-128"', '"work-1","work-16","work-17","work-128","alternating"')
    replace(p,'"plain","eager","repeat1","repeat16"', '"plain","eager","repeat1","repeat16","work16"')
    replace(p,'if threshold<0 {', 'if threshold == -16 { e.syntaxRepeatAt=16; e.dotWorkRun=-1 } else if threshold<0 {')
    replace(p,'t.Logf("%s %s active=', '''if mode == "work16" {
                switch name {
                case "work-1", "work-16", "alternating":
                    if e.syntaxShapes != nil { t.Fatalf("%s: unexpected cache activation", name) }
                case "work-17", "work-128":
                    if e.syntaxShapes == nil || e.dotShapeHits == 0 {
                        t.Fatalf("%s: expected cache activation and hits", name)
                    }
                }
            }
            t.Logf("%s %s active=''')

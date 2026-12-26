#!/usr/bin/env python3
"""Create the independent four-lane harness using the pinned historical oracle."""
import pathlib, sys
source=pathlib.Path(sys.argv[1]).read_text()
s=source[source.index('func TestR3C1Timing('):source.index('\nfunc r3c1Includes(')]
def once(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
once('TestR3C1Timing','TestR3C1BTiming')
once('SIC_R3C1_SESSION','SIC_R3C1B_SESSION')
once('SIC_R3C1_FOCUS','SIC_R3C1B_FOCUS')
once('fmt.Printf("COVERAGE,%d,%s,%d,%d\\n", session, shape.name, s.total, s.proved)',
     '''sel, ss := r3c1bPrep(t, src)
        fmt.Printf("COVERAGE,%d,%s,%d,%d,%d,%t,%d\\n", session, shape.name, s.total, s.proved, ss.proved, ss.selected, ss.visits)''')
once('if focus && n != 10000 {','if (focus && n != 10000) || (!focus && n == 0) {')
once('blocks := 4','blocks := 5')
once('blocks = 7','blocks = 9')
once('[]string{"generic", "specialized", "noise"}','[]string{"generic", "specialized", "selective", "noise"}')
once('(pos + block + session) % 3','(pos + block + session) % 4')
once('k = 2 - k','k = 3 - k')
once('q = spec\n\t\t\t\t\t\t\t\t}', '''q = spec
                                } else if lane == "selective" {
                                    q = sel
                                }''')
once('} else {\n\t\t\t\t\t\t\t\t\t\tq, err = PrepareRunicPreview(src, previewFile, "Compute")',
     '''} else if lane == "selective" {
                                        var st r3c1bStats
                                        q, st, err = r3c1bPrepare(src, previewFile, "Compute")
                                        if st.declined != "" { panic(st.declined) }
                                    } else {
                                        q, err = PrepareRunicPreview(src, previewFile, "Compute")''')
pathlib.Path(sys.argv[2]).write_text('package compiler\n\nimport ("context";"fmt";"math/big";"os";"strconv";"testing")\n\n'+s+'\n')

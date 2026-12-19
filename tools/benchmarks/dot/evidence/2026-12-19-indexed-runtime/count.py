from pathlib import Path
import sys

p=Path(sys.argv[1])/"compiler"
q=p/"dot_index.go"
s=q.read_text()
for a,b in (
    ("func dotIndexedFrame(parent *canonicalFrame, p *dotRowSlotPlan) *canonicalFrame {",
     "func dotIndexedFrame(parent *canonicalFrame, p *dotRowSlotPlan) *canonicalFrame {\n dotIndexFrames++"),
    ("return v, true, protected","dotIndexHits++\n return v, true, protected"),
):
    if s.count(a)!=1: raise SystemExit("unexpected counter anchor")
    s=s.replace(a,b)
q.write_text(s)
(p/"dot_index_count_test.go").write_text('''package compiler
import ("bytes";"testing")
var dotIndexFrames,dotIndexHits int
func TestDotActualIndexCount(t *testing.T) {
    old:=dotSlotProbe
    defer func(){dotSlotProbe=old}()
    dotSlotProbe=true
    for _,f:=range rowProfileFixtures(t) {
        dotIndexFrames,dotIndexHits=0,0
        var out bytes.Buffer
        err:=ExecuteCanonical(f.Source,profileName,&out)
        if rowProfileStatus(err)!=f.Status || out.String()!=f.Output {t.Fatal(f.Limit,err)}
        want:=f.Limit-16
        if f.Status!="ok" {want++}
        if want<0 {want=0}
        if dotIndexFrames!=want || (want>0 && dotIndexHits==0) {t.Fatal(f.Limit,want,dotIndexFrames,dotIndexHits)}
        t.Logf("rows=%d indexed_frames=%d valid_direct_reads=%d",f.Limit,dotIndexFrames,dotIndexHits)
    }
}
''')

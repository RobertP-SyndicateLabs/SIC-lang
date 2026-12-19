from pathlib import Path
import sys
p=Path(sys.argv[1])/"compiler"
q=p/"dot_map_reuse.go"
s=q.read_text()
for a,b in (
    ("f := newCanonicalFrame(parent)","dotReusedFrames++\n if reclaimed!=nil {dotReusedBackings++}\n f := newCanonicalFrame(parent)"),
):
    if s.count(a)!=1:raise SystemExit("unexpected counter anchor")
    s=s.replace(a,b)
q.write_text(s)
(p/"dot_map_reuse_count_test.go").write_text('''package compiler
import ("bytes";"testing")
var dotReusedFrames,dotReusedBackings int
func TestDotReusableCounts(t *testing.T) {
    old:=dotSlotProbe
    defer func(){dotSlotProbe=old}()
    dotSlotProbe=true
    for _,f:=range rowProfileFixtures(t) {
        dotReusedFrames,dotReusedBackings=0,0
        var out bytes.Buffer
        err:=ExecuteCanonical(f.Source,profileName,&out)
        if rowProfileStatus(err)!=f.Status || out.String()!=f.Output {t.Fatal(f.Limit,err)}
        want:=f.Limit-16
        if f.Status!="ok" {want++}
        if want<0 {want=0}
        if dotReusedFrames!=want || dotReusedBackings!=max(0,want-1) {t.Fatal(f.Limit,want,dotReusedFrames,dotReusedBackings)}
        t.Logf("rows=%d eligible_frames=%d reused_backings=%d",f.Limit,dotReusedFrames,dotReusedBackings)
    }
}
''')

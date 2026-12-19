from pathlib import Path
import sys
p=Path(sys.argv[1])/"compiler"
file=p/"dot_batch_preflight.go"
s=file.read_text()
for a,b in [
    ("owner, entry, ok := frame.resolve(name)","dotSharedFinds++\n owner, entry, ok := frame.resolve(name)"),
    ("_, found = t.lookupLocked(sicInvisibleMetaPrefix + name)","dotMarkerLookups++\n _, found = t.lookupLocked(sicInvisibleMetaPrefix + name)"),
    ("l, r := x.Left, x.Right","dotSharedCalls++\n l, r := x.Left, x.Right"),
]:
    if s.count(a)!=1:raise SystemExit(f"unexpected counter anchor: {a}")
    s=s.replace(a,b)
file.write_text(s)
(p/"dot_batch_count_test.go").write_text('''package compiler
import ("bytes";"testing")
var dotSharedFinds,dotSharedCalls,dotMarkerLookups int
func TestDotSharedPreflightCounts(t *testing.T) {
    old:=dotBatchMode
    defer func(){dotBatchMode=old}()
    dotBatchMode=2
    for _,f:=range rowProfileFixtures(t) {
        dotSharedFinds,dotSharedCalls,dotMarkerLookups=0,0,0
        var out bytes.Buffer
        err:=ExecuteCanonical(f.Source,profileName,&out)
        if out.String()!=f.Output || rowProfileStatus(err)!=f.Status {t.Fatal(f.Limit,err)}
        if dotSharedCalls!=1+4*f.Limit || dotSharedFinds!=1+5*f.Limit || dotMarkerLookups!=0 {
            t.Fatal(f.Limit,dotSharedCalls,dotSharedFinds,dotMarkerLookups)
        }
        t.Logf("rows=%d shared_preflights=%d binding_searches=%d extra_marker_lookups=%d",f.Limit,dotSharedCalls,dotSharedFinds,dotMarkerLookups)
    }
}
''')

#!/usr/bin/env python3
import json,pathlib,subprocess,sys
repo,out=map(lambda s:pathlib.Path(s).resolve(),sys.argv[1:])
out.mkdir(parents=True,exist_ok=False)
cases=[
 ("reverse-order","compiler/native_rows.go","return a.i.cmp(b.i) < 0","return a.i.cmp(b.i) > 0","Semantics"),
 ("equal-key-reorder","compiler/native_rows.go","return a.i.cmp(b.i) < 0","return a.i.cmp(b.i) <= 0","Semantics"),
 ("group-drops-earlier","compiler/native_rows.go","group.items = append(group.items, entry.row)","group.items = []sicValue{entry.row}","Semantics"),
 ("group-key-order","compiler/native_rows.go","return names[i] < names[j]","return names[i] > names[j]","Semantics"),
 ("wrong-aggregation","compiler/native_rows.go","next, err := total.add(entry.key.i)","next, err := total.sub(entry.key.i)","Semantics"),
 ("row-cap-omitted","compiler/native_rows.go"," || len(rows.structured.items) > nativeRowsMax","","Boundaries"),
 ("group-output-limit","compiler/native_rows.go","if err := result.include(item, len(name)); err != nil {","if err := result.include(item, len(name)); err != nil && false {","Boundaries"),
 ("scan-poll-omitted","compiler/native_rows.go","for _, row := range input {\n\t\tcheck()","for _, row := range input {","Governance"),
 ("protected-preflight-omitted","canonical/consequence_route.go","case NativeDataExpression:\n\t\troute |= RouteExtraction","case NativeDataExpression:","Governance"),
]
for label,name,old,new,target in cases:
    s=(repo/name).read_text(); assert s.count(old)==1,(label,s.count(old))
    d=out/label;d.mkdir();mut=d/pathlib.Path(name).name;mut.write_text(s.replace(old,new))
    overlay=d/"overlay.json";overlay.write_text(json.dumps({"Replace":{str(repo/name):str(mut)}}))
    test="TestAPP6Rows"+target
    r=subprocess.run(["go","test","-overlay",str(overlay),"-count=1","-run","^"+test+"$","-v","./compiler"],cwd=repo,capture_output=True,timeout=180)
    log=r.stdout+r.stderr;(d/"test.log").write_bytes(log)
    assert r.returncode==1 and ("--- FAIL: "+test).encode() in log and b"[build failed]" not in log,(label,r.returncode,log[-3000:])
    print("APP6_MUTANT_CAUGHT",label,test)
print("APP6_MUTATION_PASS",len(cases))

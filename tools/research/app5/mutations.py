#!/usr/bin/env python3
"""Execute one-change controls through Go overlays, no candidate modifications."""
import sys,pathlib,subprocess,json
repo,out=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
out.mkdir(exist_ok=False)
cases=[
 ("decimal-sign","compiler/native_data.go","n.Neg(n)","n.Abs(n)","TestAPP5InvoiceStream"),
 ("decimal-scale","compiler/native_data.go","scale = len(raw) - dot - 1","scale = len(raw) - dot","TestAPP5DataFormsAndCompatibility"),
 ("silent-empty-segment","compiler/native_data.go","add := func(text string) error {","add := func(text string) error { if text == \"\" { return nil }","TestAPP5DataFormsAndCompatibility"),
 ("append-overwrites-old-prefix","compiler/native_data.go","s.items[len(old.items)] = right","s.items[0] = right","TestAPP5DataFormsAndCompatibility"),
 ("append-ceiling","compiler/native_data.go","if err := s.include(right, 0); err != nil {","if err := s.include(right, 0); err != nil && err != errStructuredLimit {","TestAPP5DecimalAndBounds"),
 ("omit-native-protected-precheck","compiler/canonical_consequence_admission.go","expression.Kind == canonical.NativeDataExpression) &&","expression.Kind == canonical.CollectionMergeExpression) &&","TestAPP5ProtectionProvenanceAndPolls"),
 ("omit-native-provenance","compiler/observation_resource_consequence.go",", canonical.NativeDataExpression: ",": ","TestAPP5ProtectionProvenanceAndPolls"),
 ("weaken-old-stream-admission","compiler/canonical_stream.go","works, err := streamAdmitProfile(m, data)","works, err := streamAdmitProfile(m, true)","TestAPP5InvoiceStream")]
for name,path,needle,repl,test in cases:
    source=(repo/path).read_text()
    if name=="omit-native-provenance":
        needle=", canonical.NativeDataExpression:";repl=":"
    assert source.count(needle)==1,(name,needle)
    mutant=out/(name+".go");mutant.write_text(source.replace(needle,repl,1))
    overlay=out/(name+".json");overlay.write_text(json.dumps({"Replace":{str(repo/path):str(mutant)}}))
    r=subprocess.run(["go","test","-vet=off","-overlay",str(overlay),"-count=1","-run","^"+test+"$","./compiler"],cwd=repo,capture_output=True,text=True)
    log=r.stdout+r.stderr;(out/(name+".log")).write_text(log)
    assert r.returncode!=0 and "--- FAIL: "+test in log,(name,log[-1500:])
    print("APP5_MUTANT_CAUGHT",name,flush=True)
print("APP5_MUTANTS_PASS",len(cases))

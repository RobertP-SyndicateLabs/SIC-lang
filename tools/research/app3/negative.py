#!/usr/bin/env python3
"""Disposable, actual-code sensitivity controls; never modify candidate."""
import pathlib,subprocess,sys,tempfile,tarfile,io
repo=pathlib.Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory() as tmp:
    work=pathlib.Path(tmp)
    archive=subprocess.check_output(["git","-C",str(repo),"archive","HEAD"])
    # The archive comes from the locally authenticated, trusted candidate tree.
    with tarfile.open(fileobj=io.BytesIO(archive),mode="r:") as tf:
        tf.extractall(work,filter="data")
    for label,file,old,new,test in [
        ("transitive-count","compiler/structured_collection.go","int64(len(v.structured.fields))","int64(v.structured.nodes)","TestAPP3CollectionSyntaxAndOracle"),
        ("reversed-keys","compiler/structured_collection.go","for _, field := range v.structured.fields {","for i := len(v.structured.fields)-1; i >= 0; i-- {\n\t\tfield := v.structured.fields[i]","TestAPP3CollectionSyntaxAndOracle"),
        ("left-precedence","compiler/structured_collection.go","default:\n\t\t\tf = b[j]","default:\n\t\t\tf = a[i]","TestAPP3CollectionSyntaxAndOracle"),
        ("omitted-pre-payload-gate","compiler/canonical_consequence_admission.go","expression.Kind == canonical.CollectionMergeExpression)","false)","TestAPP3CollectionProtectionAndDomains"),
            ]:
        p=work/file
        prior=p.read_text()
        assert old in prior,label
        p.write_text(prior.replace(old,new))
        try:
            r=subprocess.run(["go","test","-count=1","-run","^"+test+"$","./compiler"],cwd=work,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=160)
        finally:p.write_text(prior)
        # Failure must be a named behavior test, not compilation.
        assert r.returncode!=0 and "--- FAIL:" in r.stdout and test in r.stdout,(label,r.returncode,r.stdout[-2000:])
        print("APP3_MUTANT_CAUGHT",label,test,flush=True)
print("APP3_NEGATIVES_PASS",4)

#!/usr/bin/env python3
"""Independent pinned poll schedule sensitivity check on a disposable source tree."""
import io,pathlib,subprocess,sys,tarfile,tempfile
repo=pathlib.Path(sys.argv[1]).resolve()
expected=["APP3_COLLECTION_PREFIX COLLECTION_COUNT charges=2 polls=4",
          "APP3_COLLECTION_PREFIX COLLECTION_KEYS charges=2 polls=7",
          "APP3_COLLECTION_PREFIX COLLECTION_MERGE charges=3 polls=10"]
cmd=["go","test","-count=1","-v","-run","^TestAPP3CollectionChargesAndCancellation$","./compiler"]
baseline=subprocess.run(cmd,cwd=repo,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=160)
assert baseline.returncode==0 and all(x in baseline.stdout for x in expected),baseline.stdout[-2000:]
with tempfile.TemporaryDirectory() as tmp:
    work=pathlib.Path(tmp)
    archive=subprocess.check_output(["git","-C",str(repo),"archive","HEAD"])
    with tarfile.open(fileobj=io.BytesIO(archive),mode="r:") as tf:
        tf.extractall(work,filter="data")
    p=work/"compiler/structured_collection.go"
    prior=p.read_text()
    assert prior.count("\t\tcheck()")==2
    p.write_text(prior.replace("\t\tcheck()", "\t\t// omitted check()"))
    mutant=subprocess.run(cmd,cwd=work,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=160)
    # Compile and execute the mutant: dynamic-prefix tests still cover the
    # polls it performs, but the independently pinned exact schedule detects
    # omission of the five MERGE and three KEYS component checks.
    assert mutant.returncode==0 and "APP3_COLLECTION_PREFIX COLLECTION_COUNT charges=2 polls=4" in mutant.stdout,mutant.stdout[-2000:]
    assert "APP3_COLLECTION_PREFIX COLLECTION_KEYS charges=2 polls=4" in mutant.stdout,mutant.stdout[-2000:]
    assert "APP3_COLLECTION_PREFIX COLLECTION_MERGE charges=3 polls=5" in mutant.stdout,mutant.stdout[-2000:]
    assert not all(x in mutant.stdout for x in expected)
    print("APP3_MUTANT_CAUGHT omitted-field-cancel-polls pinned-poll-schedule")

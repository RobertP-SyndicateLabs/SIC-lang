#!/usr/bin/env python3
"""Compile and execute one source mutation at a time through Go overlays."""
import pathlib,sys,subprocess,json,hashlib,re
repo=pathlib.Path(sys.argv[1]).resolve(); out=pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True,exist_ok=False)
mutations=[
 ("constructor-reversed","cov5_evaluator.go","fractionFromIntegers(n, d)","fractionFromIntegers(d, n)","WideAndFailures"),
 ("exact-lifetime-omitted","cov5_evaluator.go","n, exact := fraction(pop()).exactInteger()\n\t\t\te.checkLifetime(span)","n, exact := fraction(pop()).exactInteger()","WideAndFailures"),
 ("negate-identity","cov5_evaluator.go","n, err := f.numerator.neg()","n, err := f.numerator.add(integerFromInt64(0))","WideAndFailures"),
 ("subtract-as-add","cov5_evaluator.go","operation = fractionSubtract","operation = fractionAdd","Arithmetic"),
 ("division-as-multiply","cov5_evaluator.go","operation = fractionDivide","operation = fractionMultiply","Arithmetic"),
 ("comparison-equality-inverted","cov5_evaluator.go","verdict = c == 0","verdict = c != 0","Arithmetic"),
 ("comparison-lifetime-omitted","cov5_evaluator.go","c, err := l.compare(r)\n\t\t\te.checkLifetime(span)","c, err := l.compare(r)","Arithmetic"),
 ("mixed-fraction-equality-flow","cov5_records.go",'if !pop("FF") {\n\t\t\t\treturn bad("fraction comparison operands")','if !pop("FF") && !pop("FI") {\n\t\t\t\treturn bad("fraction comparison operands")',"MalformedFractionRecords"),
 ("producer-wrong-fraction-add","cov5_source.go","op = cov5FractionAdd","op = cov5FractionSub","Arithmetic"),
]
counts=0
for ident,file,old,new,test in mutations:
    src=repo/"compiler"/file
    original=src.read_text()
    # producer and matcher contain the same spelling in separate functions;
    # deliberately change only the first producer occurrence.
    assert original.count(old)==(2 if ident=="producer-wrong-fraction-add" else 1),(ident,original.count(old))
    dst=out/(ident+".go");dst.write_text(original.replace(old,new,1))
    overlay=out/(ident+".json")
    overlay.write_text(json.dumps({"Replace":{str(src):str(dst)}}))
    result=subprocess.run(["go","test","-overlay",str(overlay),"-count=1","-run","^TestCOV5"+test+"$","./compiler"],cwd=repo,capture_output=True,timeout=180)
    raw=result.stdout+result.stderr
    (out/(ident+".log")).write_bytes(raw)
    assert result.returncode!=0 and b"[build failed]" not in raw and re.search(rb"--- FAIL: TestCOV5"+test.encode(),raw),(ident,raw[:1000])
    assert src.read_text()==original,ident
    counts+=1
    print("COV5_MUTANT_CAUGHT",ident,test)
print("COV5_COMPILED_MUTANTS_PASS",counts)

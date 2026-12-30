#!/usr/bin/env python3
"""Separate compatibility probes of existing explicit routes, never through AIC."""
import json,pathlib,subprocess,sys
sic,repo=map(pathlib.Path,sys.argv[1:])
cases=[
 ("canonical",["run","conformance/canonical/valid/FirstLight.sic"],None,b"The core is stable.\n35\n"),
 ("single-runic",["runic","conformance/canonical/valid/FirstLight.sic","Calibrate","120","85"],None,b"35\n"),
 ("nested-runic",["runic-nested","examples/runic_nested_arithmetic_demo.sic","Parent","-7","3"],None,b"-21\n"),
 ("canonical-nested",["run","examples/runic_nested_arithmetic_demo.sic"],None,b"21\n"),
 ("native-stream",["stream","examples/stream_sum.sic"],b'{"amount":9007199254740993}\n{"amount":-7}\n',b"9007199254740986\n"),
]
for name,args,data,expected in cases:
    p=subprocess.run([str(sic.resolve()),*args],cwd=repo,input=data,capture_output=True,timeout=30)
    assert p.returncode==0 and p.stdout==expected and not p.stderr,(name,p)
    print(json.dumps(dict(case=name,status=0,stdout=p.stdout.decode(),stderr=""),sort_keys=True))
print("AIC1C_EXISTING_EXECUTION_ROUTES_PASS",len(cases))

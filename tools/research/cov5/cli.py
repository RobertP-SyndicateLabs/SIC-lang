#!/usr/bin/env python3
"""Independent exact arithmetic and process parity on actual named v5 CLI."""
import fractions,pathlib,subprocess,sys,tempfile,operator,json,hashlib,os
from fractions import Fraction as F
sic=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True,exist_ok=True)
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COV5CLI.\nMODE CHANT.\nPROFILE CIVIL.\n'
rows=[]
def run(route,path,*args):
    p=subprocess.run([str(sic),route,str(path),*args],capture_output=True,timeout=30)
    return p.returncode,p.stdout.decode(),p.stderr.decode()
def norm(p):
    code,stdout,stderr=p
    return [code,stdout,stderr.replace(str(f),"MANUSCRIPT")]
def literal(raw):
    a,b=raw.split("/")
    return f"FRACTION {a} OVER {b}"
def formatted(x):
    return str(x).lower() if isinstance(x,bool) else f"{x.numerator}/{x.denominator}"
with tempfile.TemporaryDirectory(dir=out) as d:
    f=pathlib.Path(d)/"specimen.sic"
    for op,apply in [("+",operator.add),("-",operator.sub),("*",operator.mul),("/",operator.truediv),("EQUALS",operator.eq),("DOES NOT EQUAL",operator.ne),("<",operator.lt),(">=",operator.ge)]:
        ret="BOOLEAN" if op in ("EQUALS","DOES NOT EQUAL","<",">=") else "FRACTION"
        w=f"WORK Parent WITH SIGIL a AS FRACTION, SIGIL b AS FRACTION MUST YIELD {ret}:\nBESTOW a {op} b\nCEASE WORK.\n"
        for a,b in [("-3/2","6/9"),("0/7","3/7"),("1/2","6/12"),("9223372036854775808/7","-3/2"),("1/3","0/5")]:
            main=f"WORK MAIN:\nSIGIL a BE {literal(a)}\nSIGIL b BE {literal(b)}\nSUMMON WORK Parent WITH SIGIL a, SIGIL b TO YIELD SIGIL result\nSAY: {'TEXT(result)' if ret=='FRACTION' else 'result'}\nCEASE WORK.\n"
            f.write_text(head+w+main)
            modern=run("runic-fraction-research",f,"Parent",a,b)
            canon=run("run",f)
            try:want=formatted(apply(F(a),F(b)));error=False
            except ZeroDivisionError:want=None;error=True
            if error:
                assert modern[0]!=0 and canon[0]!=0 and not modern[1] and not canon[1] and "C1-R010" in modern[2] and "C1-R010" in canon[2],(op,a,b,modern,canon)
            else:
                assert modern==(0,want+"\n","") and canon==(0,want+"\n",""),(op,a,b,want,modern,canon)
            rows.append(dict(op=op,a=a,b=b,expected=want,v5=norm(modern),canonical=norm(canon)))
    # Explicit named routes must not begin MAIN, and old versions refuse FRACTION.
    f.write_text(head+'WORK Parent WITH SIGIL a AS FRACTION MUST YIELD FRACTION:\nBESTOW a\nCEASE WORK.\nWORK MAIN:\nSAY: "MAIN"\nCEASE WORK.\n')
    assert run("runic-fraction-research",f,"Parent","-6/8")== (0,"-3/4\n","")
    for route in ["runic","runic-nested","runic-typed-research"]:
        p=run(route,f,"Parent","-6/8");assert p[0]!=0 and not p[1],(route,p)
    for arg in ["1","1/0","1//2","1/ 2","1.5/4","true/1"]:
        p=run("runic-fraction-research",f,"Parent",arg);assert p[0]!=0 and not p[1],(arg,p)
    # No AIC execution path was added.
    p=subprocess.run([str(sic),"aic","runic-fraction-research"],capture_output=True,timeout=30)
    assert p.returncode==3 and not p.stderr and json.loads(p.stdout)["reason"]=="unsupported_operation"
    assert run("run",f)==(0,"MAIN\n","")
payload=("".join(json.dumps(r,sort_keys=True,ensure_ascii=True)+"\n" for r in rows)).encode()
(out/"rows.jsonl").write_bytes(payload)
print("COV5_CLI_FRACTION_PASS",len(rows),hashlib.sha256(payload).hexdigest(),"3 legacy-route refusals; 6 malformed host pairs; AIC nonexecution")

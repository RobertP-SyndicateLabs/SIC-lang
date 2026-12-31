#!/usr/bin/env python3
"""Independent Python exact-decimal/data/stream oracle; Python is not the application."""
import sys, pathlib, tempfile, subprocess, random, json, hashlib, re
from fractions import Fraction
from decimal import Decimal
sic=pathlib.Path(sys.argv[1]).resolve()
base=pathlib.Path(sys.argv[2]).resolve()
repo=pathlib.Path(sys.argv[3]).resolve()
rnd=random.Random(527)
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL App5Oracle.\nMODE CHANT.\nPROFILE CIVIL.\n'
def quote(s):return json.dumps(s,ensure_ascii=False)
def run(bin_,*args,data=None):return subprocess.run([str(bin_),*map(str,args)],input=data,capture_output=True,timeout=45)
def source(body):return head+'WORK MAIN:\n'+body+'\nCEASE WORK.\n'
def rows(data):return ''.join(json.dumps({"invoice":s},ensure_ascii=False,separators=(",",":"))+"\n" for s in data).encode()
with tempfile.TemporaryDirectory(prefix="app5-oracle-") as tmp:
    p=pathlib.Path(tmp)/"current.sic"
    # Multi-expression manuscript compares exact reduced rational strings.
    ds=["+0","-0.00","0000","1.0000","-999.99999","+"+"9"*4095,"0."+"0"*4093+"1"]
    for _ in range(512):
        a=''.join(str(rnd.randrange(10)) for _ in range(rnd.randrange(1,90)))
        b=''.join(str(rnd.randrange(10)) for _ in range(rnd.randrange(1,55)))
        ds.append(rnd.choice(["","+","-"])+a+rnd.choice(["","."+b]))
    p.write_text(source('\n'.join("SAY: TEXT(DECIMAL("+quote(x)+"))" for x in ds)))
    r=run(sic,"run",p)
    assert r.returncode==0,r.stderr
    expected=[f"{f.numerator}/{f.denominator}" for f in map(lambda s:Fraction(Decimal(s)),ds)]
    assert r.stdout.decode().splitlines()==expected
    print("APP5_DECIMAL_CLI_ORACLE_PASS",len(ds),hashlib.sha256(r.stdout).hexdigest())
    bad=["","-","+","1.",".1","-0.","1e3","0x1","1_2","1,25"," 1","1 ","1/2","１２","1..0","1+-2","9"*4097]
    for x in bad:
        p.write_text(source("SAY: TEXT(DECIMAL("+quote(x)+"))"))
        r=run(sic,"run",p)
        assert r.returncode!=0 and not r.stdout,(x[:20],r.stderr)
    print("APP5_DECIMAL_CLI_REFUSALS",len(bad))
    body=[];expected=[]
    for i in range(256):
        delimiter=rnd.choice(["|","🪶","é","中"])
        segments=["".join(rnd.choice("abé界🧡") for _ in range(rnd.randrange(8))).replace(delimiter,"x") for n in range(rnd.randrange(1,10))]
        text=delimiter.join(segments)
        key=rnd.choice(["","key","新","δε","field","é","é"])+str(i)
        val=rnd.choice([True,False,rnd.randrange(-10**12,10**12),"α"])
        v=str(val).upper() if isinstance(val,bool) else (str(val) if isinstance(val,int) else quote(val))
        body.append(f"SIGIL a{i} BE SPLIT({quote(text)},{quote(delimiter)})")
        body.append(f"SIGIL b{i} BE APPEND(a{i},FIELD({quote(key)},{v}))")
        body.append(f"SAY: INSCRIBE a{i} AS JSON")
        body.append(f"SAY: INSCRIBE b{i} AS JSON")
        expected.extend([segments,segments+[{key:val}]])
    # Avoid the language's bounded MAIN binding count by partitioning.
    for start in range(0,256,32):
        p.write_text(source("\n".join(body[4*start:4*(start+32)])))
        r=run(sic,"run",p);assert r.returncode==0,r.stderr
        assert list(map(json.loads,r.stdout.splitlines()))==expected[2*start:2*(start+32)]
    print("APP5_NATIVE_COLLECTION_CLI_ORACLE_PASS 256 original/new pairs")
    inv=repo/"examples/invoice_data_preview.sic"; records=0; outcomes=[]
    for i, n in enumerate([0,1,2,100]+[rnd.randrange(0,51) for _ in range(92)]):
        data=[]; tags=[]; cents=[]
        for j in range(n):
            c=rnd.randrange(-100000000,100000001)
            sign="-" if c<0 else rnd.choice(["","+"])
            d=f"{sign}{abs(c)//100}.{abs(c)%100:02d}"+rnd.choice(["","0","00"])
            tag=rnd.choice([" FREIGHT "," Retail","运输 ","Zürich"," ÉTÉ","物流"])
            data.append(f" INV-{i}-{j} | {d} |{tag}")
            # Independent decimal multiplication rather than chosen generating integer alone.
            cent=Decimal(d)*100
            assert cent==int(cent)==c
            cents.append(int(cent));tags.append(tag.strip().lower())
        payload=rows(data)
        result=run(sic,"stream-data-preview",inv,data=payload);assert result.returncode==0,result.stderr
        expected=dict(count=n,total_cents=sum(cents),refunds=sum(c<0 for c in cents),tags=tags)
        assert json.loads(result.stdout)==expected,(i,result.stdout,expected)
        if i in (0,3):
            ip=pathlib.Path(tmp)/"invoice.jsonl";ip.write_bytes(payload)
            other=run(sic,"stream-data-preview",inv,ip)
            assert other.returncode==0 and other.stdout==result.stdout
        records+=n;outcomes.append(expected)
    print("APP5_INVOICE_CLI_ORACLE_PASS datasets=96 rows=",records,"digest",hashlib.sha256(json.dumps(outcomes,sort_keys=True,ensure_ascii=False).encode()).hexdigest())
    good=rows(["a|1.05|tag"])
    badrows=[["a|2|other"],["x|.1|tag"],["x|1.001|tag"],["x|1e3|tag"],["x|1000000.01|tag"],["x|-1000000.01|tag"],["x|3|"],["x|3|a|b"],["|3|a"],["x"*49+"|3|tag"],["x|3|"+"x"*25]]
    for data in badrows:
        bad=run(sic,"stream-data-preview",inv,data=good+rows(data));assert bad.returncode!=0 and not bad.stdout,bad
    for wire in [b'{"invoice":1.25}\n',b'{"invoice":1e0}\n',b'{"invoice":"x|1|a","invoice":"y|1|a"}\n',b'{"invoice":"x|1|a","extra":0}\n',b'{"invoice":"x|1|a"}',b'{"invoice":"x|1|a","other":"\\ud800"}\n']:
        bad=run(sic,"stream-data-preview",inv,data=good+wire);assert bad.returncode!=0 and not bad.stdout,bad
    bad=run(sic,"stream-data-preview",inv,data=rows([f"x{i}|1|tag" for i in range(101)]));assert bad.returncode!=0 and not bad.stdout
    print("APP5_INVOICE_CLI_REFUSALS",len(badrows)+7,"all no partial stdout")
    # Legacy contextual identifier + immediate following-line mutation.
    for word in ["field","FIELD","Field","append","APPEND","Append","split","SPLIT","Split","decimal","DECIMAL","Decimal"]:
        for gap in ["\n","\n\n"]:
            for use in [f"SAY: {word}",f"SAY: TEXT(FRACTION {word} OVER 2)",f"SUMMON WORK Print WITH SIGIL {word}"]:
                p.write_text(head+'WORK Print WITH SIGIL arg AS INTEGER:\nSAY: arg\nCEASE WORK.\nWORK MAIN:\n'+f"SIGIL {word} BE 2\n{use}{gap}{word} BECOMES 3\nSAY: {word}\nCEASE WORK.\n")
                a=run(base,"run",p);b=run(sic,"run",p)
                assert a.returncode==b.returncode==0 and a.stdout==b.stdout,(word,use,a,b)
    print("APP5_LEGACY_CLI_IDENTIFIER_PARITY 72")
    # Original stream still refuses new source and old identical route remains.
    r=run(sic,"stream",inv,data=good);assert r.returncode!=0 and not r.stdout
    r=run(base,"stream-data-preview",inv,data=good);assert r.returncode!=0
    old=repo/"examples/stream_sum.sic";payload=b'{"amount":3}\n{"amount":-1}\n'
    original=run(base,"stream",old,data=payload);assert original.returncode==0
    for cmd in ["stream","stream-data-preview"]:
        r=run(sic,cmd,old,data=payload);assert r.returncode==0 and r.stdout==original.stdout
    p.write_text(head+'WORK Calc MUST YIELD INTEGER:\nBESTOW INTEGER(DECIMAL("1"))\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n')
    for cmd in ["runic","runic-nested"]:
        r=run(sic,cmd,p,"Calc");assert r.returncode!=0 and not r.stdout
    print("APP5_ROUTE_PARITY PASS")
print("APP5_INDEPENDENT_CLI_ORACLE_PASS")

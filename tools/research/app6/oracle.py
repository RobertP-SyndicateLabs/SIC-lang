#!/usr/bin/env python3
import csv,hashlib,json,pathlib,random,subprocess,sys,tempfile
from fractions import Fraction
sic,base,repo,packet,out=map(lambda s:pathlib.Path(s).resolve(),sys.argv[1:])
sys.set_int_max_str_digits(0)
out.mkdir(parents=True,exist_ok=True)
def proc(args,data=None):return subprocess.run([str(x) for x in args],input=data,capture_output=True,timeout=30)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL APP6Qualification.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'
def manuscript(body):return header+body+'\nCEASE WORK.\n'
def j(x):return json.dumps(x,ensure_ascii=False,separators=(",",":"))
def literal(x):return j(j(x))
def rowsource(rows):return 'SIGIL rows BE MANIFEST '+literal(rows)+' AS JSON TO YIELD LITANY\n'
def checked(rows):return [json.loads(line) for line in rows.decode().splitlines()]
with tempfile.TemporaryDirectory(dir=out) as td:
    p=pathlib.Path(td)/'fixture.sic'
    def run(body,binary=sic):
        p.write_text(manuscript(body),encoding="utf-8")
        return proc([binary,'run',p])
    rng=random.Random(176283)
    digest=hashlib.sha256()
    keys=["","é","é","α","β","🪶","A","a","0","10","2","x\nY"]
    cases=[[],[{"n":0,"k":"","id":0}],[{"n":2,"k":"x","id":i} for i in range(32)]]
    for i in range(128):
        n=rng.randrange(1,33)
        r=[dict(n=rng.choice([-2**90,-2**63,-9,-1,0,1,9,2**63,2**90]),k=rng.choice(keys),id=h,detail={"flags":[True,None]}) for h in range(n)]
        cases.append(r)
    total_rows=0
    for case,rows in enumerate(cases):
        p_result=run(rowsource(rows)+'''
SIGIL ordered BE ORDERROWS(rows,"n")
SIGIL textual BE ORDERROWS(rows,"k")
SIGIL grouped BE GROUPROWS(rows,"k")
SAY: INSCRIBE rows AS JSON
SAY: INSCRIBE ordered AS JSON
SAY: INSCRIBE textual AS JSON
SAY: INSCRIBE grouped AS JSON
SAY: TOTALROWS(rows,"n")
''')
        assert p_result.returncode==0 and not p_result.stderr,(case,p_result.stderr)
        groups={}
        for r in rows:groups.setdefault(r["k"],[]).append(r)
        actual=checked(p_result.stdout)
        expect=[rows,sorted(rows,key=lambda r:r["n"]),sorted(rows,key=lambda r:r["k"].encode("utf-8")),groups,sum(r["n"] for r in rows)]
        assert actual==expect,(case,actual)
        assert list(actual[3])==sorted(groups,key=lambda k:k.encode("utf-8")),(case,"group order")
        digest.update(p_result.stdout);total_rows+=len(rows)
    print("APP6_CLI_ROW_ORACLE",len(cases),"datasets",total_rows,"rows",len(cases)*5,"outcomes",digest.hexdigest())
    bad=0
    for op in ["ORDERROWS","GROUPROWS","TOTALROWS"]:
        field="k" if op=="GROUPROWS" else "n"
        for rows in [[{}],[None],[{"n":True,"k":True}],[{"n":1,"k":"z"}]+[{"n":2,"k":"z"}]*512]:
            r=run(rowsource(rows)+f'SIGIL result BE {op}(rows,{j(field)})\nSAY: "never"')
            assert r.returncode!=0 and not r.stdout,(op,rows[:1],r.stdout)
            bad+=1
    for op,rows in [("ORDERROWS",[{"n":1},{"n":"1"}]),("TOTALROWS",[{"n":"1"}]),("GROUPROWS",[{"n":3}])]:
        r=run(rowsource(rows)+f'SIGIL result BE {op}(rows,"n")\nSAY: "never"')
        assert r.returncode and not r.stdout;bad+=1
    print("APP6_CLI_ROW_REFUSALS",bad)
    compat=0
    for name in ["orderrows","ORDERROWS","OrderRows","grouprows","GROUPROWS","GroupRows","totalrows","TOTALROWS","TotalRows"]:
        for gap in ["\n","\n\n"]:
            for body in [
                f'SIGIL {name} BE 7\nSAY: {name}{gap}{name} BECOMES 8\nSAY: {name}',
                f'SIGIL {name} BE 7\nSAY: TEXT(FRACTION {name} OVER 2)',
                f'SIGIL {name} BE "x"\nSIGIL data BE MANIFEST "{{\\"x\\":7}}" AS JSON TO YIELD CODEX\nSAY: EXTRACT {name} FROM data TO YIELD INTEGER',
            ]:
                before=run(body,base);after=run(body)
                assert before.returncode==after.returncode==0 and before.stdout==after.stdout and not before.stderr and not after.stderr,(name,body,before.stderr,after.stderr)
                compat+=1
    print("APP6_CLI_CONTEXTUAL_BASE_PARITY",compat)
# Prior public USGS catalog is reused byte-for-byte, independently scaled by
# Fraction directly from raw CSV, not by original Decimal normalizer.
csvraw=(packet/'catalog.csv').read_bytes();jraw=(packet/'catalog.jsonl').read_bytes()
assert hashlib.sha256(csvraw).hexdigest()=="b2f4aa6b94e292fc048bd698dd54fd4a805ad5f1560f679457ee05ee24d13108"
assert hashlib.sha256(jraw).hexdigest()=="0193d9d426455cd93010dc92048a48c368eb42b42862caae7f6be7a7d4f8806c"
def exact(s):
    f=Fraction(s)*1000;assert f.denominator==1
    return f.numerator
source=[{"eq:"+r["id"]:{"mag_milli":exact(r["mag"]),"depth_m":exact(r["depth"])}} for r in csv.DictReader(csvraw.decode().splitlines())]
assert len(source)==178 and source==checked(jraw)
fixture=repo/'examples/seismic_rank_research.sic'
def expected(raw):
    rows=[]
    for r in raw:
        key,values=next(iter(r.items()))
        m=values["mag_milli"];band="6.0+" if m>=6000 else "5.0-6.0" if m>=5000 else "4.5-5.0"
        rows.append(dict(**values,event=key,band=band))
    bands={}
    for r in rows:
        b=bands.setdefault(r["band"],{"events":0,"depth_sum_m":0})
        b["events"]+=1;b["depth_sum_m"]+=r["depth_m"]
    rank=sorted(rows,key=lambda r:r["depth_m"])
    return dict(events=len(rows),depth_sum_m=sum(r["depth_m"] for r in rows),bands=bands,shallowest=rank[:5],deepest=rank[::-1][:5])
primary=proc([sic,"stream-data-preview",fixture,packet/"catalog.jsonl"])
assert primary.returncode==0 and not primary.stderr and json.loads(primary.stdout)==expected(source),primary.stderr
stdin=proc([sic,"stream-data-preview",fixture],jraw)
assert stdin.returncode==0 and stdin.stdout==primary.stdout and not stdin.stderr
(out/"catalog-output.json").write_bytes(primary.stdout)
assert proc([sic,"stream",fixture],jraw).returncode!=0
assert proc([base,"stream-data-preview",fixture],jraw).returncode!=0
dig=hashlib.sha256()
real_cases=[source,source[::-1],source[:1],source[1:6],source[0:40]]
for i in range(48):
    # Independent generated synthetic valid events with ties and all bands.
    raw=[{f"eq:s{i}-{n}":{"mag_milli":rng.choice([4500,4999,5000,5999,6000,10000]),"depth_m":rng.choice([0,1,70000,300000,1000000])}} for n in range(1+rng.randrange(30))]
    real_cases.append(raw)
for raw in real_cases:
    result=proc([sic,"stream-data-preview",fixture],("".join(j(r)+"\n" for r in raw)).encode())
    assert result.returncode==0 and not result.stderr and json.loads(result.stdout)==expected(raw),result.stderr
    dig.update(result.stdout)
for raw in [b"",jraw+jraw.splitlines()[0]+b"\n",jraw+b'{"eq:late":{"mag_milli":5000,"depth_m":3.2}}\n',jraw+b'{"eq:late":{"mag_milli":5000,"depth_m":-1}}\n',jraw+b'{}\n',jraw.rstrip(b"\n")]:
    r=proc([sic,"stream-data-preview",fixture],raw)
    assert r.returncode!=0 and not r.stdout,(r.stdout,r.stderr)
print("APP6_CATALOG_REAL 178 verified USGS rows",hashlib.sha256(primary.stdout).hexdigest())
print("APP6_STREAM_ORACLE",len(real_cases),"datasets",sum(map(len,real_cases)),"records",dig.hexdigest(),"6 no-partial-output refusals; legacy route/base refusal")

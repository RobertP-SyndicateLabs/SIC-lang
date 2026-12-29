#!/usr/bin/env python3
"""Bounded COV.3a audit transport. All semantic checks and verdict in SIC."""
import argparse, gzip, json, pathlib, subprocess, sys, tempfile
ROOT = pathlib.Path(__file__).resolve().parent
FIELDS = dict(value=str,code=str,cause=str,source=str,output=str,span=dict,steps=int,polls=int,calls=int,returned=bool)
STATE = ('group','offset','processed','budget','source_cancel','host_cancel','success','zero')
def strict_pairs(pairs):
    result = {}
    for k,v in pairs:
        if k in result: raise ValueError("duplicate JSON member")
        result[k] = v
    return result
def schema(obj, fields):
    if type(obj) is not dict or obj.keys()!=fields.keys() or any(type(obj[k]) is not t for k,t in fields.items()):
        raise ValueError("malformed schema")
def parse(line):
    if len(line)>16384: raise ValueError("row size")
    obj = json.loads(line,object_pairs_hook=strict_pairs,parse_constant=lambda s: (_ for _ in ()).throw(ValueError("nonfinite")))
    schema(obj,dict(label=str,budget=int,cancel_at=int,actual=dict,expected=dict))
    for k in ('actual','expected'):
        out=obj[k]; schema(out,FIELDS)
        schema(out['span'],dict(Start=dict,End=dict))
        for endpoint in out['span'].values():
            schema(endpoint,dict(Offset=int,Line=int,Column=int))
    return obj
def render(rows,state,final):
    payload=json.dumps(dict(rows=rows,count=len(rows),state=state,final=final),ensure_ascii=True,separators=(',',':'))
    literal=json.dumps(payload,ensure_ascii=True)
    assert json.loads(literal)==payload
    template=(ROOT/'Audit.sic.in').read_text()
    assert template.count('@INPUT@')==1
    return template.replace('@INPUT@',literal)
def execute(binary,source, path):
    path.write_text(source)
    p=subprocess.run([binary,'run',str(path)],capture_output=True,text=True,timeout=90)
    if p.returncode or p.stderr: raise ValueError("SIC refusal: "+p.stderr.strip())
    return p.stdout.strip()
def audit(binary,stream):
    state=dict.fromkeys(STATE,0); batch=[]
    with tempfile.TemporaryDirectory(prefix='sic-audit-') as d:
        path=pathlib.Path(d)/'audit.sic'
        def step(final=False):
            nonlocal state
            result=execute(binary,render(batch,state,final),path)
            if final:
                if not result.startswith('EVIDENCE_AGREEMENT|'): raise ValueError("bad final wire")
                return result
            fields=result.split('|')
            if len(fields)!=len(STATE) or any(not x.isascii() or not x.isdigit() for x in fields):
                raise ValueError("bad state wire")
            state=dict(zip(STATE,map(int,fields)))
        while True:
            line=stream.readline(16385)
            if not line: break
            batch.append(parse(line))
            if len(batch)==256:
                step(); batch.clear()
        return step(True)
def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('sic',type=pathlib.Path);ap.add_argument('prefix',type=pathlib.Path);a=ap.parse_args()
    try:
        opener=gzip.open if a.prefix.suffix=='.gz' else open
        with opener(a.prefix,'rt',encoding='ascii') as stream:
            result=audit(str(a.sic.resolve()),stream)
        print(result)
    except (ValueError,OSError,subprocess.SubprocessError) as e:
        print(f"AUDIT_REFUSED: {e}",file=sys.stderr); return 1
    return 0
if __name__=='__main__': sys.exit(main())

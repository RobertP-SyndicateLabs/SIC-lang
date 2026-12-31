#!/usr/bin/env python3
"""Independent field parser for four experimental transports, no Go encoder code."""
import base64, gzip, hashlib, json, struct, sys
from pathlib import Path

ASCII = dict(zip("c p h l r b m u k s f j y n + - * = ! < L > G / %".split(),list(range(1,24))+[28,29]))
UNICODE=dict(zip("Φ# Τ? Φ! Λ= Λ↓ Λ↑ Λ{ Λ} Ψ↶ Λ× Ψ? Ψ→ Ω↩ Δ~ Δ+ Δ− Δ× Ψ= Ψ≠ Ψ< Ψ≤ Ψ> Ψ≥ Δ÷ Δ%".split(),list(range(1,24))+[28,29]))

def result(v,p,s,d,w,records,coords,const):
    return dict(Version=v,Parameters=p,Slots=s,Digest=d,Work=w,Records=records,Coordinates=coords,Constants=const)

def text_decode(wire,mode):
    lines=wire.decode('utf-8').splitlines()
    magic,v,p,s,d,w,n=lines[0].split(' ')
    assert magic==('S1A' if mode=='ascii' else 'S1U')
    v,p,s,n=map(int,(v,p,s,n))
    assert len(lines)==n+1 and wire.endswith(b'\n')
    table=ASCII if mode=='ascii' else UNICODE
    records=[]; coords=[]; const=[]
    for i,line in enumerate(lines[1:]):
        op,*parts=line.split(' '); k=table[op]; a=b=0
        if k in (5,6,7,8): a=int(parts.pop(0))
        if k in (9,11,12): b=int(parts.pop(0))
        if k==10: a,b=map(int,parts[:2]); parts=parts[2:]
        c=list(map(int,parts[:6])); parts=parts[6:]
        x=parts.pop() if k==4 else '0'
        assert not parts and len(c)==6
        records.append(dict(Kind=k,Reserved=0,A=a,B=b,Span=i));coords.append(c);const.append(x)
    return result(v,p,s,d,bytes.fromhex(w).decode(),records,coords,const)

def binary_decode(wire,mode):
    fixed=mode=='fixed'
    assert wire[:4]==(b'S1F\x00' if fixed else b'S1P\x00')
    i=4
    def take(n):
        nonlocal i
        assert 0<=n<=len(wire)-i
        out=wire[i:i+n];i+=n;return out
    def read():
        if fixed:return struct.unpack('<Q',take(8))[0]
        x=0
        for j in range(10):
            z=take(1)[0]; x|=(z&127)<<(7*j)
            if z<128:
                assert j==0 or z!=0
                assert x<=2**64-1
                return x
        raise ValueError('varint')
    v,p,s,n=(read() for _ in range(4)); d=take(32).hex();w=take(read()).decode()
    records=[];coords=[];const=[]
    for pc in range(n):
        if fixed:k,r,a,b,span=struct.unpack('<HHIII',take(16))
        else:
            k=read();r=a=b=0;span=pc
            if k in (5,6,7,8):a=read()
            if k in (9,11,12):b=read()
            if k==10:a,b=read(),read()
        c=[read() for _ in range(6)]
        const.append(take(read()).decode('ascii') if k==4 else '0')
        records.append(dict(Kind=k,Reserved=r,A=a,B=b,Span=span));coords.append(c)
    assert i==len(wire)
    return result(v,p,s,d,w,records,coords,const)

def decode(wire,mode):
    return text_decode(wire,mode) if mode in ('ascii','unicode') else binary_decode(wire,mode)

def main(file):
    count=records=0; names=set(); sha=hashlib.sha256()
    with gzip.open(file,'rt',encoding='utf-8') as f:
        for line in f:
            row=json.loads(line)
            assert row['Name'] not in names; names.add(row['Name'])
            ref={key:row[key] for key in ('Version','Parameters','Slots','Digest','Work','Records','Coordinates','Constants')}
            assert hashlib.sha256(row['Source'].encode()).hexdigest()==ref['Digest']
            assert set(row['Wires'])=={'fixed','ascii','unicode','packed'}
            for mode,w in sorted(row['Wires'].items()):
                wire=base64.b64decode(w,validate=True)
                out=decode(wire,mode)
                assert out==ref,(row['Name'],mode)
                # Independently validate spans/index and source byte boundaries.
                source=row['Source'].encode()
                for pc,(r,c,x) in enumerate(zip(out['Records'],out['Coordinates'],out['Constants'])):
                    assert r['Span']==pc and r['Reserved']==0
                    assert 0<=c[0]<=c[3]<=len(source)
                    for off,ln,col in (c[:3],c[3:]):
                        prefix=source[:off].decode()
                        assert ln==prefix.count('\n')+1
                        assert col==len(prefix.rsplit('\n',1)[-1])+1
                    assert x=='0' or r['Kind']==4
                sha.update(row['Name'].encode()+b'\0'+mode.encode()+b'\0'+hashlib.sha256(wire).digest())
                count+=1;records+=len(out['Records'])
    print("SYMBOLIC1_INDEPENDENT_WIRE_ORACLE_PASS",len(names),count,records,sha.hexdigest())
if __name__=='__main__':
    main(sys.argv[1])

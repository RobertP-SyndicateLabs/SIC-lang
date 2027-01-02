#!/usr/bin/env python3
"""Independent field parser for four experimental transports, no Go encoder code."""
import base64, gzip, hashlib, json, struct, sys
from pathlib import Path
sys.set_int_max_str_digits(20000)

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

def binary_decode(wire,mode,source):
    fixed=mode=='fixed'
    assert wire[:4]=={'packed':b'S1P\x00','delta':b'S2D\x00','dictionary':b'S2T\x00','offsets':b'S3O\x00','offset-dictionary':b'S3T\x00'}[mode]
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
    assert 0<n<=4096 and 0<=p<=s<=512
    assert hashlib.sha256(source).hexdigest()==d
    def coord(off):
        assert 0<=off<=len(source)
        assert not (off>0 and source[off-1:off+1]==b'\r\n')
        prefix=source[:off].decode().replace('\r\n','\n').replace('\r\n','\n')
        assert '\r' not in prefix
        return [off,prefix.count('\n')+1,len(prefix.rsplit('\n',1)[-1])+1]
    records=[];coords=[];const=[];table=[];prev=[0]*6
    for pc in range(n):
        if fixed:k,r,a,b,span=struct.unpack('<HHIII',take(16))
        else:
            k=read();r=a=b=0;span=pc
            if k in (5,6,7,8):a=read()
            if k in (9,11,12):b=read()
            if k==10:a,b=read(),read()
        if mode in ('offsets','offset-dictionary'):
            idx=read() if mode=='offset-dictionary' else 0
            if idx:
                assert 1<=idx<=len(table)
                start,end=table[idx-1]
            else:
                start=read();end=start+read()
                assert 0<=start<=end<=len(source)
                if mode=='offset-dictionary':
                    assert (start,end) not in table
                    table.append((start,end))
            c=coord(start)+coord(end)
        elif mode=='dictionary':
            idx=read()
            if idx: c=table[idx-1]
            else:
                c=[read() for _ in range(6)]
                assert c not in table
                table.append(c)
        elif mode=='delta':
            dd=[read() for _ in range(6)]
            c=[a+((b>>1)^-(b&1)) for a,b in zip(prev,dd)];prev=c
        else:c=[read() for _ in range(6)]
        assert all(0<=x<=2**63-1 for x in c)
        x='0'
        if k==4:
            if mode=='packed':x=take(read()).decode('ascii')
            else:
                tag=read();assert tag<=16385
                mag=take(tag>>1);assert (mag and mag[0]!=0) or tag==0
                y=int.from_bytes(mag,'big')
                x=str(-y if tag&1 else y)
        const.append(x)
        records.append(dict(Kind=k,Reserved=r,A=a,B=b,Span=span));coords.append(c)
    assert i==len(wire)
    return result(v,p,s,d,w,records,coords,const)

def decode(wire,mode,source):
    return text_decode(wire,mode) if mode in ('ascii','unicode') else binary_decode(wire,mode,source)

def main(file):
    count=records=0; names=set(); sha=hashlib.sha256()
    with gzip.open(file,'rt',encoding='utf-8') as f:
        for line in f:
            row=json.loads(line)
            assert row['Name'] not in names; names.add(row['Name'])
            ref={key:row[key] for key in ('Version','Parameters','Slots','Digest','Work','Records','Coordinates','Constants')}
            assert hashlib.sha256(row['Source'].encode()).hexdigest()==ref['Digest']
            assert set(row['Wires'])=={'packed','delta','dictionary','offsets','offset-dictionary'}
            for mode,w in sorted(row['Wires'].items()):
                wire=base64.b64decode(w,validate=True)
                out=decode(wire,mode,row["Source"].encode())
                assert out==ref,(row['Name'],mode)
                # Independently validate spans/index and source byte boundaries.
                source=row['Source'].encode()
                for pc,(r,c,x) in enumerate(zip(out['Records'],out['Coordinates'],out['Constants'])):
                    assert r['Span']==pc and r['Reserved']==0
                    assert 0<=c[0]<=c[3]<=len(source)
                    for off,ln,col in (c[:3],c[3:]):
                        prefix=source[:off].decode().replace('\r\n','\n')
                        assert ln==prefix.count('\n')+1
                        assert col==len(prefix.rsplit('\n',1)[-1])+1
                    assert x=='0' or r['Kind']==4
                sha.update(row['Name'].encode()+b'\0'+mode.encode()+b'\0'+hashlib.sha256(wire).digest())
                count+=1;records+=len(out['Records'])
    print("SYMBOLIC3_INDEPENDENT_WIRE_ORACLE_PASS",len(names),count,records,sha.hexdigest())
if __name__=='__main__':
    main(sys.argv[1])

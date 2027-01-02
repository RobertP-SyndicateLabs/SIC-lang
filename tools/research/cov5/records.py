#!/usr/bin/env python3
"""Verify private numeric certificate shape + source/span/operation-domain evidence, not execution."""
import pathlib,json,hashlib,sys,collections
src=pathlib.Path(sys.argv[1]).read_bytes();raw=pathlib.Path(sys.argv[2]).read_bytes()
q=json.loads(raw);assert q["Version"]==5 and bytes(q["Source"])==hashlib.sha256(src).digest()
assert q["File"]=="record-specimen.sic" and q["RootName"]=="Parent" and q["Root"]==0
assert q["Policy"].startswith("typed-fraction-v5;")
assert len(q["Works"])==2
counts=collections.Counter()
for w in q["Works"]:
    assert w["Return"]=="FRACTION" and len(w["Types"])==w["Slots"]
    assert all(x in ("INTEGER","BOOLEAN","FRACTION") for x in w["Types"])
    assert len(w["Code"])==len(w["Spans"])==len(w["Constants"])
    for i,(r,s,literal) in enumerate(zip(w["Code"],w["Spans"],w["Constants"])):
        assert set(r)=={"Kind","Reserved","A","B","Span"} and all(type(v) is int for v in r.values())
        assert r["Reserved"]==0 and r["Span"]==i and 0<=r["A"]<=1<<24 and 0<=r["B"]<=1<<24
        assert r["Kind"] in set(range(1,24))|set(range(28,54))
        counts[r["Kind"]]+=1
        assert set(s)=={"Start","End"}
        for edge in ("Start","End"):
            pos=s[edge];assert set(pos)=={"Offset","Line","Column"}
            off=pos["Offset"];assert 0<=off<=len(src)
            prefix=src[:off]
            assert pos["Line"]==prefix.count(b"\n")+1
            assert pos["Column"]==len(prefix.rsplit(b"\n",1)[-1])+1
        assert s["Start"]["Offset"]<s["End"]["Offset"]
        if 41<=r["Kind"]<=53:
            assert r["A"]==r["B"]==0 and literal==""
        if r["Kind"]==4:
            assert literal==str(int(literal)) and abs(int(literal)).bit_length()<=65536
        else:assert literal==""
assert all(counts[i]>0 for i in range(41,54)),counts
print("COV5_PRIVATE_RECORD_WITNESS_PASS",len(q["Works"]),sum(counts.values()),len(raw),hashlib.sha256(raw).hexdigest(),"all 13 fraction opcodes")

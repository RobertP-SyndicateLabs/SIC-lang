#!/usr/bin/env python3
"""Prospective semantic envelope: restricted source-to-record certificate,
and independent target execution against empirical SIC fingerprints."""
import json,re,sys,subprocess,collections,hashlib
sys.set_int_max_str_digits(0)
OPS="+-*/%"
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER, SIGIL c AS INTEGER MUST YIELD INTEGER:\n'
TAIL="\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n"
def manuscript(a,b):return HEAD+f"SIGIL local BE a {a} b\nBESTOW local {b} c"+TAIL
def rec(kind,line,**kw):return dict(Kind=kind,Line=line,**kw)
def produce(src):
 if not src.startswith(HEAD) or not src.endswith(TAIL):raise ValueError("envelope")
 a,b=src[len(HEAD):-len(TAIL)].splitlines()
 if not (a.startswith("SIGIL local BE a ") and a.endswith(" b") and b.startswith("BESTOW local ") and b.endswith(" c")):raise ValueError("body")
 ops=(a[17:-2],b[13:-2])
 if any(o not in OPS or len(o)!=1 for o in ops):raise ValueError("operator")
 records=[rec("poll",0),rec("charge",6)]
 for line,op,d,l,r in [(7,ops[0],"local","a","b"),(8,ops[1],"result","local","c")]:
  records.append(rec("charge",line))
  if line==8:records.append(rec("poll",line))
  records.append(rec("poll",line))
  records.extend(rec("charge",line) for _ in range(3))
  records.append(rec("calculate",line,Dest=d,A=l,B=r,Operator=op))
  if line==8:records.append(rec("poll",line))
 records.extend([rec("poll",6),rec("publish",0,A="result")]);return records
def verify(src,records):
 match=re.fullmatch(re.escape(HEAD)+r"SIGIL local BE a ([-+*/%]) b\nBESTOW local ([-+*/%]) c"+re.escape(TAIL),src)
 if not match:return False
 a,b=match.groups()
 def charge(n):return {"Kind":"charge","Line":n}
 def poll(n):return {"Kind":"poll","Line":n}
 return records==[poll(0),charge(6),charge(7),poll(7),charge(7),charge(7),charge(7),
 {"Kind":"calculate","Line":7,"Dest":"local","A":"a","B":"b","Operator":a},charge(8),poll(8),poll(8),charge(8),charge(8),charge(8),
 {"Kind":"calculate","Line":8,"Dest":"result","A":"local","B":"c","Operator":b},poll(8),poll(6),{"Kind":"publish","Line":0,"A":"result"}]
def inputs():
 m=(1<<65536)-1
 return [(-7,3,2),(7,-3,-2),(-7,-3,0),(7,0,3),(0,1,-1),(9223372036854775807,2,2),(m,2,2),(-m,-1,1)]
def py_eval(r, mutation=""):
 f={"value":"","code":"","cause":"","source":"","output":"","steps":0,"polls":0,"calls":0,"returned":False,"line":0}
 v=dict(zip("abc",inputs()[r["Input"]]))
 def fail(c,x,n):
  f.update(code=c,cause=x,line=n,source="cov2-witness.sic" if n else "")
  return f
 for o in r["Records"]:
  k,n=o["Kind"],o["Line"]
  if k in ("poll","charge"):
   f["polls"]+=1
   if mutation=="budget_first" and k=="charge" and f["steps"]>=r["Budget"]:return fail("C1-R001","execution step limit exceeded",n)
   if r["Cancel_at"] and f["polls"]>=r["Cancel_at"]:return fail("C1-R018" if n else "","context canceled",n)
   if k=="charge":
    if f["steps"]>=r["Budget"]:return fail("C1-R001","execution step limit exceeded",n)
    f["steps"]+=1
  elif k=="calculate":
   x,y=v[o["A"]],v[o["B"]];op=o["Operator"]
   if op=="+":z=x+y
   elif op=="-":z=x-y
   elif op=="*":z=x*y
   else:
    if not y:return fail("C1-R010","INTEGER division by zero",n)
    q=(abs(x)//abs(y))*(-1 if (x<0)!=(y<0) else 1)
    if mutation=="floor":q=x//y
    z=q if op=="/" else x-q*y
   if mutation=="wrap64":z=(z+(1<<63))%(1<<64)-(1<<63)
   if abs(z).bit_length()>65536 and mutation!="no_ceiling":return fail("C1-R001","INTEGER resource ceiling exceeded",n)
   v[o["Dest"]]=z
  elif k=="publish":f.update(returned=True,value=str(v[o["A"]]))
  else:raise ValueError(k)
 return f
def normalize(f):
 f=dict(f);f["line"]=f.pop("span")["Start"]["Line"];return f
def main():
 rows_path,go_bin=sys.argv[1:]
 rows=[json.loads(l) for l in open(rows_path)]
 req=[];expected=[];counts=collections.Counter();semantic_mut=collections.Counter()
 for r in rows:
  src=manuscript(r["op1"],r["op2"]);records=produce(src)
  assert verify(src,records),src
  q={"Records":records,"Input":r["input_index"],"Budget":r["budget"],"Cancel_at":r["cancel_at"]}
  e=normalize(r["expected"]);assert normalize(r["actual"])==e
  p=py_eval(q);assert p==e,(r["label"],q["Budget"],q["Cancel_at"],p,e)
  req.append(q);expected.append(e);counts[(e["code"] or ("success" if e["returned"] else "host_cancel"),e["cause"])]+=1
  for m in ("floor","wrap64","no_ceiling","budget_first"):
   if py_eval(q,m)!=e:semantic_mut[m]+=1
 proc=subprocess.run([go_bin],input="".join(json.dumps(q)+"\n" for q in req),text=True,capture_output=True,check=True)
 got=[json.loads(l) for l in proc.stdout.splitlines()];assert len(got)==len(expected)
 for i,(g,e) in enumerate(zip(got,expected)):assert g==e,(i,g,e)
 print("ROWS",len(rows),"PYTHON_MATCH",len(rows),"GO_MATCH",len(rows))
 print("OUTCOMES",sorted(counts.items()))
 print("SEMANTIC_MUTANTS",sorted(semantic_mut.items())); assert len(semantic_mut)==4
 mutated=0
 for a in OPS:
  for b in OPS:
   s=manuscript(a,b);r=produce(s)
   for i in range(len(r)):
    assert not verify(s,r[:i]+r[i+1:]);mutated+=1
    assert not verify(s,r[:i]+[r[i],r[i]]+r[i+1:]);mutated+=1
   for i in (7,14):
    changed=[dict(x) for x in r];changed[i]["A"],changed[i]["B"]=changed[i]["B"],changed[i]["A"];assert not verify(s,changed);mutated+=1
    for o in OPS:
     if o!=r[i]["Operator"]:
      changed=[dict(x) for x in r];changed[i]["Operator"]=o;assert not verify(s,changed);mutated+=1
   assert not verify(s.replace("SIGIL local","SIGIL other"),r);mutated+=1
 print("CERTIFICATE_MUTANTS_REJECTED",mutated)
 print("SOURCE_SET",25)
 print("ROWS_SHA256",hashlib.sha256(open(rows_path,"rb").read()).hexdigest())
 print("INTEROP0_BOUNDED_DESIGN_PASS")
if __name__=="__main__":main()

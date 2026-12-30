"""Independent strict source recognizer and exact Runic certificate checker.

No producer/parser/normalizer from SIC is imported. Positions are derived from
the fixed ASCII source envelope; unsupported source is rejected, not generalized.
"""
import hashlib, json, re, sys
sys.set_int_max_str_digits(0)
OPS="+-*/%"
KINDS={"+":15,"-":16,"*":17,"/":28,"%":29}
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
PARENT="WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER, SIGIL c AS INTEGER MUST YIELD INTEGER:\n"
CALL="SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result"
CHILD="WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:\n"
CLOSE="CEASE WORK."
TAIL="WORK MAIN:\nCEASE WORK.\n"
POLICY="entry:charge-before-depth/fresh-frame/by-value;return:owned-required/restore-on-all-exits;failure:unwind-without-continuation;success:restore-post-lifetime-finish;host:final-lifetime"
FILE="cov2-witness.sic"
def pairs_hook(pairs):
 d={}
 for k,v in pairs:
  if k in d:raise ValueError("duplicate JSON field")
  d[k]=v
 return d
def parse(raw):
 if isinstance(raw,bytes):raw=raw.decode("utf-8",errors="strict")
 return json.loads(raw,object_pairs_hook=pairs_hook,parse_int=lambda x:int(x) if re.fullmatch(r"0|[1-9][0-9]*",x) else (_ for _ in ()).throw(ValueError("noncanonical number")),parse_constant=lambda x:(_ for _ in ()).throw(ValueError("nonfinite number")))
def identical(a,b):
 if type(a) is not type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(identical(a[k],b[k]) for k in a)
 if isinstance(a,list):return len(a)==len(b) and all(identical(x,y) for x,y in zip(a,b))
 return a==b
def span(s,a,b):
 def pos(n):
  return {"Offset":n,"Line":s.count("\n",0,n)+1,"Column":n-s.rfind("\n",0,n)}
 return {"Start":pos(a),"End":pos(b)}
ZERO={"Start":{"Offset":0,"Line":0,"Column":0},"End":{"Offset":0,"Line":0,"Column":0}}
def span6(s):
 return tuple(s[p][k] for p in ("Start","End") for k in ("Offset","Line","Column"))
def recognize(src):
 if type(src) is not str:raise ValueError("source type")
 m=re.fullmatch(re.escape(HEAD+PARENT+CALL+"\nBESTOW result ")+r"([-+*/%])"+re.escape(" c\n"+CLOSE+"\n"+CHILD+"BESTOW x ")+r"([-+*/%])"+re.escape(" y\n"+CLOSE+"\n"+TAIL),src)
 if not m:raise ValueError("unsupported source envelope")
 o2,o1=m.groups()
 lines=src.splitlines(keepends=True)
 loc=[sum(map(len,lines[:i])) for i in range(len(lines))]
 def line(n):return span(src,loc[n-1],loc[n-1]+len(lines[n-1].rstrip("\n")))
 def word(n,w,off=0):
  i=lines[n-1].index(w,off)
  return span(src,loc[n-1]+i,loc[n-1]+i+len(w))
 def work(n,e):return span(src,loc[n-1],loc[e-1]+len(CLOSE))
 return {"o1":o1,"o2":o2,"parent":work(6,9),"child":work(10,12),
         "call":line(7),"a":word(7,"SIGIL a"),"b":word(7,"SIGIL b"),
         "pret":line(8),"pexpr":word(8,f"result {o2} c"),"result":word(8,"result"),"c":word(8," c",7),
         "cret":line(11),"cexpr":word(11,f"x {o1} y"),"x":word(11,"x",7),"y":word(11,"y",7)}
def expected_bundle(src):
 s=recognize(src)
 # Source 'c' span excludes the leading whitespace used to find it uniquely.
 c=s["c"]; c["Start"]["Offset"]+=1;c["Start"]["Column"]+=1
 def w(i,name,num,slots,ws,entries):
  return {"ID":i,"Name":name,"Span":ws,"Parameters":num,"Slots":slots,
          "Code":[{"Kind":k,"Reserved":0,"A":a,"B":b,"Span":n} for n,(k,a,b,sp) in enumerate(entries)],
          "Spans":[sp for k,a,b,sp in entries],"Constants":[""]*len(entries)}
 def simple(k,sp):return (k,0,0,sp)
 def return_records(ret,expr,left,right,l,r,op):
  return [simple(1,ret),simple(3,ret),simple(2,expr),simple(1,expr),simple(1,left),(5,l,0,left),
          simple(1,right),(5,r,0,right),simple(KINDS[op],expr),simple(13,ret)]
 call=s["call"];a=s["a"];b=s["b"]
 p=[simple(1,call),(30,4,2,call),simple(2,a),simple(1,a),(5,0,0,a),(31,1,0,a),
    simple(2,b),simple(1,b),(5,1,0,b),(31,1,1,b),(32,1,11,call),(33,1,0,call),(34,1,0,call),(35,1,4,call)]
 p+=return_records(s["pret"],s["pexpr"],s["result"],s["c"],3,2,s["o2"])
 ch=return_records(s["cret"],s["cexpr"],s["x"],s["y"],0,1,s["o1"])
 return {"Version":2,"Source":list(hashlib.sha256(src.encode("ascii")).digest()),"File":FILE,"RootName":"Parent",
         "Policy":POLICY,"Root":0,"Works":[w(0,"Parent",3,4,s["parent"],p),w(1,"Child",2,2,s["child"],ch)]}
def verify(cert):
 try:
  if type(cert) is not dict or set(cert)!={"id","source","bundle"}:return False
  s=recognize(cert["source"])
  i=OPS.index(s["o1"])*5+OPS.index(s["o2"])
  return type(cert["id"]) is int and i==cert["id"] and identical(cert["bundle"],expected_bundle(cert["source"]))
 except (ValueError,TypeError,KeyError,IndexError):return False

def inputs():
 m=(1<<65536)-1
 return [(-7,3,2),(7,-3,-2),(-7,-3,0),(7,0,3),(0,1,-1),(9223372036854775807,2,2),
         (m,2,2),(-m,-1,1),(m,1,2),(-m,1,-2)]

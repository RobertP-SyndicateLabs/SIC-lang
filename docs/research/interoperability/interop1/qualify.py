#!/usr/bin/env python3
"""Reconstruction, typed transport and actual generated target qualification."""
from pathlib import Path
import sys, json, hashlib, copy, subprocess, collections, importlib.util, re, os
from semantics import parse,verify,identical,inputs,OPS
from generator import generate_all
from artifact_check import check
from legacy_strict import verify as legacy_verify
sys.set_int_max_str_digits(0)
HERE=Path(__file__).resolve().parent
def digest(path):return hashlib.sha256(Path(path).read_bytes()).hexdigest()
def compact(x):return json.dumps(x,ensure_ascii=True,separators=(",",":"))
def require(b,error):
 if not b:raise AssertionError(error)
def process(cmd,stdin):
 return subprocess.run(cmd,input=stdin,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
def outcome_count(r):
 return r["cause"] or "success" if r["returned"] else r["cause"]
def main():
 if len(sys.argv)!=5:raise SystemExit("qualify.py BUNDLES ROWS OLD_CHECK OUT")
 bundles,rows,old_path,output=map(Path,sys.argv[1:])
 output.mkdir(exist_ok=True)
 artifacts=output/"artifacts"
 specs=[parse(l) for l in bundles.open("rb")]
 require(len(specs)==25 and [c["id"] for c in specs]==list(range(25)), "bundle census")
 require(all(verify(c) for c in specs),"source to actual record correspondence")
 record_count=sum(len(w["Code"]) for c in specs for w in c["bundle"]["Works"])
 print("ACTUAL_ADMITTED_RECORDS",record_count,"SOURCES",len(specs),flush=True)
 generate_all(bundles,artifacts)
 old=importlib.util.spec_from_file_location("oldcheck",old_path);m=importlib.util.module_from_spec(old);old.loader.exec_module(m)
 controls=[];legacy_hits=0
 def ctrl(expected,actual,accept,verify_fn,raw=None):
  eraw=compact(expected);araw=compact(actual) if raw is None else raw
  try:ok=verify_fn(parse(araw))
  except (ValueError,TypeError):ok=False
  require(ok==accept,("Python gate mismatch",araw[:180],ok,accept))
  controls.append((eraw,araw,accept))
 for a in OPS:
  for b in OPS:
   src=m.manuscript(a,b);r=m.produce(src)
   require(m.verify(src,r) and legacy_verify(src,r),"legacy valid regression")
   ctrl(r,r,True,lambda x:legacy_verify(src,x))
   for n in range(len(r)):
    r0=copy.deepcopy(r);r0[n]["Line"]=float(r0[n]["Line"]);require(m.verify(src,r0),"reproduce legacy float acceptance");legacy_hits+=1
    ctrl(r,r0,False,lambda x:legacy_verify(src,x))
    r0=copy.deepcopy(r);r0[n]["Line"]=False
    if r[n]["Line"]==0:require(m.verify(src,r0),"reproduce legacy bool acceptance");legacy_hits+=1
    ctrl(r,r0,False,lambda x:legacy_verify(src,x))
 def walk_ints(v,p=()):
  if type(v) is int:yield p
  elif type(v) is dict:
   for k,a in v.items():yield from walk_ints(a,p+(k,))
  elif type(v) is list:
   for i,a in enumerate(v):yield from walk_ints(a,p+(i,))
 for c in specs:
  ctrl(c,c,True,verify)
  # Mutate every actual numeric field, including every full span coordinate.
  for p in walk_ints(c):
   q=copy.deepcopy(c);u=q
   for k in p[:-1]:u=u[k]
   j=p[-1];v=u[j]
   u[j]=float(v);ctrl(c,q,False,verify)
   u[j]=bool(v);ctrl(c,q,False,verify)
   u[j]=v+1;ctrl(c,q,False,verify)
  for path,val in [(("source",),c["source"].replace("WORK Child","WORK child",1)),(("bundle","Policy"),"stale"),
                   (("bundle","File"),"other.sic"),(("bundle","Works",0,"Constants",0),"0")]:
   q=copy.deepcopy(c);u=q
   for k in path[:-1]:u=u[k]
   u[path[-1]]=val;ctrl(c,q,False,verify)
  q=copy.deepcopy(c);q["bundle"]["Works"][0]["Code"].pop();ctrl(c,q,False,verify)
  q=copy.deepcopy(c);q["bundle"]["Works"][0]["Code"]+=q["bundle"]["Works"][0]["Code"][-1:];ctrl(c,q,False,verify)
  raw=compact(c);ctrl(c,None,False,verify,raw=raw.replace('"id":'+str(c["id"]),' "id":'+str(c["id"])+',"id":'+str(c["id"]),1))
  ctrl(c,None,False,verify,raw=raw+"{}")
  ctrl(c,None,False,verify,raw=raw.replace('"Reserved":0','"Reserved":-0',1))
  ctrl(c,None,False,verify,raw=raw.replace('"Reserved":0','"Reserved":null',1))
 # Bounded batches to avoid excessive transient memory from all control rows.
 gate=output/"gate"
 gate_source=output/"gate.go";gate_source.write_bytes((HERE/"gate.go.in").read_bytes())
 subprocess.run(["go","build","-p","2","-buildvcs=false","-o",gate,gate_source],check=True)
 for i in range(0,len(controls),256):
  block=controls[i:i+256]
  p=process([str(gate)],"".join(x+"\n"+y+"\n" for x,y,_ in block).encode())
  require(p.returncode==0,p.stderr[:200])
  require(p.stdout.splitlines()==[(b"true" if k else b"false") for _,_,k in block],("Go gate parity",i,p.stdout[:200]))
 print("LEGACY_ORIGINAL_COUNTEREXAMPLES",legacy_hits,"STRICT_GATE_ACCEPT",sum(k for _,_,k in controls),"STRICT_GATE_REJECT",sum(not k for _,_,k in controls),flush=True)
 del controls
 groups=collections.defaultdict(list)
 for raw in rows.open("rb"):
  r=parse(raw);require(identical(r["expected"],r["actual"]),"canonical vs nested")
  groups[r["id"]].append(r)
 counters=collections.Counter()
 outcome_hash=hashlib.sha256()
 hashes=[];n=artifact_mutants=invalid=0
 mutant_diffs=collections.Counter()
 bad_wires=[b"true 2 3 1 0\n",b"1.0 2 3 1 0\n",b"01 2 3 1 0\n",b"-0 2 3 1 0\n",b"1 2 3 1.0 0\n",b"1 2 3 1 0",b"1 2 3 1 0\r\n",b"1 2 3 1 0 0\n",b"1 2 3 -1 0\n",b"1  2 3 1 0\n",str(1<<65536).encode()+b" 2 3 1 0\n"]
 for c in specs:
  id=c["id"];base=artifacts/f"program{id:02}"
  gr=groups[id];expect=[r["expected"] for r in gr]
  wire="".join(" ".join(map(str,(*inputs()[r["input_index"]],r["budget"],r["cancel_at"])))+"\n" for r in gr).encode()
  require(base.with_suffix(".sic").read_text()==c["source"],"source identity")
  for lang in ("py","go"):
   f=base.with_suffix("."+lang);raw=f.read_bytes()
   require(check(c,raw,lang),"artifact independently checked")
   hashes.append(f"{id:02} {lang} {hashlib.sha256(raw).hexdigest()}")
   # Body, source span, omitted charge, call staging, runtime integrity mutation.
   for old,new in [(b"return t0",b"return v0"),(b"s.poll(entry)",b"s.charge(entry)"),(b"s.charge(entry)",b"s.poll(entry)"),(b",v0,v1)",b",v1,v0)"),(b"65536",b"65535"),(b"s.poll(sp(",b"s.poll(sp(0,")]:
    changed=raw.replace(old,new,1)
    if changed!=raw:
     require(not check(c,changed,lang),"accepted mutated artifact");artifact_mutants+=1
   if lang=="py":cmd=[sys.executable,str(f)]
   else:
    binary=output/"generated-bin"
    subprocess.run(["go","build","-p","2","-buildvcs=false","-o",binary,f],check=True)
    cmd=[str(binary)]
   p=process(cmd,wire)
   require(p.returncode==0 and p.stderr==b"",("target execution",id,lang,p.returncode,p.stderr[:200]))
   got=[parse(x) for x in p.stdout.splitlines()]
   require(len(got)==len(expect),("count",id,lang,len(got),len(expect)))
   for i,(a,b) in enumerate(zip(got,expect)):
    require(identical(a,b),("target mismatch",id,lang,i,a,b))
   # Sample malformed host transport across every generated artifact.
   for malformed in bad_wires:
    k=process(cmd,malformed)
    require(k.returncode==2 and not k.stdout,("malformed request",id,lang,k.returncode))
    invalid+=1
   # Actual executed negative semantic controls in both targets, not merely hash checks.
   mutations=[]
   if lang=="py":
    if id==18:mutations.append(("floor",b'(abs(a)//abs(b))*(-1 if (a<0)!=(b<0) else 1)',b'a//b'))
    if id==13:mutations.append(("ceiling",b'z.bit_length()>65536',b'z.bit_length()>131072'))
    if id==0:mutations.append(("poll_as_charge",b"s.poll(sp(",b"s.charge(sp("))
    if id==24:mutations.append(("remainder",b'a-self.quotient(a,b,span)*b',b'self.quotient(a,b,span)*0+a%b'))
   else:
    if id==18:mutations.append(("floor",b'.Quo(a,b)',b'.Div(a,b)'))
    if id==13:mutations.append(("ceiling",b'z.BitLen()>65536',b'z.BitLen()>131072'))
    if id==0:mutations.append(("poll_as_charge",b"s.poll(sp(",b"s.charge(sp("))
    if id==24:mutations.append(("remainder",b'.Rem(a,b)',b'.Mod(a,b)'))
   for name,old,new in mutations:
    changed=raw.replace(old,new,1);require(changed!=raw and not check(c,changed,lang),"semantic mutation refused")
    mutant=output/("mutant."+lang);mutant.write_bytes(changed)
    if lang=="py":mc=[sys.executable,str(mutant)]
    else:
     mb=output/"mutant-bin";subprocess.run(["go","build","-p","2","-buildvcs=false","-o",mb,mutant],check=True);mc=[str(mb)]
    rr=process(mc,wire);require(rr.returncode==0,("mutant process",lang,name,rr.stderr[:200]))
    got2=[parse(x) for x in rr.stdout.splitlines()]
    require(len(got2)==len(expect),"mutant row count")
    diff=sum(not identical(a,b) for a,b in zip(got2,expect))
    require(diff>0,("undetected semantic mutation",lang,name))
    mutant_diffs[lang+":"+name]=diff
   n+=len(got)
  counters.update(r["cause"] or "success" for r in expect)
  for e in expect:outcome_hash.update(compact(e).encode()+b"\n")
  print("TARGET_SOURCE",id,"MATCH",len(gr),flush=True)
 (output/"artifact-sha256.txt").write_text("\n".join(hashes)+"\n")
 print("TARGET_MATCHES",n,"PER_TARGET",n//2,"OUTCOMES",sorted(counters.items()),flush=True)
 print("ARTIFACT_MUTANTS_REJECTED",artifact_mutants,"MALFORMED_WIRE_REJECTED",invalid,"EXECUTED_SEMANTIC_MUTANTS",sorted(mutant_diffs.items()),flush=True)
 print("BUNDLES_SHA256",digest(bundles),"ROWS_SHA256",digest(rows),"OUTCOME_SHA256",outcome_hash.hexdigest())
 print("INTEROP1_GENERATED_CORRESPONDENCE_PASS")
if __name__=="__main__":main()

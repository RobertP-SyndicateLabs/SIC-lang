#!/usr/bin/env python3
"""Authenticated exact common-parent tree union; no runtime source edits."""
import hashlib,json,os,pathlib,subprocess,sys,tempfile
base="f9963d434850457e7fa5917676a0bee28cb27471"
base_tree="061be9dad4c4bc05a8d6c5d84186b3197f8ff57e"
repo,app,cov,aic=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
data=[
 ("APP.3",app,"APP3.patch","1c1fd3c22a30b270844483cb2a1fcdd8069178ac","3ca4aed71de594be1bc721f1a9a39bbf817b9a9b122409b448b3465060cb7daf"),
 ("COV.3b",cov,"COV3B.patch","76d50865dbd311edbca4be968dba0ed5f4cb6cba","b497afa4036416e9a3125736cdf95dfc0965210b31682d000dcf1393f4ce5daa"),
 ("AIC.1c",aic,"AIC1C.patch","0e4a551b33904c86fe5d3c8b7c1c111549fe7a89","38ea24a76bad22198d25085c93123e7962d9b27753a721de057ccd6759d66c6d")]
def git(*args,env=None,raw=False,input=None):
 r=subprocess.run(["git","-C",str(repo),*args],check=True,stdout=subprocess.PIPE,env=env,input=input)
 return r.stdout if raw else r.stdout.decode().strip()
def blob(tree,path):return git("show",tree+":"+path,raw=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
assert git("rev-parse","HEAD")==base and git("rev-parse","HEAD^{tree}")==base_tree and not git("status","--porcelain")
paths={};trees={}
with tempfile.TemporaryDirectory() as td:
 for label,packet,name,tree,mh in data:
  assert sha((packet/"SHA256SUMS").read_bytes())==mh
  subprocess.run(["sha256sum","-c","SHA256SUMS"],cwd=packet,check=True,stdout=subprocess.DEVNULL)
  assert (packet/"candidate-tree.txt").read_text().strip()==tree
  env=dict(os.environ,GIT_INDEX_FILE=td+"/"+label+".index")
  git("read-tree",base_tree,env=env);git("apply","--cached",str(packet/name),env=env)
  assert git("write-tree",env=env)==tree
  changed=git("diff","--name-only",base_tree,tree).splitlines()
  assert changed==(packet/"CHANGED_PATHS").read_text().splitlines()
  trees[label]=tree;paths[label]=set(changed)
  print("INDIVIDUAL_TREE_EXACT",label,tree,len(changed))
 assert paths["APP.3"]&paths["COV.3b"]=={"README.md","docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json"}
 assert paths["AIC.1c"]&(paths["APP.3"]|paths["COV.3b"])=={"README.md"}
 readme="README.md";h61="docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json"
 anchor=b"## What the language is designed to express\n"
 bpre,bsuf=blob(base_tree,readme).split(anchor,1)
 def insert_branch(label):
  branch=blob(trees[label],readme)
  assert branch.startswith(bpre) and branch.endswith(anchor+bsuf)
  insert=branch[len(bpre):len(branch)-len(anchor+bsuf)]
  assert insert and bpre+insert+anchor+bsuf==branch
  return insert
 covread=blob(trees["COV.3b"],readme);assert covread.count(anchor)==1
 runtime_readme=covread.replace(anchor,insert_branch("APP.3")+anchor)
 final_readme=runtime_readme.replace(anchor,insert_branch("AIC.1c")+anchor)
 def merge(b,a,c):
  if a==b:return c
  if c==b or a==c:return a
  assert type(b)==type(a)==type(c)==dict and b.keys()==a.keys()==c.keys()
  return {k:merge(b[k],a[k],c[k]) for k in b}
 br,ar,cr=[json.loads(blob(t,h61)) for t in (base_tree,trees["APP.3"],trees["COV.3b"])]
 joined=merge(br,ar,cr)
 assert joined["identities"]==ar["identities"] and len(joined["identities"])==53
 assert joined["source_registry_sha256"]==ar["source_registry_sha256"]
 changed={k for k in cr["source_sha256"] if cr["source_sha256"][k]!=br["source_sha256"][k]}
 assert changed=={"compiler/cov2c_evaluator.go"} and all(cr[k]==br[k] for k in cr if k!="source_sha256")
 assert all(joined["source_sha256"][k]==(cr["source_sha256"][k] if k in changed else ar["source_sha256"][k]) for k in ar["source_sha256"])
 joined_bytes=(json.dumps(joined,indent=2,ensure_ascii=False)+"\n").encode()
 assert (json.dumps(ar,indent=2,ensure_ascii=False)+"\n").encode()==blob(trees["APP.3"],h61)
 def add_blob(path,b):
  obj=git("hash-object","-w","--stdin",input=b)
  git("update-index","--add","--cacheinfo","100644,"+obj+","+path)
 def add_exact(label,path):
  mode,typ,obj=git("ls-tree",trees[label],"--",path).split("\t",1)[0].split()
  assert typ=="blob" and mode=="100644"
  git("update-index","--add","--cacheinfo",mode+","+obj+","+path)
 for label in ("APP.3","COV.3b"):
  for path in sorted(paths[label]-{readme,h61}):add_exact(label,path)
 add_blob(readme,runtime_readme);add_blob(h61,joined_bytes)
 runtime=git("write-tree");runtime_paths=set(git("diff","--name-only",base_tree,runtime).splitlines())
 assert runtime_paths==paths["APP.3"]|paths["COV.3b"]
 assert sha(blob(runtime,"docs/language-design/H60_DIAGNOSTIC_REGISTRY.json"))==joined["source_registry_sha256"]
 for path,digest in joined["source_sha256"].items():assert sha(blob(runtime,path))==digest,path
 identity_env=dict(os.environ,GIT_AUTHOR_NAME="SIC qualification snapshot",GIT_AUTHOR_EMAIL="qualification@example.invalid",GIT_AUTHOR_DATE="2026-12-30T00:00:00+00:00",GIT_COMMITTER_NAME="SIC qualification snapshot",GIT_COMMITTER_EMAIL="qualification@example.invalid",GIT_COMMITTER_DATE="2026-12-30T00:00:00+00:00")
 commit=git("-c","commit.gpgsign=false","-c","i18n.commitEncoding=UTF-8","commit-tree",runtime,"-p",base,env=identity_env,input=b"Integration VII exact runtime-only union snapshot\n")
 assert runtime=="3f97d4c173b3582fedc967265b7e5c92a42fdb68" and commit=="8fd59f3ab436cdb874e1015285748b79fbe56143"
 print("H61_STRUCTURED_UNION_PASS",len(joined["identities"]),len(joined["source_sha256"]))
 print("RUNTIME_ONLY_TREE",runtime);print("RUNTIME_ONLY_COMMIT",commit);print("RUNTIME_PATHS_EXACT",len(runtime_paths))
 for path in sorted(paths["AIC.1c"]-{readme}):add_exact("AIC.1c",path)
 add_blob(readme,final_readme)
 prebind=git("write-tree");combined_paths=set(git("diff","--name-only",base_tree,prebind).splitlines())
 assert prebind=="acd8e01cc8e6d5e899bba60bad55f0badb9684f5" and combined_paths==set.union(*paths.values())
 git("checkout-index","--all","--force")
 print("PREBIND_TREE",prebind);print("COMBINED_PATHS_EXACT",len(combined_paths))
 for path in sorted(combined_paths):
  labels=[label for label in paths if path in paths[label]]
  if len(labels)==1:assert blob(prebind,path)==blob(trees[labels[0]],path)
 print("BYTE_EXACT_NONOVERLAP_PASS")

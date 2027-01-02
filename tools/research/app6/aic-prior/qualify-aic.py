#!/usr/bin/env python3
"""Finite executable process qualification. No SIC execution is invoked."""
import base64, hashlib, json, pathlib, re, subprocess, sys, tempfile
from translate import convert

sic, repo, evidence = map(pathlib.Path, sys.argv[1:])
tool=sic
sha=lambda b:hashlib.sha256(b).hexdigest()
def proc(argv, data=None):
    return subprocess.run([str(x) for x in argv],input=data,capture_output=True,timeout=30,check=False)
cap=proc([tool,"aic","capabilities"])
assert cap.returncode==0 and not cap.stderr and len(cap.stdout)<=65536
manifest=json.loads(cap.stdout); mh=sha(cap.stdout)
assert cap.stdout==(repo/"internal/aic/capabilities.json").read_bytes()
registry=repo/manifest["diagnostic_registry"]["path"]
assert sha(registry.read_bytes())==manifest["diagnostic_registry"]["sha256"]
r=json.loads(registry.read_bytes())
for name,digest in r["source_sha256"].items():
    assert sha((repo/name).read_bytes())==digest,name
assert manifest["check_diagnostics"]==[
    dict(code=d["code"],phase=d["family"],meaning=d["meaning"])
    for d in r["identities"] if d["family"] in ("lexical","structural","semantic")]
assert sha((repo/"docs/language-design/H60_DIAGNOSTIC_REGISTRY.json").read_bytes())==r["source_registry_sha256"]
assert len(r["identities"])==manifest["diagnostic_registry"]["identity_count"]
assert len(r["source_sha256"])==manifest["diagnostic_registry"]["source_fingerprint_count"]
for name,digest in manifest["language_capability_boundary"]["authority_sha256"].items():
    assert sha((repo/name).read_bytes())==digest,name
assert set(k for k,v in manifest["operations"].items() if v["implemented"])=={"capabilities","check"}
phases={d["code"]:d["phase"] for d in manifest["check_diagnostics"]}
def request(src):
    return dict(schema_version=manifest["schema_version"],operation="check",
        baseline_commit=manifest["baseline_commit"],baseline_tree=manifest["baseline_tree"],
        manifest_sha256=mh,source_sha256=sha(src),source_b64=base64.b64encode(src).decode("ascii"))
def encode(q):return json.dumps(q,separators=(",",":"),ensure_ascii=True).encode("ascii")
def response(args,raw,code,status,reason=None):
    p=proc([tool,"aic",*args],raw)
    assert p.returncode==code and not p.stderr and len(p.stdout)<=65536,(args,p.returncode,status)
    j=json.loads(p.stdout)
    assert j["status"]==status and j["schema_version"]==manifest["schema_version"]
    assert j["baseline_commit"]==manifest["baseline_commit"] and j["baseline_tree"]==manifest["baseline_tree"]
    assert j["manifest_sha256"]==mh
    assert j.get("reason")==reason,(status,j.get("reason"),reason)
    assert b"PRIVATE_SENTINEL" not in p.stdout and b"PRIVATE_SENTINEL" not in p.stderr
    return j
fixture=[(str(p.relative_to(repo)),p.read_bytes(),None) for p in sorted(repo.rglob("*.sic")) if p.relative_to(repo).as_posix() != "examples/seismic_rank_research.sic"]
assert len(fixture)==54
head=b'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Fixture.\nMODE CHANT.\nPROFILE CIVIL.\n'
def body(b):return head+b"\nWORK MAIN:\n"+b+b"\nCEASE WORK.\n"
fixture += [
 ("app5-valid",body(b'SAY: TEXT(DECIMAL("1.25"))'),None),
 ("app5-wrong-member",body(b'SAY: INSCRIBE FIELD("x", DECIMAL("1.25")) AS JSON'),None),
 ("app5-bad-operand",body(b'SAY: TEXT(DECIMAL(7))'),None),
 ("app5-malformed-arity",body(b'SAY: TEXT(DECIMAL("1","2"))'),None),
 ] 
fixture+= [
 ("invalid_utf8",b'\xff',"C1-L001"),("embedded_nul",b'a\0b',"C1-L002"),
 ("illegal_char",b'@',"C1-L003"),("unterminated_text",b'"abc',"C1-L004"),
 ("invalid_escape",b'"\\q"',"C1-L005"),("bare_cr",b'a\rb',"C1-L006"),
 ("invalid_control",b'\x01',"C1-L007"),
 ("utf8_crlf_position",b'// \xce\xbb\r\n@',"C1-L003"),
 ("unicode_same_line",b'"\xce\xbb" @',"C1-L003"),
 ("secret_bad_identifier",body(b'SAY: PRIVATE_SENTINEL'),"C1-S004"),
 ("secret_bad_work",body(b'SUMMON WORK PRIVATE_SENTINEL'),"C1-S006"),
 ("secret_wrong_type",body(b'SIGIL x AS INTEGER BE "PRIVATE_SENTINEL"'),"C1-S005"),
 ("secret_malformed_header",head.replace(b'SIC 1.0',b'PRIVATE_SENTINEL')+b'WORK MAIN:\nCEASE WORK.\n',"C1-P003"),
 ("secret_unterminated_text",b'"PRIVATE_SENTINEL', "C1-L004"),
 ("secret_structural",body(b'PRIVATE_SENTINEL'),None),
 ("secret_invalid_escape",b'"PRIVATE_SENTINEL\\q"', "C1-L005"),
 ("secret_literal_comment",b'// PRIVATE_SENTINEL\n@',"C1-L003"),
 ("unknown_grammar",body(b'LET SIGIL x BE 5'),None),
 ("wrong_type",body(b'SIGIL x AS INTEGER BE "1"'),"C1-S005"),
 ("unbound",body(b'SAY: x'),"C1-S004"),
 ("duplicate",body(b'SIGIL x BE 1\nSIGIL x BE 2'),"C1-S003"),
 ("missing_work",body(b'SUMMON WORK Missing'),"C1-S006"),
 ("main_return",body(b'BESTOW 1'),"C1-S008"),
 ("recursive_main",body(b'SUMMON WORK MAIN'),"C1-S001"),
 ("fraction_type",body(b'SIGIL x AS FRACTION BE 1 / 3\nSAY: x'),None),
 ("static_only_division_zero",body(b'SAY: 1 / 0'),"pass"),
 ("static_only_raise",body(b'RAISE OMEN "PRIVATE_SENTINEL"'),"pass"),
 ("static_only_say",body(b'SAY: "PRIVATE_SENTINEL"'),"pass"),
 ("unknown_language",head.replace(b'SIC 1.0',b'SIC 2.0')+b'WORK MAIN:\nCEASE WORK.\n',None),
 ("source_limit_canonical",b' '*(4194305),"C1-P007"),
 ("token_limit_canonical",b'X '*500001,"C1-P007"),
 ("eof_empty",b'',None),
]
fixture += [
 ("fr1_exact_negative",body(b'SAY: TEXT(FRACTION -6 OVER 8)'),"pass"),
 ("fr1_exact_whole",body(b'SAY: TEXT(FRACTION 6 OVER 2)'),"pass"),
 ("fr1_exact_zero",body(b'SAY: TEXT(FRACTION 0 OVER 2)'),"pass"),
 ("fr1_static_zero_divisor",body(b'SAY: TEXT(FRACTION 1 OVER 0)'),"pass"),
 ("fr1_explicit_json_text",body(b'SIGIL f AS FRACTION BE FRACTION -6 OVER 8\nSAY: INSCRIBE TEXT(f) AS JSON'),"pass"),
 ("fr1_raw_fraction_json",body(b'SAY: INSCRIBE (FRACTION 1 OVER 3) AS JSON'),"C1-S012"),
 ("fr1_nonwhole_integer_static",body(b'SAY: TEXT(INTEGER(FRACTION 1 OVER 3))'),"pass"),
 ("fr1_typed_json_fraction",body(b'SAY: MANIFEST "\\"1/3\\"" AS JSON TO YIELD FRACTION'),"C1-S012"),
 ("fr1_implicit_concat",body(b'SAY: "f=" + (FRACTION 1 OVER 3)'),"C1-S005"),
 ("fr1_secret_wrong_domain",body(b'SAY: TEXT("PRIVATE_SENTINEL")'),"C1-S005"),
 ("fr1_secret_unknown_reference",body(b'SAY: TEXT(PRIVATE_SENTINEL)'),"C1-S004"),
 ("cov1_static_quotient",body(b'SAY: -7 / 3'),"pass"),
 ("cov1_static_remainder",body(b'SAY: -7 % 3'),"pass"),
 ("cov1_static_zero_remainder",body(b'SAY: 1 % 0'),"pass"),
]
fixture += [
 ("nested_acyclic_static", (repo/"examples/runic_nested_arithmetic_demo.sic").read_bytes(), "pass"),
 ("stream_sum_static", (repo/"examples/stream_sum.sic").read_bytes(), "pass"),
 ("stream_audit_static", (repo/"examples/evidence_audit_stream.sic").read_bytes(), "pass"),
 ("stream_ineligible_nonempty_main",body(b'SAY: "PRIVATE_SENTINEL"'),"pass"),
 ("canonical_static_trust_boundary",body(b'RAISE OMEN "PRIVATE_SENTINEL"'),"pass"),
]
fixture += [
 ("collection_count_static",body(b'SIGIL c BE MANIFEST "{}" AS JSON TO YIELD CODEX\nSAY: COUNT c'),"pass"),
 ("collection_wrong_count_domain",body(b'SAY: COUNT (7)'),"C1-S012"),
 ("collection_wrong_keys_domain",body(b'SAY: KEYS (7)'),"C1-S005"),
 ("collection_merge_wrong_left",body(b'SAY: MERGE (7) WITH (8)'),"C1-S005"),
 ("collection_contextual_literal",body(b'SIGIL COUNT BE 5\nSAY: COUNT'),"pass"),
 ("nested_transient_guard_static",(repo/"examples/runic_nested_guard_demo.sic").read_bytes(),"pass"),
 ("collection_real_catalog_static",(repo/"examples/seismic_catalog_audit.sic").read_bytes(),"pass"),
]
monitor=(pathlib.Path(__file__).parent/"monitor.sic").read_bytes()
monitor_head,main=monitor.split(b'WORK MAIN:',1)
retired=monitor_head+b'WORK MAIN:'+main.replace(b'SIGIL free BE OBSERVE',b'SIGIL PRIVATE_SENTINEL BE OBSERVE').replace(b'TEXT(free)',b'TEXT(PRIVATE_SENTINEL)').replace(b'SAY: "DONE"',b'SAY: PRIVATE_SENTINEL')
fixture += [
 ("renewal_monitor",monitor,"pass"),
 ("renewal_lowercase",monitor.replace(b"RENEWING OBSERVATIONS",b"renewing\n observations"),"pass"),
 ("renewal_retired_private",retired,"C1-S012"),
 ("renewal_unequal",monitor.replace(b'SAY: "NOT ENOUGH MEMORY"',b'SAY: "NOT ENOUGH MEMORY"\n SAY: "EXTRA"'),"C1-S012"),
 ("renewal_bad_clause",monitor.replace(b"RENEWING OBSERVATIONS",b"RENEWING"),"C1-P002"),
 ("renewal_duplicate",monitor.replace(b"RENEWING OBSERVATIONS",b"RENEWING OBSERVATIONS RENEWING OBSERVATIONS"),None),
 ("renewal_contextual_ids",body(b'SIGIL renewing BE 7\nSIGIL observations BE renewing\nSAY: observations'),"pass")
]
rows=[]
with tempfile.TemporaryDirectory() as td:
    file=pathlib.Path(td)/"PRIVATE_SENTINEL.sic"
    for name,src,expect in fixture:
        if name.startswith("app5-"):
            src=body(b'SAY: MANIFEST "1" AS DECIMAL TO YIELD') if name=="app5-malformed-arity" else convert(src.decode()).encode()
        file.write_bytes(src)
        cli=proc([sic,"analyze","--canonical",file])
        assert cli.returncode in (0,1),(name,cli.returncode)
        if cli.returncode==0:
            assert not cli.stderr
            match=re.fullmatch(rb"canonical analyze OK works=(\d+)\n",cli.stdout)
            assert match,name
            j=response(["check"],encode(request(src)),0,"check_passed")
            assert j["work_count"]==int(match[1]) and "diagnostic" not in j
            observed="pass"
        else:
            assert not cli.stdout
            match=re.fullmatch(re.escape(str(file).encode())+rb":(\d+):(\d+): (C1-[LPS]\d{3}): (.+)\n",cli.stderr)
            assert match,name
            line,col,code,msg=match.groups();code=code.decode()
            j=response(["check"],encode(request(src)),1,"check_refused")
            d=j["diagnostic"];assert d["source"]=="manuscript"
            assert d["span"]["start"]["line"]==int(line) and d["span"]["start"]["column"]==int(col)
            assert d["code"]==code and d["phase"]==phases[code] and d["message"]==msg.decode()
            observed=code
        assert j["source_sha256"]==sha(src)
        if expect is not None:assert observed==expect,(name,observed,expect)
        if name=="utf8_crlf_position":
            assert j["diagnostic"]["span"]==dict(start=dict(byte_offset=7,line=2,column=1),end=dict(byte_offset=8,line=2,column=2))
        if name=="unicode_same_line":
            assert j["diagnostic"]["span"]==dict(start=dict(byte_offset=5,line=1,column=5),end=dict(byte_offset=6,line=1,column=6))
        rows.append(dict(case=name,source_bytes=len(src),outcome=observed,response=j))
base=request(body(b'SAY: 1'))
def alter(k,v):return encode(dict(base,**{k:v}))
raw=encode(base)
controls=[
 ("duplicate",b'{"operation":"check",'+raw[1:],2,"request_error","duplicate_field"),
 ("duplicate_escaped",b'{"op\\u0065ration":"check",'+raw[1:],2,"request_error","duplicate_field"),
 ("unknown",alter("path","PRIVATE_SENTINEL"),2,"request_error","unknown_field"),
 ("case_alias",alter("Operation","check"),2,"request_error","unknown_field"),
 ("nested",alter("source_b64",{"x":"PRIVATE_SENTINEL"}),2,"request_error","non_string_field"),
 ("array",alter("source_b64",["abc"]),2,"request_error","non_string_field"),
 ("null",alter("source_b64",None),2,"request_error","non_string_field"),
 ("numeric",alter("source_b64",7),2,"request_error","non_string_field"),
 ("bool",alter("source_b64",False),2,"request_error","non_string_field"),
 ("top_array",b'[]',2,"request_error","malformed_request"),
 ("truncated",raw[:-1],2,"request_error","malformed_request"),
 ("trailing_object",raw+b'{}',2,"request_error","trailing_data"),
 ("trailing_garbage",raw+b'PRIVATE_SENTINEL',2,"request_error","trailing_data"),
 ("trailing_null",raw+b'null',2,"request_error","trailing_data"),
 ("empty",b'',2,"request_error","malformed_request"),
 ("missing",encode({k:v for k,v in base.items() if k!="source_b64"}),2,"request_error","missing_field"),
 ("unknown_version",alter("schema_version","sic-aic/2"),3,"unsupported_request","unknown_version"),
 ("unknown_operation",alter("operation","runic"),3,"unsupported_request","unsupported_operation"),
 ("execute_request",alter("operation","run"),3,"unsupported_request","unsupported_operation"),
 ("stream_request",alter("operation","stream"),3,"unsupported_request","unsupported_operation"),
 ("nested_request",alter("operation","runic-nested"),3,"unsupported_request","unsupported_operation"),
 ("deploy_request",alter("operation","deploy"),3,"unsupported_request","unsupported_operation"),
 ("translate_request",alter("operation","translate"),3,"unsupported_request","unsupported_operation"),
 ("external_path",alter("file","/PRIVATE_SENTINEL"),2,"request_error","unknown_field"),
 ("external_url",alter("url","https://PRIVATE_SENTINEL.invalid"),2,"request_error","unknown_field"),
 ("prior_commit",alter("baseline_commit","30230221b2756b8c6f06f5acd48bf062596802d5"),2,"request_error","stale_capabilities"),
 ("prior_tree",alter("baseline_tree","2f9f266fabee4aeafc204e3889376724c6423269"),2,"request_error","stale_capabilities"),
 ("prior_manifest",alter("manifest_sha256","03a83a83ba3f7eb941864b14e742da34a3fb5893c998ab7022a5fd9634ecee2b"),2,"request_error","stale_capabilities"),
 ("aic1b_commit",alter("baseline_commit","5799f03faa4d7e4491b0a76b1af3b824d3070f25"),2,"request_error","stale_capabilities"),
 ("aic1b_tree",alter("baseline_tree","a8d0c3141fdcef23e1568e30e0c44c27472c588a"),2,"request_error","stale_capabilities"),
 ("aic1b_manifest",alter("manifest_sha256","368609bb02dd8ae3331d2b2f829744af535ecb19da3380aa33045d976f07704b"),2,"request_error","stale_capabilities"),
 ("aic1c_commit",alter("baseline_commit","f9963d434850457e7fa5917676a0bee28cb27471"),2,"request_error","stale_capabilities"),
 ("aic1c_tree",alter("baseline_tree","061be9dad4c4bc05a8d6c5d84186b3197f8ff57e"),2,"request_error","stale_capabilities"),
 ("aic1c_manifest",alter("manifest_sha256","13e585d6513ce807602e0e4ce51b3d619c7d035a0b4e6e358f9a0989116bcaaf"),2,"request_error","stale_capabilities"),
 ("stale_commit",alter("baseline_commit","0"*40),2,"request_error","stale_capabilities"),
 ("stale_tree",alter("baseline_tree","0"*40),2,"request_error","stale_capabilities"),
 ("stale_manifest",alter("manifest_sha256","0"*64),2,"request_error","stale_capabilities"),
 ("stale_source",alter("source_sha256","0"*64),2,"request_error","source_digest_mismatch"),
 ("uppercase_digest",alter("source_sha256",base["source_sha256"].upper()),2,"request_error","invalid_source_digest"),
 ("bad_digest",alter("source_sha256","x"*64),2,"request_error","invalid_source_digest"),
 ("bad_b64",alter("source_b64","!!!!"),2,"request_error","invalid_source_encoding"),
 ("bad_b64_space",alter("source_b64","AAAA\n"),2,"request_error","invalid_source_encoding"),
 ("unpadded",alter("source_b64","YQ"),2,"request_error","invalid_source_encoding"),
 ("noncanonical",alter("source_b64","YR=="),2,"request_error","invalid_source_encoding"),
 ("raw_non_ascii",b'{"x":"\xff"}',2,"request_error","non_ascii_envelope"),
 ("surrogate",alter("source_b64","\ud800"),2,"request_error","non_ascii_field"),
 ("escaped_non_ascii",alter("source_b64","é"),2,"request_error","non_ascii_field"),
 ("over_source",encode(request(b' '*(4194306))),2,"request_error","source_limit"),
 ("over_request",b' '*(6291457),2,"request_error","request_limit"),
]
for name,raw,c,status,why in controls:
    j=response(["check"],raw,c,status,why)
    assert "diagnostic" not in j and "source_sha256" not in j and "work_count" not in j
    rows.append(dict(case=name,outcome=status,response=j))
for args,c,status,why in [(["run","PRIVATE_SENTINEL"],2,"request_error","usage"),(["run"],3,"unsupported_request","unsupported_operation"),([],2,"request_error","usage"),(["check","PRIVATE_SENTINEL"],2,"request_error","usage"),(["capabilities","PRIVATE_SENTINEL"],2,"request_error","usage"),(["stream"],3,"unsupported_request","unsupported_operation"),(["runic-nested"],3,"unsupported_request","unsupported_operation"),(["renewal-preview"],3,"unsupported_request","unsupported_operation")]:
    j=response(args,None,c,status,why)
    rows.append(dict(case="argv_"+str(len(args))+"_"+(args[0] if args else "none"),outcome=status,response=j))
evidence.mkdir(parents=True,exist_ok=True)
with (evidence/"process-rows.jsonl").open("w") as f:
    for row in rows:f.write(json.dumps(row,sort_keys=True,ensure_ascii=True)+"\n")
passed=sum(r["outcome"]=="pass" for r in rows)
refused=sum(r["outcome"].startswith("C1-") for r in rows)
print(f"AIC_MAINTAINED_PROCESS_PARITY {len(fixture)} exact CLI comparisons: {passed} pass, {refused} canonical refusal; {len(controls)+8} malformed/stale/unsupported controls")
print(f"AIC_MAINTAINED_REGISTRY_MATCH {len(phases)} static identities; {len(r['source_sha256'])} registry source hashes")
print("AIC_MAINTAINED_FIXED_LABEL_SPAN_AND_NONEXECUTION_PASS")
print("process_rows_sha256",sha((evidence/"process-rows.jsonl").read_bytes()))

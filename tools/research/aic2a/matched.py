#!/usr/bin/env python3
"""Local research host. Request bytes only, no execution, no network."""
import base64,hashlib,json,os,pathlib,re,signal,subprocess,sys,resource,selectors,time
MAX=1048576
REQ=2*MAX
OUT=65536
VERSION="sic-aic-matched/1"
STATUS={"static_pass":0,"static_refusal":1,"request_error":2,"unsupported_request":3,"tool_error":4,"resource_limit":5}
CATS={"syntax/structure error","lexical/token error","static domain/type error","unknown reference","duplicate declaration","other static refusal"}
FIELDS={"schema_version","language","manifest_sha256","source_sha256","source_b64"}
def sha(b):return hashlib.sha256(b).hexdigest()
def strict(raw):
    def pairs(xs):
        d={}
        for k,v in xs:
            if k in d:raise ValueError()
            d[k]=v
        return d
    d=json.loads(raw.decode("ascii"),object_pairs_hook=pairs)
    if not isinstance(d,dict) or set(d)!=FIELDS or not all(isinstance(v,str) and v.isascii() for v in d.values()):raise ValueError()
    return d
def response(status,**kw):return {"schema_version":VERSION,"status":status,**kw}
def limited(command,source,timeout=10):
    def caps():
        os.sched_setaffinity(0,{min(os.sched_getaffinity(0))})
        resource.setrlimit(resource.RLIMIT_AS,(2*1024**3,)*2)
        resource.setrlimit(resource.RLIMIT_CPU,(8,8))
        resource.setrlimit(resource.RLIMIT_FSIZE,(OUT,OUT))
        resource.setrlimit(resource.RLIMIT_CORE,(0,0))
        resource.setrlimit(resource.RLIMIT_NOFILE,(64,64))
    try:
        with __import__("tempfile").TemporaryFile() as f:
            f.write(source);f.seek(0)
            p=subprocess.Popen(command,stdin=f,stdout=subprocess.PIPE,stderr=subprocess.PIPE,start_new_session=True,preexec_fn=caps,env={"PATH":"/usr/bin:/bin"})
            sel=selectors.DefaultSelector();sel.register(p.stdout,selectors.EVENT_READ,"stdout");sel.register(p.stderr,selectors.EVENT_READ,"stderr")
            b={"stdout":bytearray(),"stderr":bytearray()};deadline=time.monotonic()+timeout
            try:
                while sel.get_map():
                    rem=deadline-time.monotonic()
                    if rem<=0:raise TimeoutError()
                    for key,_ in sel.select(rem):
                        v=os.read(key.fileobj.fileno(),8192)
                        if not v:sel.unregister(key.fileobj);continue
                        b[key.data]+=v
                        if sum(map(len,b.values()))>OUT:raise TimeoutError()
                rc=p.wait(timeout=max(0.001,deadline-time.monotonic()))
            except (TimeoutError,subprocess.TimeoutExpired):
                os.killpg(p.pid,signal.SIGKILL);p.wait();return "resource_limit",b"",b""
            finally:sel.close()
            if rc in (-signal.SIGXCPU,-signal.SIGKILL,-signal.SIGXFSZ):return "resource_limit",b"",b""
            return rc,bytes(b["stdout"]),bytes(b["stderr"])
    except (OSError,subprocess.SubprocessError):return "tool_error",b"",b""
def sandbox(root,lang):
    # New user + network namespace, new PID/IPC/UTS namespaces; no host home,
    # workspace, root filesystem, credentials, or submitted path mounted.
    base=["/usr/bin/unshare","--user","--map-root-user","--net","--","/usr/bin/bwrap","--unshare-pid","--unshare-ipc","--unshare-uts","--die-with-parent","--ro-bind","/usr/lib","/usr/lib","--ro-bind","/lib","/lib","--ro-bind","/lib64","/lib64","--proc","/proc","--dev","/dev","--tmpfs","/tmp","--clearenv","--setenv","GOMAXPROCS","1","--chdir","/tmp"]
    if lang=="python":
        return base+["--ro-bind","/usr/bin/python3.13","/usr/bin/python3.13","--ro-bind",str(root/"python-check.py"),"/checker.py","/usr/bin/python3.13","-I","-S","-B","/checker.py"]
    tool="aic-check" if lang=="sic" else "go-check"
    return base+["--ro-bind",str(root/tool),"/checker","/checker"]+(["check"] if lang=="sic" else [])
def native(root,lang,source):
    src=source
    if lang=="sic":
        m=json.loads((root/"native-capabilities.json").read_bytes())
        src=json.dumps({"schema_version":"sic-aic/1","operation":"check","baseline_commit":m["baseline_commit"],"baseline_tree":m["baseline_tree"],"manifest_sha256":sha((root/"native-capabilities.json").read_bytes()),"source_sha256":sha(source),"source_b64":base64.b64encode(source).decode()}).encode()
    return limited(sandbox(root,lang),src)
def feedback(root,lang,source):
    rc,b,err=native(root,lang,source)
    if isinstance(rc,str):return response(rc)
    if err:return response("tool_error")
    try:
        d=json.loads(b)
        if not isinstance(d,dict):raise ValueError()
        if lang=="sic":
            s=d["status"]
            if s=="check_passed" and rc==0:return response("static_pass")
            if s!="check_refused" or rc!=1:return response("tool_error")
            di=d["diagnostic"];phase=di["phase"];code=di["code"];start=di["span"]["start"]
            category={"lexical":"lexical/token error","structural":"syntax/structure error","semantic":"static domain/type error"}.get(phase,"other static refusal")
            if code=="C1-S004":category="unknown reference"
            return response("static_refusal",diagnostic={"category":category,"label":"source","coordinate_unit":"unicode_codepoint","line":start["line"],"column":start["column"]})
        if rc!=0:return response("tool_error")
        s=d["status"]
        if s in {"static_pass","unsupported_request","resource_limit","tool_error"}:return response(s)
        if s!="static_refusal" or d["category"] not in CATS:raise ValueError()
        diag={"category":d["category"],"label":"source"}
        if type(d.get("line")) is int and type(d.get("column")) is int and 0<d["line"]<=MAX and 0<d["column"]<=MAX:
            diag.update(line=d["line"],column=d["column"],coordinate_unit="utf8_byte" if lang=="go" else "native_python_offset")
        return response(s,diagnostic=diag)
    except (ValueError,TypeError,KeyError):return response("tool_error")
def run(root,raw):
    if len(raw)>REQ:return response("resource_limit")
    try:d=strict(raw)
    except (ValueError,UnicodeError,RecursionError):return response("request_error")
    if d["schema_version"]!=VERSION or d["language"] not in ("sic","python","go"):return response("unsupported_request")
    try:
        manifest=(root/"manifest.json").read_bytes()
        if d["manifest_sha256"]!=sha(manifest):return response("request_error")
        for name,h in json.loads(manifest)["sha256"].items():
            if sha((root/name).read_bytes())!=h:return response("tool_error")
        s=base64.b64decode(d["source_b64"],validate=True)
        if base64.b64encode(s).decode()!=d["source_b64"] or d["source_sha256"]!=sha(s):return response("request_error")
        if len(s)>MAX:return response("resource_limit")
        # Matched explicit ASCII source profile (not general language limits).
        if not s.isascii():return response("unsupported_request")
        return feedback(root,d["language"],s)
    except (ValueError,UnicodeError):return response("request_error")
    except OSError:return response("tool_error")
if __name__=="__main__":
    root=pathlib.Path(__file__).resolve().parent
    if sys.argv[1:]==["capabilities"]:
        sys.stdout.buffer.write((root/"manifest.json").read_bytes());sys.exit(0)
    if sys.argv[1:]!=["check"]:sys.exit(3)
    r=run(root,sys.stdin.buffer.read(REQ+1))
    out=json.dumps(r,separators=(",",":"),ensure_ascii=True).encode()
    if len(out)>512:out=b'{"schema_version":"sic-aic-matched/1","status":"tool_error"}';r=response("tool_error")
    sys.stdout.buffer.write(out+b"\n");sys.exit(STATUS[r["status"]])

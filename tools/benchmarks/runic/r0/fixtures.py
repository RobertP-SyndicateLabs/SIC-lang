from pathlib import Path
import hashlib, json, sys

repo, input, dest, suite = (Path(v).resolve() for v in sys.argv[1:5])
dest.mkdir()
policy = {row["Limit"]:row for row in json.loads(input.read_text())}
e = repo/"tools/benchmarks/dot/evidence/2026-12-18-cumulative"
manifest = {}

def case(name, source, expected, status="ok"):
    content=source.encode()
    (dest/f"{name}.sic").write_bytes(content)
    manifest[name]={"output":expected,"status":status,"source_sha256":hashlib.sha256(content).hexdigest()}

for name,n in (("policy-512",512),("policy-128-stop",128)):
    q=policy[n]
    case(name,q["Source"],q["Output"],q["Status"])

def loop_checksum(alternates):
    x=37
    for i in range(25000):
        x=(x*(13 if alternates and i%2 else 17)+i)%1000003
    return f"{x}\n"

for name,expected in (("checksum-0","37\n"),("checksum-25000",loop_checksum(False)),
                      ("decision-25000",loop_checksum(True)),("exact-12000","12001/3\n"),
                      ("governed-12000","[REDACTED]\n12000\n")):
    case(name,(e/"sentinels/cases"/f"{name}.sic").read_text(),expected)
case("wide-4096",(e/"combined/wide-4096.sic").read_text(),"12000\n")
case("capture-12000",(suite/"capture.sic").read_text(),"12000\n")
(dest/"oracle.json").write_text(json.dumps(manifest,sort_keys=True,indent=2)+"\n")

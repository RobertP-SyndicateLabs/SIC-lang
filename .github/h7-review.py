import pathlib, subprocess, sys
tmp = pathlib.Path(sys.argv[1])
path = tmp / "unknown.sic"
source = b'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Inspection.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\nSAY: missing\nCEASE WORK.\n'
path.write_bytes(source)

def run(which, *args):
    r = subprocess.run([tmp / which, *args], capture_output=True, timeout=10)
    if path.read_bytes() != source:
        raise SystemExit("input was modified")
    return r.returncode, r.stdout, r.stderr

placeholder = (0,b"[SIC] analyze is not implemented yet.\n",b"")
if run("old-cli","analyze",path,"--canonical") != placeholder:
    raise SystemExit("missing baseline reproduction")
print("BASELINE_MISPLACED_ANALYZE_FALSE_SUCCESS_REPRODUCED")
if run("new-cli","analyze",path) != placeholder:
    raise SystemExit("historical behavior changed")
for cmd in ["lex","parse","analyze"]:
    for args in [(path,"--canonical"),("--canonical","--canonical"),(path,"extra","--canonical")]:
        if run("new-cli",cmd,*args) != (1,b"",f"usage: sic {cmd} --canonical <file.sic>\n".encode()):
            raise SystemExit(f"dispatch mismatch {cmd} {args}")
code, out, err = run("new-cli","analyze","--canonical",path)
if code != 1 or out or b"C1-S004" not in err:
    raise SystemExit("expected unbound name rejection")
print("REVIEW_CLI_PASS malformed=9 historical=1 semantic=1")

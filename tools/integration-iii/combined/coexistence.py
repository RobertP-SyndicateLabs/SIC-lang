"""A synthetic same-manuscript witness for canonical FR.1 and opt-in COV.1."""
import json,pathlib,sys,tempfile,subprocess
base,candidate=(pathlib.Path(p).resolve(strict=True) for p in sys.argv[1:])
manuscript='''LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Combined.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
BESTOW a / b + a % b
CEASE WORK.
WORK MAIN:
SIGIL left BE -17
SIGIL right BE 5
SIGIL share AS FRACTION BE FRACTION -6 OVER 8
SAY: TEXT(share)
SUMMON WORK Compute WITH SIGIL left, SIGIL right TO YIELD SIGIL result
SAY: result
CEASE WORK.
'''
with tempfile.TemporaryDirectory() as cwd:
 p=pathlib.Path(cwd)/"combined.sic"; p.write_text(manuscript)
 snapshot=p.read_bytes()
 def test(label,binary,args,status,out,err):
    v=subprocess.run([str(binary),*args],cwd=cwd,capture_output=True,timeout=20)
    got=(v.returncode,v.stdout.decode(),v.stderr.decode())
    assert got==(status,out,err),(label,got)
    assert p.read_bytes()==snapshot
    print(json.dumps(dict(label=label,status=got[0],stdout=got[1],stderr=got[2])))
 # Maintained baseline cannot admit the new fractional realization.
 test("base-check",base,["analyze","--canonical",p.name],1,"","combined.sic:13:6: C1-S005: expected INTEGER, received FRACTION\n")
 # Combined full source passes, and default execution emits both outcomes.
 test("combined-check",candidate,["analyze","--canonical",p.name],0,"canonical analyze OK works=2\n","")
 test("canonical-default",candidate,["run",p.name],0,"-3/4\n-5\n","")
 # Selected ordinary INTEGER work must never execute MAIN, though CHECK admitted it.
 test("explicit-runic-work",candidate,["runic",p.name,"Compute","-17","5"],0,"-5\n","")
 test("explicit-runic-main-refused",candidate,["runic",p.name,"MAIN"],1,"","[SIC] Runic preview: R.1 unsupported: WORK signature\n")
print("COMBINED_COEXISTENCE_PASS 5 exact process witnesses; canonical default and explicit Runic named-work selection")

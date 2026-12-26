"""Bounded live cancellation test outside timing; no partial result."""
import pathlib, subprocess, sys, tempfile, time, signal
if hasattr(sys,"set_int_max_str_digits"): sys.set_int_max_str_digits(0)
exe=str(pathlib.Path(sys.argv[1]).resolve(strict=True))
source='''LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL PreviewCancel.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
REPEAT WHILE b > 0:
a BECOMES a + 1
CEASE REPEAT
BESTOW a
CEASE WORK.
WORK MAIN:
CEASE WORK.
'''
with tempfile.TemporaryDirectory() as d:
 path=pathlib.Path(d)/"preview-cancel.sic";path.write_text(source)
 cmd=[exe,"runic",str(path),"Compute","0","1"]
 p=subprocess.run(cmd,capture_output=True,timeout=15)
 assert p.returncode==1 and p.stdout==b"" and b"C1-R001" in p.stderr,(p.returncode,p.stdout,p.stderr)
 print("RUNIC_CLI_LIVE_BUDGET_REFUSAL_PASS")
 # Wide input lengthens execution without changing the fixed resource
 # envelope. A successful observed live C1-R018 (not OS kill) is required.
 cmd[4]=str(1<<16384)
 for delay in (0.03,0.02,0.01):
  with subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.PIPE) as p:
   time.sleep(delay)
   if p.poll() is None:p.send_signal(signal.SIGINT)
   out,err=p.communicate(timeout=15)
   if p.returncode==130 and out==b"" and b"C1-R018" in err:
    print("RUNIC_CLI_LIVE_CANCEL_PASS",p.returncode,err.decode().strip())
    break
   assert out==b"" and p.returncode in (1,130,-signal.SIGINT),(p.returncode,out,err)
 else:raise RuntimeError("live Runic cancellation was not observed inside execution window; rerun on this host")

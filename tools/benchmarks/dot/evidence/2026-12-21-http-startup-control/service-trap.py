from pathlib import Path
import subprocess, sys, tempfile

binpath = Path(sys.argv[1]).resolve(strict=True)
with tempfile.TemporaryDirectory() as directory:
    file = Path(directory)/"probe.sic"
    file.write_text('LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Control.\nMODE CHANT.\n'
                    'PROFILE CIVIL.\nWORK MAIN:\nALTAR AT "127.0.0.1:0":\n'
                    'ROUTE GET "/health" TO ANSWER "ALIVE"\nCEASE ALTAR\n'
                    'SAY: "READY"\nSUSTAIN ALTAR\nCEASE WORK.\n')
    p = subprocess.run([str(binpath),"run",str(file)], capture_output=True, timeout=5)
    if p.returncode == 0 or p.stdout or b"DOT_STARTUP_CONTROL_ONLY" not in p.stderr:
        raise RuntimeError((p.returncode,p.stdout,p.stderr))
print("NOHTTP_CONTROL_TRAPS_SERVICE_BEFORE_PUBLICATION")

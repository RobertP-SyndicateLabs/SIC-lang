"""Exercise an already built SIC CLI in a private temporary directory."""
import pathlib, subprocess, sys, tempfile, re
binary=pathlib.Path(sys.argv[1]).resolve(strict=True)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Inspection.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'
with tempfile.TemporaryDirectory() as root:
    path=pathlib.Path(root)/'inspection sample.sic'
    def check(args,body,status,out='',diagnostic=None):
        src=(header+body+'\nCEASE WORK.\n').encode()
        path.write_bytes(src)
        result=subprocess.run([str(binary),*args,str(path)],cwd=root,stdin=subprocess.DEVNULL,capture_output=True,timeout=10)
        if result.returncode!=status or path.read_bytes()!=src:
            raise SystemExit(f"H66_PROCESS_STATUS {args} expected={status} actual={result.returncode} stderr={result.stderr!r}")
        if out=='tokens':
            if not re.fullmatch(rb'(?:\S+ \d+:\d+-\d+:\d+\n)+',result.stdout) or b'EOF ' not in result.stdout or b'DO_NOT_PRINT' in result.stdout:
                raise SystemExit('H66_TOKEN_OUTPUT')
        elif result.stdout!=out.encode():
            raise SystemExit(f'H66_STDOUT_MISMATCH {args} expected={out!r} actual={result.stdout!r}')
        if diagnostic is None:
            if result.stderr: raise SystemExit(f'unexpected stderr {result.stderr!r}')
        elif diagnostic.encode() not in result.stderr or str(path).encode() not in result.stderr:
            raise SystemExit(f'missing diagnostic {diagnostic}: {result.stderr!r}')
    check(['analyze','--canonical'],'SAY: 1 / 0',0,'canonical analyze OK works=1\n')
    check(['parse','--canonical'],'SAY: missing',0,'canonical parse OK works=1\n')
    check(['analyze','--canonical'],'SAY: missing',1,diagnostic='C1-S004')
    check(['lex','--canonical'],'SAY: @',1,diagnostic='C1-L003')
    check(['parse','--canonical'],'LET SIGIL x BE 10',1,diagnostic='C1-P001')
    check(['lex','--canonical'],'SAY: "DO_NOT_PRINT"',0,'tokens')
    check(['run'],'SAY: 1 / 0',1,diagnostic='C1-R010')
    check(['run'],'SAY: OBSERVE "memory.available"',1,diagnostic='C1-R020')
    check(['run'],'SAY: 7 / 2\nSCRIBE: "ready"',0,'3\n[SIC SCRIBE] ready\n')
    check(['run','--observe'],'SAY: 7',0,'7\n')
    check(['run'],'INVISIBLE SIGIL hidden BE "DO_NOT_PRINT"\nSAY: hidden',0,'[REDACTED]\n')
    check(['analyze'],'SAY: missing',0,'[SIC] analyze is not implemented yet.\n')
print('H66_PROCESS_CASES_PASS=12')

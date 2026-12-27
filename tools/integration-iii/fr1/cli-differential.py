"""FR.1 comparison: exact process statuses, streams, source paths, input immutability."""
import pathlib,sys,json,subprocess,tempfile
root=pathlib.Path(__file__).resolve().parent
base,candidate=(pathlib.Path(a).resolve(strict=True) for a in sys.argv[1:3])
contract=json.loads(pathlib.Path(sys.argv[3]).read_text())
rows=[]
delta={"fraction-TEXT-CHECK":{"status":0,"stdout":"canonical analyze OK works=1\n","stderr":""},
       "fraction-TEXT-run":{"status":0,"stdout":"1/3\n","stderr":""}}
def run(exe,args,cwd):
    proc=subprocess.run([str(exe),*args],cwd=cwd,stdin=subprocess.DEVNULL,capture_output=True,timeout=15)
    return {"status":proc.returncode,"stdout":proc.stdout.decode(),"stderr":proc.stderr.decode()}
def compare(name,args,cwd,expect_base=None,expect_candidate=None):
    before={p:p.read_bytes() for p in pathlib.Path(cwd).glob('*.sic')}
    b=run(base,args,cwd);c=run(candidate,args,cwd)
    assert all(p.read_bytes()==data for p,data in before.items()),name
    row={"name":name,"argv":args,"baseline":b,"candidate":c}
    rows.append(row)
    print(json.dumps(row),flush=True)
    if expect_base is not None: assert b==expect_base,(name,b,expect_base)
    assert c==(expect_candidate if expect_candidate is not None else b),(name,b,c)
with tempfile.TemporaryDirectory() as cwd:
    for f in (root/'fixtures').glob('*.sic'):
        (pathlib.Path(cwd)/f.name).write_bytes(f.read_bytes())
    for l in (root/'trackd-expected.jsonl').read_text().splitlines():
        r=json.loads(l)
        # Integration II already corrected exactly these host selection names.
        # Both integration lanes must now emit the corrected PR #3 diagnostic.
        expected = r['candidate'] if r['name'] in {
            "Runic-host-missing-'Missing'", "Runic-host-missing-'compute'",
            "Runic-host-missing-''", "Runic-host-missing-'line\\nbreak'"
        } else r['baseline']
        compare(r['name'],r['argv'],cwd,expected,delta.get(r['name']))
    assert len(rows)==38
    for r in contract['cases']:
        name=r['id']+'.sic'
        (pathlib.Path(cwd)/name).write_text(contract['manuscript_header']+r['body']+contract['manuscript_footer'])
        compare('H62-run-'+r['id'],['run',name],cwd)
        compare('H62-check-'+r['id'],['analyze','--canonical',name],cwd)
        # Corroborate historical outcome, not just candidate agreement.
        out=rows[-2]['baseline']
        assert out['stdout']==r['output']
        assert out['status']==(0 if r['stage']=='success' else 1)
        if r['stage']!='success': assert r['code'] in out['stderr']
    assert len(rows)==134
    print('FR1_CLI_DIFFERENTIAL 134 exact process comparisons: 132 unchanged; 2 intentional TEXT(FRACTION) admissions')

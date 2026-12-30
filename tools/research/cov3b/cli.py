import json, pathlib, subprocess, sys
sic=str(pathlib.Path(sys.argv[1]).resolve())
root=pathlib.Path(sys.argv[2]).resolve()
demo="examples/runic_nested_guard_demo.sic"
zero=str(pathlib.Path(__file__).parent/"zero.sic")
# Use a relative failure witness so the exact diagnostic remains portable.
zero="zero.sic"
rows=[]
def run(args,status,out,err_fragment="",cwd=root):
    p=subprocess.run([sic,*args],cwd=cwd,text=True,capture_output=True,timeout=10)
    assert p.returncode==status and p.stdout==out and ((not p.stderr) if not err_fragment else err_fragment in p.stderr),(args,p)
    row={"args":args,"status":p.returncode,"stdout":p.stdout,"stderr":p.stderr}
    rows.append(row)
run(["run",demo],0,"8\n")
run(["runic-nested",demo,"Parent","12","4"],0,"8\n")
run(["runic-nested",demo,"Parent","12","0"],0,"0\n")
run(["runic-nested",demo,"Parent","12","20"],0,"-1\n")
run(["runic-nested",demo,"Parent","0","4"],0,"0\n")
run(["runic",demo,"CheckCapacity","12","4"],1,"","unsupported")
run(["runic-nested","examples/runic_nested_arithmetic_demo.sic","Parent","-7","3"],0,"-21\n")
run(["runic","examples/runic_nested_arithmetic_demo.sic","Child","-7","3"],0,"-2\n")
run(["run",zero],0,"0\n",cwd=pathlib.Path(__file__).parent)
run(["runic-nested",zero,"Parent","0","0"],0,"0\n",cwd=pathlib.Path(__file__).parent)
run(["runic-nested",zero,"Parent","3","0"],1,"","C1-R010: INTEGER division by zero",cwd=pathlib.Path(__file__).parent)
for row in rows: print(json.dumps(row,sort_keys=True,separators=(",",":")))

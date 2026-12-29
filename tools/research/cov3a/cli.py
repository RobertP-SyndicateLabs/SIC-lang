import subprocess, sys, json
from pathlib import Path
binary, source=sys.argv[1:]
def run(args,status,stdout,refusal=None):
 p=subprocess.run([binary,*args],capture_output=True,text=True)
 assert p.returncode==status and p.stdout==stdout and (refusal is None or refusal in p.stderr),(args,p.returncode,p.stdout,p.stderr)
 print(json.dumps({"args":args,"status":p.returncode,"stdout":p.stdout,"stderr":p.stderr},sort_keys=True))
run(["run",source],0,"21\n")
for a,b,answer in [("7","3","21"),("-7","3","-21"),("7","-3","-19"),("-7","-3","19"),("0","3","0")]:
 run(["runic-nested",source,"Parent",a,b],0,answer+"\n")
run(["runic-nested",source,"Parent","7","0"],1,"","C1-R010")
run(["runic",source,"Child","-7","3"],0,"-2\n")
run(["runic",source,"Residue","-7","3"],0,"-1\n")
run(["runic",source,"Parent","7","3"],1,"","INVOKE")

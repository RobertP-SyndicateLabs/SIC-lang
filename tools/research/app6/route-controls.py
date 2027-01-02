#!/usr/bin/env python3
import json,pathlib,subprocess,sys,tempfile
sic,packet,out=map(lambda s:pathlib.Path(s).resolve(),sys.argv[1:])
def run(args):return subprocess.run([str(x) for x in args],capture_output=True,timeout=20)
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL R.\nMODE CHANT.\nPROFILE CIVIL.\n'
monitor=(packet/'aic-prior/monitor.sic').read_text()
with tempfile.TemporaryDirectory(dir=out) as td:
    d=pathlib.Path(td);p=d/'route.sic'
    i=0
    for op in ["ORDERROWS","GROUPROWS","TOTALROWS"]:
        expr=op+'(MANIFEST "[]" AS JSON TO YIELD LITANY,"k")'
        body='WORK Test MUST YIELD INTEGER:\nSIGIL result BE '+expr+'\nBESTOW 7\nCEASE WORK.\nWORK MAIN:\nSUMMON WORK Test TO YIELD SIGIL result\nSAY: result\nCEASE WORK.\n'
        p.write_text(head+body)
        # CHECK and ordinary canonical execution succeed before comparing
        # explicitly separate opt-in Runic routes.
        a=run([sic,"analyze","--canonical",p]);b=run([sic,"run",p])
        assert a.returncode==b.returncode==0 and b.stdout==b"7\n",(op,a.stderr,b.stderr)
        for route in ["runic","runic-nested","runic-typed-research"]:
            q=run([sic,route,p,"Test"])
            assert q.returncode!=0 and not q.stdout and q.stderr,(op,route,q.stdout,q.stderr)
            i+=1
        # Insert an ordinary static row expression in an otherwise
        # supported renewal manuscript. It must be refused before any
        # observation-dependent event or journal slot is admitted.
        p.write_text(monitor.replace("WORK MAIN:\n","WORK MAIN:\n    SIGIL scratch BE "+expr+"\n"))
        q=run([sic,"renewal-preview",p])
        assert q.returncode!=0 and q.stderr
        report=json.loads(q.stdout)
        assert report["steps"]==0 and not report["events"],(op,report)
        journal=d/("journal"+str(i))
        q=run([sic,"renewal-convergence-research",p,journal,32])
        assert q.returncode!=0 and q.stderr and len(q.stdout.splitlines())==1
        report=json.loads(q.stdout)
        assert report["steps"]==report["accepted_slots"]==report["committed_slots"]==report["visible_events"]==0 and not journal.exists(),(op,report)
        i+=2
print("APP6_ROUTE_REFUSALS",i,"ordinary canonical controls=3")

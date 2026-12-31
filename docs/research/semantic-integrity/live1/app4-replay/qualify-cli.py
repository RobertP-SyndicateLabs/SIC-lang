#!/usr/bin/env python3
"""Test actual candidate binary, built-in measured provider and cancellation."""
import io,json,signal,subprocess,sys,time
from pathlib import Path
from oracle import strict_load,check

def req(ok,msg):
    if not ok: raise AssertionError(msg)

def report(stdout):
    obj=strict_load(io.StringIO(stdout))
    req(type(obj) is dict and set(obj)=={"kind","steps","generations","events"},"report shape")
    req(obj["kind"]=="historical-simulated-actions","report kind")
    for k in ("steps","generations"):
        req(type(obj[k]) is int and obj[k]>=0,"report integer")
    if obj["events"] is None: obj["events"]=[]
    req(type(obj["events"]) is list,"report event list")
    return obj

def main():
    sic=Path(sys.argv[1]).resolve()
    src=Path(sys.argv[2]).resolve()
    out=Path(sys.argv[3]).resolve(); out.mkdir(parents=True,exist_ok=True)
    results=[]
    def perform(name,cmd,interrupt=None,timeout=35):
        start=time.monotonic()
        p=subprocess.Popen([str(sic),*cmd,name+".sic"],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,cwd=src)
        try:
            if interrupt is not None:
                time.sleep(interrupt); req(p.poll() is None,"exited before cancellation")
                p.send_signal(signal.SIGINT)
            stdout,stderr=p.communicate(timeout=timeout)
        except BaseException:
            p.kill(); p.communicate(); raise
        elapsed=time.monotonic()-start
        row={"case":name,"route":cmd,"status":p.returncode,"elapsed_seconds":round(elapsed,3),"stdout":stdout,"stderr":stderr}
        results.append(row); (out/"cli.json").write_text(json.dumps(results,indent=2)+"\n")
        return row

    row=perform("monitor",["analyze","--canonical"])
    req(row["status"]==0,"monitor CHECK refused")
    row=perform("monitor",["run","--observe"])
    req(row["status"]!=0 and row["stdout"]=="","ordinary route admitted renewal")
    normalized=[]
    for name,cycles,threshold,wait in (("monitor",3,300000,6),("fast",3,10**30,1),("zero",0,300000,0),("stable",70,300000,0)):
        row=perform(name,["renewal-preview"],timeout=max(35,cycles*wait+15))
        req(row["status"]==0 and not row["stderr"],f"preview {name} failed: {row}")
        ledger=report(row["stdout"])
        req(ledger["generations"]==cycles+1,"generation count")
        req(ledger["steps"]==19+26*cycles,"independent logical schedule")
        req(row["elapsed_seconds"]>=cycles*wait-0.01,"total time")
        measurements=check(ledger["events"],cycles=cycles,threshold=threshold,wait_seconds=wait)
        normalized.append({"case":name,"cycles":cycles,"threshold":threshold,"wait_seconds":wait,"completed":True,"steps":ledger["steps"],"records":ledger["events"]})
        print(f"APP4_REAL_PASS {name} cycles={cycles} measurements={len(measurements)} steps={ledger['steps']}",flush=True)
    row=perform("retired-ref",["analyze","--canonical"])
    req(row["status"]!=0 and not row["stdout"] and ("retir" in row["stderr"].lower() or "renew" in row["stderr"].lower() or "observ" in row["stderr"].lower()),"CHECK not diagnosing retired observation")
    for name in ("retired-ref","dependent-duration","unbalanced","zero-divisor","non-acquisition"):
        row=perform(name,["renewal-preview"])
        req(row["status"]!=0, f"unsupported {name} accepted")
        if row["stdout"].strip():
            ledger=report(row["stdout"])
            req(not ledger["events"] and ledger["generations"]==0, f"unsupported {name} accepted before admission")
        print(f"APP4_REFUSAL_PASS {name}",flush=True)
    row=perform("cancel",["renewal-preview"],interrupt=9)
    req(row["status"]==130 and "context canceled" in row["stderr"],"interrupted monitor did not report cancellation")
    ledger=report(row["stdout"])
    req(ledger["generations"]==2 and ledger["steps"]==45,"unexpected generation or charges on cancellation")
    check(ledger["events"],cycles=1,threshold=300000,wait_seconds=6,completed=False)
    normalized.append({"case":"cancel-partial","cycles":1,"threshold":300000,"wait_seconds":6,"completed":False,"records":ledger["events"]})
    print(f"APP4_LIVE_CANCEL_PASS status={row['status']} historical_events={len(ledger['events'])}",flush=True)
    (out/"real-normalized.json").write_text(json.dumps(normalized,indent=2)+"\n")
    print("APP4_REAL_CLI_PASS",flush=True)
if __name__=="__main__":
    main()

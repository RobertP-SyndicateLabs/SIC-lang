#!/usr/bin/env python3
"""Independent historical-journal CLI verification.
Run with candidate CLI binary; temp evidence paths cleaned.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import copy
import signal
import subprocess
import sys
import tempfile
import time
from datetime import datetime

bin=Path(sys.argv[1]).resolve()
basebin=Path(sys.argv[2]).resolve()
MAX_CHUNK=128
portable = len(sys.argv)>3 and sys.argv[3]=='--portable'
if not portable:
    import resource

def manuscript(cycles,wait=0):
    return f"""LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Journal.
MODE CHANT.
PROFILE CIVIL.
WORK Assess WITH SIGIL threshold AS INTEGER:
 SIGIL available BE OBSERVE "memory.available"
 SAY: "free memory (kB): " + TEXT(available)
 DISCERN available IS GREATER THAN threshold:
   SAY: "START"
 OTHERWISE:
   SAY: "WAIT"
 CEASE DISCERN
CEASE WORK.
WORK MAIN:
 SIGIL threshold BE 300000
 SIGIL free BE OBSERVE "memory.available"
 SAY: "free memory (kB): " + TEXT(free)
 SIGIL cycles BE 0
 REPEAT WHILE cycles IS LESS THAN {cycles}:
    AWAIT {wait} MILLISECONDS
    SUMMON WORK Assess WITH SIGIL threshold RENEWING OBSERVATIONS
    cycles BECOMES cycles + 1
 CEASE REPEAT
 SAY: "DONE"
CEASE WORK.
"""

def receipt_history(result,dest,allow_extra=False):
    assert set(result)=={"kind","steps","generations","events","accepted_events","committed_events","chunks","head_sha256","event_limit","chunk_events","journal_status"}
    assert result["kind"]=="historical-simulated-journal" and result["chunk_events"]==MAX_CHUNK
    actual=[]
    previous="0"*64
    for i in range(1,result["chunks"]+1):
        p=dest/f"chunk-{i:06}.json"
        raw=p.read_bytes()
        c=json.loads(raw)
        assert set(c)=={"kind","sequence","first_event","previous_sha256","events"}
        assert c["kind"]=="historical-simulated-actions-chunk"
        assert c["sequence"]==i and c["first_event"]==len(actual)+1 and c["previous_sha256"]==previous
        assert 1<=len(c["events"])<=MAX_CHUNK and (i==result["chunks"] or len(c["events"])==MAX_CHUNK)
        actual+=c["events"]
        assert (p.stat().st_mode&0o777)==0o600
        previous=hashlib.sha256(raw).hexdigest()
    assert previous==result["head_sha256"]
    assert len(actual)==result["committed_events"]
    assert len(result["events"])<=MAX_CHUNK
    actual+=result["events"]
    assert len(actual)==result["accepted_events"]
    if result["journal_status"]=="committed":
        assert not result["events"]
        assert len(list(dest.iterdir()))==result["chunks"]
    if not allow_extra:
        assert not list(dest.glob("*.pending"))
    for n,event in enumerate(actual):
        assert set(event)=={"generation","text","accepted","deadline"}
        assert datetime.fromisoformat(event["accepted"]) is not None
        if event["deadline"] is not None:
            assert datetime.fromisoformat(event["accepted"])<datetime.fromisoformat(event["deadline"])
        if n:
            assert datetime.fromisoformat(actual[n-1]["accepted"])<=datetime.fromisoformat(event["accepted"])
    return actual

def monitor_history(actual,cycles,complete):
    if complete: assert len(actual)==2+cycles*2 and actual[-1]["text"]=="DONE"
    for n,e in enumerate(actual):
        if e["text"]=="DONE":
            assert complete and n==len(actual)-1 and e["generation"]==cycles+1 and e["deadline"] is None
        elif n==0 or n%2:
            assert e["generation"]==1 if n==0 else e["generation"]==2+(n-1)//2
            assert e["deadline"] is not None
            assert e["text"].startswith("free memory (kB): ")
            value=int(e["text"].split(": ")[1])
        else:
            assert e["generation"]==actual[n-1]["generation"]
            assert e["deadline"]==actual[n-1]["deadline"]
            assert e["text"]==("START" if value>300000 else "WAIT")

def run(src,dest,slots,**kw):
    p=subprocess.run([str(bin),"renewal-journal-preview",str(src),str(dest),str(slots)],capture_output=True,text=True,timeout=25,**kw)
    return p,json.loads(p.stdout)

with tempfile.TemporaryDirectory(prefix="sic-journal-oracle-") as tmp:
    tmp=Path(tmp); src=tmp/"monitor.sic"
    for cycles,slots,complete in [(0,10,True),(64,300,True),(600,2000,True),(2500,6000,True),(600,1024,False)]:
        src.write_text(manuscript(cycles))
        dest=tmp/f"history-{cycles}-{slots}"
        p,r=run(src,dest,slots)
        assert p.returncode==(0 if complete else 1),(p.returncode,p.stderr[:300])
        assert r["steps"]==(19+26*cycles if complete else 35+26*511)
        assert r["journal_status"]=="committed"
        actual=receipt_history(r,dest)
        assert len(actual)==(2+cycles*2 if complete else slots)
        monitor_history(actual,cycles,complete)
        print("JOURNAL_CLI_PASS",cycles,slots,len(actual),r["steps"],r["chunks"])
    # Deliberate archive tampering checks. The hash chain detects
    # mismatched bytes; semantic oracle independently catches a rehashed
    # wrong decision and late timestamp. Not an authenticity guarantee.
    src.write_text(manuscript(64))
    good=tmp/"oracle-control"
    p,r=run(src,good,300)
    assert p.returncode==0
    base_events=receipt_history(r,good)
    monitor_history(base_events,64,True)
    for fault in ("missing","broken-chain","wrong-ordinal","wrong-decision","late","duplicate"):
        altered=tmp/f"mut-{fault}"
        shutil.copytree(good,altered)
        receipt=copy.deepcopy(r)
        p1=altered/"chunk-000001.json"
        c=json.loads(p1.read_bytes())
        if fault=="missing":
            p1.unlink()
        elif fault=="broken-chain":
            p1.write_bytes(p1.read_bytes()+b" ")
        else:
            if fault=="wrong-ordinal": c["first_event"]+=1
            elif fault=="wrong-decision":
                decision=c["events"][2];decision["text"]="WAIT" if decision["text"]=="START" else "START"
            elif fault=="late":
                c["events"][0]["accepted"]=c["events"][0]["deadline"]
            elif fault=="duplicate":
                c["events"][1]=copy.deepcopy(c["events"][0])
            p1.write_text(json.dumps(c))
            # Rehash the altered chain and update terminal hash so the
            # structural/semantic checker, not merely the digest, must catch it.
            previous=hashlib.sha256(p1.read_bytes()).hexdigest()
            for file in sorted(altered.glob("chunk-*.json"))[1:]:
                chunk=json.loads(file.read_bytes());chunk["previous_sha256"]=previous
                file.write_text(json.dumps(chunk));previous=hashlib.sha256(file.read_bytes()).hexdigest()
            receipt["head_sha256"]=previous
        caught=False
        try:
            events=receipt_history(receipt,altered)
            monitor_history(events,64,True)
        except (AssertionError,FileNotFoundError): caught=True
        assert caught,fault
        print("JOURNAL_ORACLE_MUTANT_CAUGHT",fault)
    print("JOURNAL_ORACLE_SELFCHECK_PASS 6")
    # Both old and candidate default preview must retain 1024 cap and
    # no prior changed command semantics; readings/timestamps vary.
    src.write_text(manuscript(600))
    for b in (basebin,bin):
        p=subprocess.run([str(b),"renewal-preview",str(src)],capture_output=True,text=True,timeout=25)
        r=json.loads(p.stdout)
        assert p.returncode==1 and r["kind"]=="historical-simulated-actions"
        assert set(r)=={"kind","steps","generations","events"}
        assert len(r["events"])==1024 and r["steps"]==13321 and r["generations"]==513
        monitor_history(r["events"],600,False)
    print("JOURNAL_OLD_CLI_CAP_PASS both")
    if not portable:
        # Actual kernel write failure/short write from sub-process-only 1KiB
        # regular-file rlimit; pipe preserves stdout receipt. No planted code.
        def limitfile():
            signal.signal(signal.SIGXFSZ,signal.SIG_IGN)
            resource.setrlimit(resource.RLIMIT_FSIZE,(1024,1024))
        dest=tmp/"shortwrite"
        p,r=run(src,dest,2000,preexec_fn=limitfile)
        assert p.returncode==1 and r["journal_status"]=="transfer-failed",(p.returncode,p.stderr)
        assert r["committed_events"]==0 and r["accepted_events"]==128 and r["chunks"]==0 and len(r["events"])==128
        assert not list(dest.iterdir()),list(dest.iterdir())
        monitor_history(receipt_history(r,dest),600,False)
        print("JOURNAL_KERNEL_WRITE_FAILURE_PASS",len(r["events"]),r["steps"])
        # A failing receipt cannot undo committed historical files. It must
        # nevertheless be reported as a failed CLI run, not success. Since
        # there is no terminal receipt, the reconstruction is only an
        # observed prefix, not a trusted terminal execution attestation.
        dest=tmp/"receipt-failure"
        with open("/dev/full","wb") as full:
            p=subprocess.run([str(bin),"renewal-journal-preview",str(src),str(dest),"2000"],stdout=full,stderr=subprocess.PIPE,text=True,timeout=25)
        assert p.returncode==1 and "receipt" in p.stderr
        chunks=sorted(dest.glob("chunk-*.json"))
        previous="0"*64; events=[]
        for i,chunk in enumerate(chunks,1):
            raw=chunk.read_bytes(); c=json.loads(raw)
            assert c["sequence"]==i and c["first_event"]==len(events)+1 and c["previous_sha256"]==previous
            events+=c["events"];previous=hashlib.sha256(raw).hexdigest()
        assert len(events)==1202
        monitor_history(events,600,True)
        print("JOURNAL_RECEIPT_FAILURE_PRESERVES_COMMITTED_PREFIX_PASS",len(events))
        # Deliberately combine disk failure with receipt failure. This loses
        # the untransferred tail and is explicitly outside durability claims.
        dest=tmp/"both-fail"
        with open("/dev/full","wb") as full:
            p=subprocess.run([str(bin),"renewal-journal-preview",str(src),str(dest),"2000"],stdout=full,stderr=subprocess.PIPE,text=True,timeout=25,preexec_fn=limitfile)
        assert p.returncode==1 and "receipt" in p.stderr and not list(dest.iterdir())
        print("JOURNAL_DOUBLE_FAILURE_TAIL_NOT_DURABLE_CONFIRMED")
    else:
        print("JOURNAL_LINUX_PROCESS_FAULTS_NOT_RUN")
    # Live cancellation, already accepted evidence moved after cancellation,
    # no completion event. Wait for actual first durable chunk before signal.
    src.write_text(manuscript(600,20))
    dest=tmp/"canceled"
    p=subprocess.Popen([str(bin),"renewal-journal-preview",str(src),str(dest),"2000"],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    for i in range(500):
        if (dest/"chunk-000001.json").exists():break
        if p.poll() is not None:raise AssertionError(p.communicate())
        time.sleep(.01)
    else:
        p.kill();raise AssertionError("first chunk not observed")
    p.send_signal(signal.SIGINT)
    stdout,stderr=p.communicate(timeout=5)
    r=json.loads(stdout)
    assert p.returncode==130,(p.returncode,stderr)
    assert r["journal_status"]=="committed" and r["accepted_events"]>=128 and r["accepted_events"]<1202
    monitor_history(receipt_history(r,dest),600,False)
    print("JOURNAL_CLI_SIGNAL_PASS",r["accepted_events"],r["steps"],r["chunks"])
    # No directory creation on admission fail and no overwriting old one.
    src.write_text("malformed SIC")
    dest=tmp/"invalid"
    p,r=run(src,dest,2000)
    assert p.returncode==1 and r["journal_status"]=="not-created" and not dest.exists()
    src.write_text(manuscript(3))
    dest=tmp/"preexisting";dest.mkdir();(dest/"sentinel").write_text("must preserve")
    p,r=run(src,dest,2000)
    assert p.returncode==1 and r["journal_status"]=="not-created"
    assert list(dest.iterdir())==[dest/"sentinel"] and (dest/"sentinel").read_text()=="must preserve"
    for args in [[],[str(src),str(tmp/"bad"),"0"],[str(src),str(tmp/"bad"),"32769"]]:
        p=subprocess.run([str(bin),"renewal-journal-preview",*args],capture_output=True)
        assert p.returncode==1 and not (tmp/"bad").exists()
    print("JOURNAL_ADMISSION_CLI_PASS 5")
print("RENEWAL_JOURNAL_CLI_ORACLE_PASS")

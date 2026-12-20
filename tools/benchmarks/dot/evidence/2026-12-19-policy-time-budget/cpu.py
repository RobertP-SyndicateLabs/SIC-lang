from collections import Counter
from pathlib import Path
import re
import sys

w=Path(sys.argv[1])
prefix="github.com/RobertP-SyndicateLabs/SIC-lang/"
def read(path):
    raw=path.read_text().split("Samples:\n")[1]
    samples, locations=raw.split("Locations\n",1)
    stacks={}
    for line in locations.split("Mappings\n",1)[0].splitlines():
        m=re.match(r"\s*(\d+): 0x\w+ M=\d+ (\S+)",line)
        if m:
            key=int(m[1]);stacks[key]=[m[2].removeprefix(prefix)]
        else:
            m=re.match(r"\s{8,}(\S+) \S+:\d+:\d+",line)
            if m:stacks[key].append(m[1].removeprefix(prefix))
    for line in samples.splitlines():
        m=re.fullmatch(r"\s*\d+\s+(\d+):\s+([0-9 ]+)\s*",line)
        if m:
            yield int(m[1]),[fn for i in m[2].split() for fn in stacks[int(i)]]

def classify(s):
    def has(*needles):return any(needle in f for f in s for needle in needles)
    admission=has(".admitCanonicalConsequences",".admitCanonicalControl")
    if has("interpretStructuredJSON","readStructuredJSON","decodeStructuredIntegerArray","readStructuredIntegerArrayNode"):
        return "JSON decoder"
    if has(".checkLifetime","executionLifetime).err","canonicalExecutor).charge","canonicalExecutor).tick"):
        return "Lifetime polls and budget charges"
    if has("readSigilBinding","captureSigilEntry","lookupLocked","storeSigilBinding","removeSigilBinding","deleteSigilEntry","canonicalFrame).resolve","newSigilTable","writeSigil","restoreSigilBinding"):
        return "Bindings inside preflight" if admission else "Bindings outside preflight"
    if admission:return "Other consequence/control checks"
    if has("runtime.mallocgc","runtime.gcDrain","runtime.gcAssistAlloc","runtime.gcBgMarkWorker","runtime.scanobject"):
        return "Allocation or GC outside categories above"
    if has(".expressionValue",".evaluateOutcome","canonicalExecutor).binary"):
        return "Other expression evaluation"
    if has("canonicalExecutor).instruction","canonicalExecutor).invoke"):
        return "Other statement/scope execution"
    return "Other host/harness samples"

for i in (1,2):
    raw=list(read(w/f"cpu{i}-raw.txt"))
    if not raw:raise RuntimeError("missing CPU samples")
    bins=Counter()
    rw=0
    total=sum(ns for ns,_ in raw)
    for ns,stack in raw:
        bins[classify(stack)]+=ns
        if stack and stack[0]=="sync/atomic.(*Int32).Add" and any("sync.(*RWMutex).R" in x for x in stack):
            rw+=ns
    print(f"PROFILE {i}: total sampled CPU {total/1e6:.0f} ms")
    for name,ns in bins.most_common():
        print(f"{100*ns/total:5.1f}%  {ns/1e6:6.0f} ms  {name}")
    print(f"{100*rw/total:5.1f}%  {rw/1e6:6.0f} ms  RWMutex reader atomic ops (overlaps categories above)")

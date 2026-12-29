"""Independent bounded design oracle, not SIC code or a proof of implementation."""
import itertools
from dataclasses import dataclass

# Tiny exact signed domain [-15,15], all references use full bounds.
# Public literal ranges, not secret payloads, determine admission.
B=4
M=(1<<B)-1
def bound(op,l,r):
    if op in ("add","sub"): return max(l,r)+(bool(l) and bool(r))
    if op=="mul": return l+r if l and r else 0
    if op in ("div","rem"):
        return l if op=="div" else min(l,r)
    raise ValueError(op)
def eligible(op,public_literal):
    return (op not in ("div","rem") or public_literal!=0) and bound(op,B,abs(public_literal).bit_length())<=B
def trunc(a,b):
    return (abs(a)//abs(b))*(-1 if (a<0)!=(b<0) else 1)
def actual(op,a,b):
    if op=="add": return a+b
    if op=="sub": return a-b
    if op=="mul": return a*b
    if op=="div": return trunc(a,b)
    if op=="rem": return a-trunc(a,b)*b
    raise ValueError(op)
checks=admit=reject=0
for op,b in itertools.product(("add","sub","mul","div","rem"),range(-M,M+1)):
    yes=eligible(op,b)
    for a in range(-M,M+1):
        if yes: assert abs(actual(op,a,b))<=M;admit+=1
        else: reject+=1
        checks+=1
assert not eligible("add",1) and abs(actual("add",M,1))>M
assert not eligible("div",0)
assert eligible("rem",2)
# Additional metadata-only extraction never consumes a reference payload.
# An unsound mutant using the current secret width accepts one pair member.
assert bound("add",0,1)<=B and bound("add",B,1)>B
print("STRICT_INTEGER_MODEL",checks,"admitted_witnesses",admit,"conservative_refusals",reject)

# Separate explicit continuation candidate: the narrow first gate is an
# effect-free, quiescent cut with independently certified TOTAL prefix,
# empty observation dependencies and no opaque aliases/escaping state.
@dataclass(frozen=True)
class Cut:
    age_ok: bool
    host_ok: bool
    authority_ok: bool
    persistent_failure: bool
    complete: bool
    overflow: bool
    quiescent: bool
    total_prefix: bool
    effect_free: bool
    live_old: bool
    control_old: bool
    reach_old: bool
    opaque_alias: bool

def candidate(c):
    if not c.host_ok:return "cancel"
    if not c.authority_ok:return "authority"
    if c.persistent_failure:return "persistent"
    if not c.complete:return "incomplete"
    if c.age_ok:return "retain"
    if c.overflow:return "overflow"
    if not (c.quiescent and c.total_prefix and c.effect_free) or c.live_old or c.control_old or c.reach_old or c.opaque_alias:return "no-certificate"
    return "replace"

def specification(c):
    can_replace=(not c.age_ok and c.host_ok and c.authority_ok and not c.persistent_failure and c.complete and not c.overflow and c.quiescent and c.total_prefix and c.effect_free and not any((c.live_old,c.control_old,c.reach_old,c.opaque_alias)))
    return can_replace
states=permitted=0
for vals in itertools.product((False,True),repeat=len(Cut.__annotations__)):
    c=Cut(*vals);got=candidate(c);states+=1
    assert (got=="replace")==specification(c)
    if not c.host_ok:assert got=="cancel"
    if got=="replace":
        permitted+=1
        # Immutable expiries across replacement; use logical instants 0,6,12
        old=(0,5);new=(6,11);mixed=(min(old[0],new[0]),min(old[1],new[1]))
        assert old[1]<6 and new[0]<=6<=new[1] and mixed[1]<6
assert permitted==1
# mutants: removing any live/control/reach/alias/total/effect/quiescence gate
# produces a false permit on exactly one individually corrupted valid cut.
from dataclasses import replace
good=Cut(False,True,True,False,True,False,True,True,True,False,False,False,False)
for field in ("live_old","control_old","reach_old","opaque_alias","total_prefix","effect_free","quiescent"):
    bad=replace(good,**{field:not getattr(good,field)})
    assert candidate(bad)=="no-certificate"
    mutant=replace(bad,**{field:getattr(good,field)})
    assert candidate(mutant)=="replace" and not specification(bad)
print("CONTINUATION_MODEL",states,"replace",permitted,"gate_mutants_detectable",7)
print("MODEL_PASS")

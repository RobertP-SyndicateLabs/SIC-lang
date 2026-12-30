"""Interop.0 compatibility checker replacement for the new isolated gate."""
import re
from semantics import identical
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER, SIGIL c AS INTEGER MUST YIELD INTEGER:\n'
TAIL="\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n"
def verify(src,records):
 if type(src) is not str:return False
 m=re.fullmatch(re.escape(HEAD)+r"SIGIL local BE a ([-+*/%]) b\nBESTOW local ([-+*/%]) c"+re.escape(TAIL),src)
 if not m:return False
 a,b=m.groups()
 def c(n):return {"Kind":"charge","Line":n}
 def p(n):return {"Kind":"poll","Line":n}
 return identical(records,[p(0),c(6),c(7),p(7),c(7),c(7),c(7),{"Kind":"calculate","Line":7,"Dest":"local","A":"a","B":"b","Operator":a},
  c(8),p(8),p(8),c(8),c(8),c(8),{"Kind":"calculate","Line":8,"Dest":"result","A":"local","B":"c","Operator":b},p(8),p(6),{"Kind":"publish","Line":0,"A":"result"}])

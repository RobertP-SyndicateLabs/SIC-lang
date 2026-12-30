#!/usr/bin/env python3
"""Fixed envelope, bounded test-input corpus; no SIC parser import."""
import sys,json,itertools
sys.set_int_max_str_digits(0)
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
P='WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER, SIGIL c AS INTEGER MUST YIELD INTEGER:\n'
C='WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:\n'
TAIL='WORK MAIN:\nCEASE WORK.\n'
CLOSE='CEASE WORK.\n'
M=(1<<65536)-1
OPS='+-*/%'
OLD=[(-7,3,2),(7,-3,-2),(-7,-3,0),(7,0,3),(0,1,-1),(9223372036854775807,2,2),(M,2,2),(-M,-1,1),(M,1,2),(-M,1,-2)]
NORM=[(-7,-2,1),(-3,0,0),(0,0,0),(0,3,2),(5,3,-2),(-6,4,3),(2,1,-1),(9223372036854775808,3,1),(4,2,1)]
def specs():
 for i,(x,y) in enumerate(itertools.product(OPS,repeat=2)):
  parent=f'SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result\nBESTOW result {y} c\n'
  child=f'BESTOW x {x} y\n'
  grids=[j for j in range(len(OLD)) if (x==y and j<5) or (x=='*' and y=='/' and j==6) or (x=='+' and y=='+' and j==8)]
  yield dict(id=i,source=HEAD+P+parent+CLOSE+C+child+CLOSE+TAIL,inputs=[[str(x) for x in a] for a in OLD],grids=grids,legacy=True)
 bodies=[
 ('DISCERN a > b:\na BECOMES a - b\nOTHERWISE:\na BECOMES a + b\nCEASE DISCERN\nBESTOW a\n',''),
 ('DISCERN a < 0:\na BECOMES a / b\nOTHERWISE:\na BECOMES a % b\nCEASE DISCERN\nBESTOW a\n',''),
 ('REPEAT WHILE b > 0:\nDISCERN a < 0:\na BECOMES a + b\nOTHERWISE:\na BECOMES a - b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a\n',''),
 ('REPEAT WHILE b > 0:\nDISCERN a > b:\na BECOMES a / b\nOTHERWISE:\na BECOMES a * b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a\n',''),
 ('REPEAT WHILE b > 0:\nDISCERN a < 0:\nDISCERN b > 2:\na BECOMES a + 1\nOTHERWISE:\na BECOMES a - 1\nCEASE DISCERN\nOTHERWISE:\na BECOMES a % b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a\n',''),
 ('SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result\nREPEAT WHILE b > 0:\nresult BECOMES result + b\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW result + c\n','DISCERN x < 0:\nx BECOMES x - y\nOTHERWISE:\nx BECOMES x + y\nCEASE DISCERN\nBESTOW x\n'),
 ('REPEAT WHILE b > 0:\nSUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result\na BECOMES result + c\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a\n','DISCERN x < 0:\nx BECOMES x / y\nOTHERWISE:\nx BECOMES x % y\nCEASE DISCERN\nBESTOW x\n'),
 ('DISCERN a > b:\nSUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL left\na BECOMES left + c\nOTHERWISE:\nSUMMON WORK Child WITH SIGIL b, SIGIL a TO YIELD SIGIL right\na BECOMES right - c\nCEASE DISCERN\nBESTOW a\n','REPEAT WHILE y > 0:\nx BECOMES x - y\ny BECOMES y - 1\nCEASE REPEAT\nBESTOW x\n'),
 ('REPEAT WHILE b > 0:\nDISCERN a > c:\nSUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL part\na BECOMES part + c\nOTHERWISE:\na BECOMES a - c\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a\n','x BECOMES x * y\nBESTOW x\n'),
 ('SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result\nBESTOW a + result\n','x BECOMES x - y\ny BECOMES y - 1\nBESTOW x + y\n')
 ]
 for i,(parent,child) in enumerate(bodies,25):
  # Child loop has y=a on false path; keep a small for that program.
  norm=NORM[:-2]+[NORM[-1]] if i==32 else NORM
  wide=[(M,M,1),(-M,2,1)] if i==25 else [(-M,2,1),(M,1,0)]
  if i==32:wide=[(M,2,1),(-M,1,1)] # chosen true vs negative-y branch
  inputs=norm+wide
  # Complete budget × cancellation prefix grids for both a successful
  # positive path and a signed/zero path; all other ordinary cases 1-D sweeps.
  grids=[1,4] if i in (25,26,30,32,34) else [3,6]
  yield dict(id=i,source=HEAD+P+parent+CLOSE+(C+child+CLOSE if child else '')+TAIL,inputs=[[str(x) for x in a] for a in inputs],grids=grids,legacy=False)
def main():
 for s in specs():print(json.dumps(s,separators=(',',':')))
if __name__=='__main__':main()

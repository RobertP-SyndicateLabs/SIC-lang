#!/usr/bin/env python3
from itertools import product
def trace(cap,old,future,schedule,rule):
 pending=[];out=[]
 for visible,drain in zip((old,)+future,schedule):
  if drain and pending:
   if rule=='visible-only-retire':
    if pending[0]:pending.pop(0)
   else:pending.pop(0)
  accept=len(pending)<cap
  out.append((accept,len(pending)))
  if not accept:break
  if rule!='visible-only-reserve' or visible:pending.append(visible)
 return tuple(out)
for rule in ('equal','visible-only-reserve','visible-only-retire'):
 n=0
 for cap,p,s in product(range(1,4),product((False,True),repeat=3),product((False,True),repeat=4)):
  if trace(cap,False,p,s,rule)!=trace(cap,True,p,s,rule):n+=1
 print('CONVERGENCE_INDEPENDENT_SCHEDULE_ORACLE',rule,'divergent',n,'pairs',384)
 assert (n==0)==(rule=='equal')

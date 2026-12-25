"""Independent unbounded mathematical oracle. TSV fields are never executable."""
import sys
sys.set_int_max_str_digits(0)
L=2**65536-1
M=2**63-1
m=-2**63
def check(v):
    if abs(v)>L: raise OverflowError()
    return v
def oracle(op,a,b):
    x=a
    try:
        if op=='add':x=check(x+b)
        elif op=='sub':x=check(x-b)
        elif op=='mul':x=check(x*b)
        elif op=='neg':x=check(-x)
        elif op=='addsub':x=check(check(x+b)-b)
        elif op=='mulsub':x=check(check(x*b)-x)
        elif op=='two':
            x=check(x+b)
            x=check(x*b)
        else: raise ValueError(op)
    except OverflowError:return 'limit',x
    return 'ok',x
pairs=[(0,0),(0,1),(1,-1),(-1,-1),(M,1),(m,-1),(M,2),(m,2),(2**63,-1),(-2**63-1,1),(2**63,1),(-2**63-1,-1),(2**63,2**63),(-2**63,2**63),(2**1024,-3),(-2**1024,3),(L,1),(-L,-1),(L,-1),(-L,1),(L,0),(-L,0),(L,2),(-L,2),(L,-2),(2**65535,2),(-2**65535,2),(2**32767,2**32768),(2**32768,2**32768),(2**32768,-2**32768),(L-2,2),(L-3,2),(-L+2,-2),(2**65535-1,2),(2**65535+1,2),(L,-L),(-L,L)]
for op in ('add','sub','mul','neg','addsub','mulsub','two'):
    for i,(a,b) in enumerate(pairs):
        status,x=oracle(op,a,b)
        print(op+str(i),op,a,b,status,x,sep='\t')

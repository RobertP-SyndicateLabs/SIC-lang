import sys
sys.set_int_max_str_digits(0)
def checked(v):
    if v.bit_length()>65536:raise OverflowError()
    return v
def run(op,a,b):
    x=a
    try:
        if op=='neg':x=checked(-x)
        elif op=='add':x=checked(x+b)
        elif op=='sub':x=checked(x-b)
        elif op=='mul':x=checked(x*b)
        elif op=='addsub':x=checked(checked(x+b)-b)
        elif op=='mulsub':x=checked(checked(x*b)-x)
        elif op=='two':
            x=checked(x+b)
            x=checked(x*b)
        else:raise ValueError(op)
    except OverflowError:return 'limit',x
    return 'ok',x
for line in sys.stdin:
    i,op,a,b,*_=line.rstrip('\n').split('\t')
    state,v=run(op,int(a),int(b))
    print(i,state,v,sep='\t')

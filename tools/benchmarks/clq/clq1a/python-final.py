import sys,time
name,n,mode=sys.argv[1:4]; n=int(n)
assert 0<=n<=10000
seed=1<<1024
def counter(n):
    i=0
    while i<n:i+=1
    return i
def accum(n):
    i=0;x=2
    while i<n:x+=i;i+=1
    return x
def conditional(n):
    i=0;x=0;h=n//2
    while i<n:x=x+i if i<h else x-i;i+=1
    return x
def local(n):
    i=0;x=2
    while i<n:
        y=i+2;y+=1;x+=y;i+=1
    return x
def nested(n):
    i=0;x=2
    while i<n:
        j=0
        while j<3:
            if j<2:x+=i+j
            else:x-=i*j
            j+=1
        i+=1
    return x
def wide(n):
    x=seed;i=0
    while i<n:
        y=x+i;x=y+1;i+=1
    return x
def wide_ceiling(n):
    x=seed;i=0
    while i<n:
        y=x+i
        if y.bit_length()>65536:raise OverflowError()
        x=y+1
        if x.bit_length()>65536:raise OverflowError()
        i+=1
    return x
work={"counter":counter,"accum":accum,"conditional":conditional,"local":local,"nested":nested,"wide":wide_ceiling if mode=="ceiling" else wide}[name]
def oracle(n):
    return {"counter":n,"accum":2+n*(n-1)//2,"conditional":(n//2)*(n//2-1)-n*(n-1)//2,"local":2+3*n+n*(n-1)//2,"nested":2+n,"wide":seed+n*(n+1)//2}[name]
want=[oracle(n),oracle(n+1)]
def batch(k):
    st=time.perf_counter_ns()
    for i in range(k):
        if work(n+(i&1))!=want[i&1]:raise AssertionError()
    return time.perf_counter_ns()-st
batch(2)
if mode=="once":print("CLQ_OK");sys.exit()
k=1
while batch(k)<8_000_000:k*=2
print("CLQ_RESULT",k,batch(k))

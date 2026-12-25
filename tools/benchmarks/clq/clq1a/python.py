import sys,time
name,n,mode=sys.argv[1:4]; n=int(n)
assert 0<=n<=10000
seed=1<<1024
def work(n):
    i=0
    if name=="counter":
        while i<n:i+=1
        return i
    if name=="wide":
        x=seed
        while i<n:
            y=x+i
            if mode=="ceiling" and y.bit_length()>65536:raise OverflowError()
            x=y+1
            if mode=="ceiling" and x.bit_length()>65536:raise OverflowError()
            i+=1
        return x
    x=0 if name=="conditional" else 2
    h=n//2
    while i<n:
        if name=="accum":x+=i
        elif name=="conditional":x=x+i if i<h else x-i
        elif name=="local":
            y=i+2;y+=1;x+=y
        elif name=="nested":
            j=0
            while j<3:
                if j<2:x+=i+j
                else:x-=i*j
                j+=1
        else:raise ValueError(name)
        i+=1
    return x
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

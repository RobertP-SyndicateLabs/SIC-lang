import sys,json,hashlib
sys.set_int_max_str_digits(0)
digest=lambda v:hashlib.sha256(str(v).encode()).hexdigest()
rows={(r['Name'],r['N'],r['Budget'],r['At']):r for r in map(json.loads,open(sys.argv[2]))}
n=0
for s in map(json.loads,open(sys.argv[1])):
 name,N=s['Name'],s['N'];r=rows[name,N,s['Steps']+1,0]
 assert r['LastB']==digest(0)
 if name=='ledger':expected=2+N*(N+1)//2
 elif name=='threshold':
  expected=2+min(N,49)-sum(k+1 for k in range(50,min(N,499)+1))+sum(k+1 for k in range(500,N+1))
  assert r['Binds']==r['Clears']==N and r['Init']==(digest(2) if N else '')
 elif name=='promotion':expected=(1<<63)-1
 elif name=='wide':expected=(1<<1024)-1
 elif name=='ceiling':
  expected=1<<65535;assert r['Code']=='C1-R001' and r['Cause']=='INTEGER resource ceiling exceeded' and not r['Value']
 else:raise ValueError(name)
 assert r['LastA']==digest(expected)
 if name!='ceiling':assert not r['Code'] and r['Value']==digest(expected)
 n+=1
print('Independent mathematical and committed-state oracle:',n,'cutoff-free cells match')

import gzip,json,sys
a,b=sys.argv[1:]
x=list(map(json.loads,gzip.open(a,'rt')));y=list(map(json.loads,gzip.open(b,'rt')))
assert len(x)==len(y)==64
for i,j in zip(x,y):
    assert i['Wires']['packed']==j['Wires']['packed']
    assert {k:v for k,v in i.items() if k!='Wires'}=={k:v for k,v in j.items() if k!='Wires'}
print('SYMBOLIC2_PRIOR_PACKED_AND_FIELDS_EXACT 64')

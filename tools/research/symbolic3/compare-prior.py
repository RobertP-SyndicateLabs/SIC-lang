import gzip,json,sys
a,b=sys.argv[1:]
x=list(map(json.loads,gzip.open(a,'rt')));y=list(map(json.loads,gzip.open(b,'rt')))
assert len(x)==len(y)==64
for i,j in zip(x,y):
    assert set(i['Wires'])=={'packed','delta','dictionary'}
    for lane,w in i['Wires'].items(): assert j['Wires'][lane]==w,(i['Name'],lane)
    assert {k:v for k,v in i.items() if k!='Wires'}=={k:v for k,v in j.items() if k!='Wires'}
print('SYMBOLIC3_PRIOR_ALL_FIELDS_AND_THREE_WIRES_EXACT',64)

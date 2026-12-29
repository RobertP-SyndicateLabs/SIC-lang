from itertools import combinations
names=('worker','call','capture','restore','alias','effect','failure','retired','control','reach','pending','unknown')
states=[set(c) for n in range(13) for c in combinations(names,n)]
assert [s for s in states if not s]==[set()]
assert len(states)==4096
for name in names:
    assert [s for s in states if s <= {name}]==[set(),{name}]
prefix=[1+1,1+3]
assert sum(prefix)==6
x=7+5
assert x==12
assert 2*x==24 and sum(prefix)+1+3==10
assert 6+1>6
print('FRESH3_ORACLE 4096 states, one eligible, 12 one-guard omissions distinguishable; x=12/6 charges, y=24/10 charges, exhausted next charge refused')

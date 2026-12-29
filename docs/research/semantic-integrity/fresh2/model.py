from itertools import combinations
names=('worker','call','capture','restore','alias','effect','failure','retired','control','reach','pending','unknown')
universe=set(names)
states=[set(c) for n in range(len(names)+1) for c in combinations(names,n)]
eligible=[s for s in states if not s]
assert len(states)==4096 and eligible==[set()]
for name in names:
    candidate=[s for s in states if not s.intersection(universe-{name})]
    assert candidate==[set(),{name}]
print("FRESH2_ORACLE states=4096 eligible=1 individually omitted guards detected=12")

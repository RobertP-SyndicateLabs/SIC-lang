"""Independent held-shape source enumerator; no Lean-generated fixture input."""
from pathlib import Path
import itertools,json,sys
raw=(Path(__file__).parent/'FirstLight.sic').read_bytes()
assert raw[206:223]==b'capacity - demand'
pre,post=raw[:206],raw[223:]
atoms=[b'capacity',b'demand',b'0',b'1',b'7',b'9']
terms=atoms+[b'-'+a for a in atoms]
exprs=terms+[a+b' '+o+b' '+b for a,o,b in itertools.product(terms,[b'+',b'-',b'*'],terms)]
sources=[pre+e+post for e in exprs]
assert len(sources)==len(set(sources))==444
rows=[dict(id=f'positive-{i:03}',source=s.hex(),admit=True) for i,s in enumerate(sources)]
# Every byte position in the real FirstLight witness mutated; preserve any true grammar members separately.
seen=set(sources)
for i in range(len(raw)):
    s=raw[:i]+bytes([raw[i]^1])+raw[i+1:]
    if s not in seen:
        rows.append(dict(id=f'bit-flip-{i:03}',source=s.hex(),admit=False))
        seen.add(s)
for i,e in enumerate([b'capacity/demand',b'capacity / demand',b'capacity % demand',
                      b'capacity  - demand',b'Capacity - demand',b'--capacity',b'8',
                      b'01',b'capacity - 7 * demand',b'(capacity - demand)',
                      b'0 + +1',b'"x"',b'missing',b'capacity\t- demand',b'']):
    s=pre+e+post
    assert s not in sources
    if s not in seen:
        rows.append(dict(id=f'outside-{i:03}',source=s.hex(),admit=False))
        seen.add(s)
for i,s in enumerate([b'',raw[:-1],raw+b'\n',raw.replace(b'\n',b'\r\n'),raw.replace(b'WORK MAIN:',b'WORK main:'),raw.replace(b'SCROLL FirstLight.',b'SCROLL Other.')]):
    if s not in seen:
        rows.append(dict(id=f'envelope-{i:03}',source=s.hex(),admit=False))
        seen.add(s)
for row in rows: print(json.dumps(row,separators=(',',':')))

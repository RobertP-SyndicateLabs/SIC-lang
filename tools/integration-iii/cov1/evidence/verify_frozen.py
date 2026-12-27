"""Independent exact Python integer check of the already frozen synthetic operands."""
import collections
import gzip
import json
import sys
sys.set_int_max_str_digits(0)
counts=collections.Counter()
pairs=set()
zeros=0
maxbits=0
with gzip.open(sys.argv[1], "rt", encoding="utf-8") as stream:
    for row in stream:
        typ, aa, bb, q0, r0 = json.loads(row)
        a,b=int(aa),int(bb)
        counts[typ]+=1
        assert (typ,aa,bb) not in pairs
        pairs.add((typ,aa,bb))
        maxbits=max(maxbits,a.bit_length(),b.bit_length())
        if b==0:
            assert q0 is None and r0 is None
            zeros+=1
            continue
        # Python's signed // differs from truncation; use the nonnegative
        # magnitude division and restore quotient/remainder signs separately.
        q,r=divmod(abs(a),abs(b))
        q*= -1 if (a<0)!=(b<0) else 1
        r*= -1 if a<0 else 1
        assert q==int(q0) and r==int(r0) and a==b*q+r and abs(r)<abs(b)
        assert q.bit_length()<=65536 and r.bit_length()<=65536
assert counts=={'matrix':361,'random':2048}
assert zeros==202 and maxbits==65536
print('INDEPENDENT_PYTHON_ORACLE_PASS matrix=361 seeded=2048 zero_pairs=202 max_operand_bits=65536 successful_operator_results=4414 expected_zero_refusals=404')

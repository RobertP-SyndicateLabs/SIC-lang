from pathlib import Path
import sys
p=Path('compiler/cov2c_evaluator.go')
s=p.read_text()
fault=sys.argv[1]
old,new={
 'swapped-quotient':('canonicalIntegerQuotient(left, right)','canonicalIntegerQuotient(right, left)'),
 'wrong-remainder':('left.rem(right)','right.rem(left)'),
 'omit-post':('e.checkLifetime(span)\n\t\t\tpending.phase = 3','pending.phase = 3'),
 'corrupt-capture':('slots[pending.capture-1].bind(n)','one, _ := parseInteger("1"); n, _ = n.add(one); slots[pending.capture-1].bind(n)'),
}[fault]
assert s.count(old)==1
p.write_text(s.replace(old,new,1))

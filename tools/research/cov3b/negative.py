from pathlib import Path
import sys
p=Path("compiler/cov2c_evaluator.go")
s=p.read_text()
faults={
    "eager-and":("case 39: // guard AND: false suppresses the right expression\n\t\t\tif !condition {","case 39: // guard AND: false suppresses the right expression\n\t\t\tif false {"),
    "eager-or":("case 40: // guard OR: true suppresses the right expression\n\t\t\tif condition {","case 40: // guard OR: true suppresses the right expression\n\t\t\tif false {"),
    "omit-not":("condition = !condition","condition = true"),
    "false-literal":("case 36: // guard FALSE\n\t\t\tcondition = false","case 36: // guard FALSE\n\t\t\tcondition = true"),
    "omit-rhs-charge":("case 39: // guard AND: false suppresses the right expression\n\t\t\tif !condition {\n\t\t\t\tpc = int(op.B) - 1\n\t\t\t}", "case 39: // guard AND: false suppresses the right expression\n\t\t\tif !condition {\n\t\t\t\tpc = int(op.B) - 1\n\t\t\t} else { pc++ }"),
}
old,new=faults[sys.argv[1]]
assert s.count(old)==1
p.write_text(s.replace(old,new))

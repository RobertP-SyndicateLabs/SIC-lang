from pathlib import Path
template=Path("warm_policy.go.in").read_text()
for mode in ["go","sic"]:
    p=Path("warm-"+mode)
    p.mkdir(exist_ok=True)
    if mode=="go":
        core=Path("policy.go").read_text().split("\nfunc main() {")[0]
        core=core.replace('\n\t"fmt"','').replace('\n\t"os"','')
        (p/"core.go").write_text(core)
        src=template.replace("// SIC_IMPORT","").replace("// EVALUATE",'''got, denial := release(in)
        rendered := ""
        if denial == "" { rendered = got.String() + "\\n" }''').replace("// CHECK",'if denial != "" || rendered != want { log.Fatal(denial, rendered) }')
    else:
        src=template.replace('// SIC_IMPORT','"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"').replace("// EVALUATE",'''err := compiler.ExecuteCanonical(source, "warm-policy.sic", &output)
        rendered := output.String()''').replace("// CHECK",'if err != nil || rendered != want { log.Fatal(err, rendered) }')
    (p/"main.go").write_text(src)

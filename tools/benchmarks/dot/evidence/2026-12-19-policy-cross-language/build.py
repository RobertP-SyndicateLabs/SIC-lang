import ast
from pathlib import Path
import subprocess
import sys

here = Path(__file__).resolve().parent
repo, work = map(lambda p: Path(p).resolve(strict=True), sys.argv[1:3])
policy = here.parent / "2026-12-19-capacity-policy"
contract = here.parent / "2026-12-19-policy-contract"
prior = here.parent / "2026-12-19-prepared-compound-guard"

def replace(text, before, after):
    if text.count(before) != 1:
        raise RuntimeError(before)
    return text.replace(before, after)

def build(root, name, *sources):
    subprocess.run(["go", "build", "-buildvcs=false", "-o", str(work/name), *map(str, sources)], cwd=root, check=True)

def launchers():
    raw = (policy/"capacity.go.in").read_text()
    go = raw[raw.index("func numericTokensAreIntegers"):raw.index("func status")]
    go = replace(go, "func releaseScaled(raw []byte)", "func releaseScaled(raw []byte, rowLimit int)")
    go = replace(go, "for i := 1; i <= int(count); i++ {",
                 'for i := 1; i <= int(count); i++ {\nif i > rowLimit { return "", "row_work_budget" }')
    old = (here.parent/"2026-12-18-cumulative/policy.go").read_text()
    def function(text, name):
        begin = text.index("func "+name+"(")
        end = text.index("\n}",begin)+2
        return text[begin:end]
    gofile = work/"policy-go.go"
    gofile.write_text((here/"go-main.txt").read_text().replace("// BODY",go+"\n"+function(old,"itemInt")))
    build(repo,"go-policy",gofile)
    def py_functions(path, names):
        content = path.read_text()
        nodes = {n.name:n for n in ast.parse(content).body if isinstance(n,ast.FunctionDef)}
        return "\n\n".join(ast.get_source_segment(content,nodes[n]) for n in names)
    body = py_functions(policy/"run_capacity.py",("noninteger","parse","ints"))
    lane = py_functions(contract/"run.py",("python_lane",)).replace("h.parse","parse").replace("h.ints","ints")
    (work/"python-policy.py").write_text((here/"python-main.txt").read_text().replace("# BODY",body+"\n\n"+lane))

mode = sys.argv[3]
if mode == "hosts":
    launchers()
else:
    root = work/mode
    is_old = mode == "gate-h"
    ref = "391e294fb69601335d55c3451f3d49e74247a17c" if is_old else "c02f75d6785fccab969532898970410c3e84ea7d"
    tree = "650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3" if is_old else "4e404c6ad553909a694b075127226723a0975822"
    subprocess.run(["git","clone","-q","--no-checkout","--no-hardlinks",str(repo),str(root)],check=True)
    if is_old:
        subprocess.run(["git","fetch","-q","--no-tags","https://github.com/RobertP-SyndicateLabs/SIC-lang.git",ref],cwd=root,check=True)
    subprocess.run(["git","checkout","-q","--detach",ref],cwd=root,check=True)
    if subprocess.check_output(["git","rev-parse","HEAD^{tree}"],cwd=root,text=True).strip()!=tree:
        raise RuntimeError("unexpected source tree")
    if mode == "plan":
        subprocess.run([sys.executable,str(prior/"prepare.py"),str(root),"overlay"],check=True)
    helper = (here.parent/"2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt").read_text()
    begin = helper.index("func profilePrepared")
    end = helper.index("\ntype capacityProfileCancel",begin)
    helper = helper[begin:end].replace("func profilePrepared","func DotBenchmarkPrepared").replace("profileName","name")
    helper = helper.replace("out io.Writer)", "out io.Writer, name string)")
    (root/"compiler/dot_cross_language_prepared.go").write_text('''package compiler
import (
"context"
"fmt"
"io"
"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)
'''+helper)
    build(root,mode+"-cli","./cli")
    # Use existing independent test protocol for the full refusal corpus.
    subprocess.run([sys.executable,str(contract/"build.py"),str(root),str(work/mode)],check=True)
    launcher=(here/"sic-warm.txt").read_text()
    source=work/(mode+"-warm.go")
    source.write_text(launcher)
    build(root,mode+"-warm",source)

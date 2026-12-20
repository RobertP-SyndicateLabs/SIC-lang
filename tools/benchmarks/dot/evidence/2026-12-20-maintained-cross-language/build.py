from pathlib import Path
import subprocess
import sys

repo, work = map(lambda p: Path(p).resolve(strict=True), sys.argv[1:3])
here = Path(__file__).resolve().parent
legacy = here.parent / "2026-12-19-policy-cross-language"
pins = {
    "gate-h": ("391e294fb69601335d55c3451f3d49e74247a17c", "650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3"),
    "pre-stack": ("c13e01b887a53706740548e286a325a10effd6b1", "e1adadcf64c7ce27961d39ea75bf2ae5e56cdefc"),
    "candidate": ("ef70e8da56827e913befd8228362f090f64dc88d", "b212c327553c8b877734de411fd02b5c46175e29"),
}
def command(root, *args):
    subprocess.run(args, cwd=root, check=True)

def build(root, name, *sources):
    command(root, "go", "build", "-buildvcs=false", "-o", str(work/name), *map(str, sources))

command(repo, sys.executable, "-B", "-O", str(legacy/"build.py"), str(repo), str(work), "hosts")
for lane, (commit, tree) in pins.items():
    root = work/lane
    root.mkdir()
    actual = subprocess.check_output(["git", "rev-parse", f"{commit}^{{tree}}"], cwd=repo, text=True).strip()
    if actual != tree:
        raise RuntimeError((lane, commit, tree, actual))
    archive = subprocess.check_output(["git", "archive", commit], cwd=repo)
    subprocess.run(["tar", "-xf", "-", "-C", str(root)], input=archive, check=True)
    print(f"{lane.upper()} {commit} {tree}", flush=True)
    build(root, lane+"-cli", "./cli")
    if lane == "candidate":
        command(root, sys.executable, "-B", "-O",
                str(here.parent/"2026-12-19-policy-contract/build.py"), str(root), str(root))
    helper = (here.parent/"2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt").read_text()
    a=helper.index("func profilePrepared")
    b=helper.index("\ntype capacityProfileCancel",a)
    helper=helper[a:b].replace("func profilePrepared","func DotBenchmarkPrepared").replace("profileName","name")
    helper=helper.replace("out io.Writer)", "out io.Writer, name string)")
    if lane == "candidate":
        anchor="&canonicalExecutor{"
        if helper.count(anchor) != 1:
            raise RuntimeError("missing ownership anchor")
        helper=helper.replace(anchor, anchor+"ownsCheckedTree: true, ")
    (root/"compiler/dot_cross_language_prepared.go").write_text("""package compiler
import (
"context"
"fmt"
"io"
"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)
"""+helper)
    launch=work/(lane+"-warm.go")
    launch.write_bytes((legacy/"sic-warm.txt").read_bytes())
    build(root,lane+"-warm",launch)

for ext in ("go","c"):
    out=work/("checksum."+ext)
    out.write_bytes((here/("checksum."+ext+".txt")).read_bytes())
build(repo,"go-checksum",work/"checksum.go")
(work/"kernel.c").write_bytes((here/"kernel.c.txt").read_bytes())
command(repo,"gcc","-O3","-Wall","-Wextra","-o",str(work/"c-checksum"),str(work/"checksum.c"),str(work/"kernel.c"))

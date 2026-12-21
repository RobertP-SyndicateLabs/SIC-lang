from pathlib import Path
def cut(path,replacements):
 p=Path(path); s=p.read_text()
 for before,after in replacements:
  if s.count(before)!=1: raise RuntimeError((path,before,s.count(before)))
  s=s.replace(before,after)
 p.write_text(s)
cut('cli/main.go', [
 ('"strings"','"strings"\n"time"'),
 ('func main() {','func main() {\n start:=time.Now()\n defer func(){fmt.Fprintf(os.Stderr,"STAGE cli %d\\n",time.Since(start).Nanoseconds())}()'),
])
cut('compiler/runtime.go', [
 ('data, err := os.ReadFile(path)','start:=time.Now()\n data, err := os.ReadFile(path)\n dotStage("read",start)'),
 ('grammar, err := selectManuscriptGrammar(src, path)','start=time.Now()\n grammar, err := selectManuscriptGrammar(src, path)\n dotStage("grammar",start)'),
])
cut('compiler/canonical_cli_lifetime.go', [
 ('ctx, stop := signal.NotifyContext(', 'start:=time.Now()\n ctx, stop := signal.NotifyContext('),
 ('defer stop()', 'dotStage("signal-start",start)\n defer func(){start:=time.Now(); stop(); dotStage("signal-stop",start)}()'),
 ('// Only interruption','func dotStage(name string,start time.Time){fmt.Fprintf(os.Stderr,"STAGE %s %d\\n", name,time.Since(start).Nanoseconds())}\n\n// Only interruption'),
 ('"errors"','"errors"\n"fmt"'),
])
cut('compiler/canonical_bridge.go', [
 ('"context"','"context"\n"time"') if '"time"' not in Path('compiler/canonical_bridge.go').read_text() else ('"context"','"context"'),
 ('manuscript, err := canonical.Check(source, name)','start:= time.Now()\n manuscript, err := canonical.Check(source, name)\n dotStage("check",start)'),
 ('executor.invoke(\n\t\tmain,','start=time.Now()\n executor.invoke(\n\t\tmain,'),
 ('\n\treturn lifetime.err()\n}', '\n dotStage("invoke",start)\n return lifetime.err()\n}'),
])

from pathlib import Path
import subprocess,sys

here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
timed=sys.argv[2]=="timed"
subprocess.run([sys.executable,"-B","-O",str(here.parent/"2026-12-19-prepared-compound-guard/prepare.py"),str(root),"overlay"],check=True)
if not timed: sys.exit()
def patch(file,a,b):
    p=root/file
    s=p.read_text()
    if s.count(a)!=1: raise RuntimeError((file,a,s.count(a)))
    p.write_text(s.replace(a,b))
(root/"compiler/dot_policy_stages.go").write_bytes((here/"stages.go.txt").read_bytes())
(root/"compiler/dot_policy_stages_test.go").write_bytes((here/"detail_test.go.txt").read_bytes())
patch("compiler/runtime.go", "func runFileWithObservation(path string, observe bool) error {\n\tdata, err := os.ReadFile(path)",
      "func runFileWithObservation(path string, observe bool) error {\n startRead:=dotStarted()\n\tdata, err := os.ReadFile(path)\n dotStage(0,startRead)")
patch("compiler/runtime.go", "grammar, err := selectManuscriptGrammar(src, path)",
      "startSelect:=dotStarted()\n grammar, err := selectManuscriptGrammar(src, path)\n dotStage(1,startSelect)")
patch("compiler/canonical_bridge.go", "manuscript, err := canonical.Check(source, name)",
      "startCheck:=dotStarted()\n manuscript, err := canonical.Check(source, name)\n dotStage(2,startCheck)")
patch("compiler/canonical_bridge.go", '''executor.invoke(
		main,
		nil,
		main.Span,
	)

	return lifetime.err()''', '''startInvoke:=dotStarted()
    defer dotStage(3,startInvoke)
    executor.invoke(main,nil,main.Span)
    return lifetime.err()''')
patch("compiler/canonical_bridge.go", '''frame *canonicalFrame,
) canonicalResult {
	e.charge(canonicalInstructionCharge, instruction.Span)''', '''frame *canonicalFrame,
) canonicalResult {
    if dotDetail {
        line:=instruction.Span.Start.Line
        if line>0 && line<len(dotByLine) { defer dotElapsedLine(line,dotStarted()) }
    }
	e.charge(canonicalInstructionCharge, instruction.Span)''')
patch("cli/main.go", '"strings"', '"strings"\n"time"')
patch("cli/main.go", "func main() {", "var dotCLIEntered time.Time\n\nfunc main() {\n dotCLIEntered=time.Now()")
patch("cli/main.go", 'if err := run(filename); err != nil {', '''err := run(filename)
    if os.Getenv("SIC_POLICY_CLI_CLOCKS")=="1" {
        s:=compiler.DotStages
        fmt.Fprintf(os.Stderr,"DOT_CLOCKS %d %d %d %d %d\\n",time.Since(dotCLIEntered).Nanoseconds(),s[0],s[1],s[2],s[3])
    }
    if err != nil {''')

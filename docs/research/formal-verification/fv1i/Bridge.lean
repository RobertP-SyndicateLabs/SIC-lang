import Specs
open SIC.FV1f SIC.FV1i

def sf (x : Span) : String :=
  String.intercalate "," (List.map toString [x.start.offset,x.start.line,x.start.column,x.stop.offset,x.stop.line,x.stop.column])

def summary (o : Outcome (Option Int)) : List String :=
  match o with
  | .ok (some v) st => ["ok",toString v,toString st.steps,toString st.polls,"-"]
  | .ok none st => ["model-fuel-exhausted","",toString st.steps,toString st.polls,"-"]
  | .failed why st =>
    let (status,sp) := match why with
      | .hostCancelled => ("host-cancel","-")
      | .cancelled s => ("C1-R018",sf s)
      | .budget s => ("C1-R001-budget",sf s)
      | .ceiling s => ("C1-R001-ceiling",sf s)
      | .zeroDivisor s => ("C1-R010",sf s)
    [status,"",toString st.steps,toString st.polls,sp]

def main (args : List String) : IO Unit := do
  let [src,out] := args | throw (IO.userError "two paths required")
  let h ← IO.FS.Handle.mk out .write
  let mut n := 0
  for line in (← IO.FS.readFile src).splitOn "\n" do
    if line.isEmpty then continue
    let [id,a,b,bt,ct,st,v,steps,polls,sp] := line.splitOn "\t" | throw (IO.userError "row")
    let some i := id.toNat? | throw (IO.userError "id")
    let some (root,ret,stmt,expr,actualCode,es,rs) := specs[i]? | throw (IO.userError "spec")
    let some x := a.toInt? | throw (IO.userError "x")
    let some y := b.toInt? | throw (IO.userError "y")
    let some budget := bt.toNat? | throw (IO.userError "budget")
    let some cancelAt := ct.toNat? | throw (IO.userError "cutoff")
    let init : State := {budget,cancelAt}
    let source := sourceProgram sicCeiling 64 root ret stmt expr (x,y) init
    unless decide (actualCode = compile stmt ∧ es = expr.source ∧ rs = emitExpr expr) do
      throw (IO.userError "physical normalization mismatch")
    let numeric := recordProgram sicCeiling 64 root ret actualCode es rs (x,y) init
    unless decide (source = numeric) do throw (IO.userError ("modeled full trace mismatch " ++ line))
    unless summary numeric == [st,v,steps,polls,sp] do throw (IO.userError ("Go/Lean mismatch " ++ line ++ " actual " ++ toString (summary numeric)))
    h.putStrLn (String.intercalate "\t" ([id,a,b,bt,ct] ++ summary numeric))
    n := n+1
  IO.println s!"FV1I_MODELED_FULL_TRACE_AND_GO_SUMMARY_PASS {n}"

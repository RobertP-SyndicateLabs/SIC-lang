import Specs
open SIC.FV1f
def sf (x : Span) : String :=
  String.intercalate "," (List.map toString [x.start.offset,x.start.line,x.start.column,x.stop.offset,x.stop.line,x.stop.column])
def summary (o : Outcome Int) : List String :=
  match o with
  | .ok v st => ["ok",toString v,toString st.steps,toString st.polls,"-"]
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
    let some c := specs[i]? | throw (IO.userError "spec")
    let some x := a.toInt? | throw (IO.userError "x")
    let some y := b.toInt? | throw (IO.userError "y")
    let some budget := bt.toNat? | throw (IO.userError "budget")
    let some cancelAt := ct.toNat? | throw (IO.userError "cutoff")
    let init : State := {budget,cancelAt}
    let model := finish c.root (sourceCall sicCeiling x y c) init
    let numeric := finish c.root (recordCall sicCeiling x y c (emitExpr c.arg1) (emitExpr c.arg2) (emitExpr c.child) (emitExpr c.continuation)) init
    unless decide (model = numeric) do throw (IO.userError ("modeled full trace mismatch " ++ line))
    unless summary numeric == [st,v,steps,polls,sp] do throw (IO.userError ("Go/Lean mismatch " ++ line ++ " actual " ++ toString (summary numeric)))
    h.putStrLn (String.intercalate "\t" ([id,a,b,bt,ct] ++ summary numeric))
    n := n+1
  IO.println s!"FV1F_FULL_MODELED_TRACE_AND_GO_SUMMARY_PASS {n}"

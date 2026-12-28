import FV1d
import FV1bWire
namespace SIC.FV1c
open SIC.FV1a
open SIC.FV1b SIC.FV1d

def shapeRead : Nat → List String → Option (Shape × List String)
  | 0, _ | _, [] => none
  | fuel+1, t::ts => do
    if t = "n" then
      let (x,rest) ← shapeRead fuel ts
      pure (.neg x,rest)
    else if t = "+" || t = "-" || t = "*" then
      let o := if t = "+" then Op.plus else if t = "-" then Op.minus else Op.times
      let (x,rest) ← shapeRead fuel ts
      let (y,rest) ← shapeRead fuel rest
      pure (.bin o x y,rest)
    else
      let a ← parseAtom (bytes t)
      pure (.atom a,ts)

def recordRead (s : String) : Option Record := do
  let [k,r,a,b,i,so,sl,sc,eo,el,ec,v] := s.splitOn "," | none
  let k ← k.toNat?
  let r ← r.toNat?
  let a ← a.toNat?
  let b ← b.toNat?
  let i ← i.toNat?
  let p ← parseSpan [so,sl,sc,eo,el,ec]
  let v ← v.toInt?
  pure ⟨k,r,a,b,i,p,v⟩

def runBridge (admission runs out : String) : IO Unit := do
  let input ← IO.FS.readFile admission
  let mut works : Std.HashMap String (Work × List Record) := {}
  let mut count := 0
  let mut nrec := 0
  let mut neg := 0
  let mut astNeg := 0
  for line in input.splitOn "\n" do
    if line.isEmpty then continue
    let [id,h,shape,wire,recs] := line.splitOn "\t" | throw (IO.userError "wire row")
    let some src := unhex h.toList | throw (IO.userError "hex")
    let some (sh,[]) := shapeRead 32 (shape.splitOn ",") | throw (IO.userError "shape")
    let some w := parseWork wire | throw (IO.userError "AST")
    let some rs := (recs.splitOn "|").mapM recordRead | throw (IO.userError "record")
    require (certified sh src w rs) ("certificate: "++id)
    works := works.insert id (w,rs)
    count := count+1
    nrec := nrec+rs.length
    for ix in List.range rs.length do
      let some r := rs[ix]? | throw (IO.userError "index")
      for rr in [{r with kind := r.kind+1},{r with reserved := 1},{r with a := r.a+1},{r with b := r.b+1},{r with index := r.index+1},{r with value := r.value+1}] ++ ((stampVariants r.source).map fun s => {r with source := s}) do
        require (!certified sh src w (rs.set ix rr)) "record corruption accepted"
        neg := neg+1
    for v in forged w do
      if decide (v=w) then continue
      require (!certified sh src v rs) "AST corruption accepted"
      astNeg := astNeg+1
    require (!certified sh (src++[10]) w rs) "source mutation"
    require (!certified sh src w (rs++rs)) "extra records"
  IO.println s!"FV1C_CERTIFICATE_PASS sources={count} numeric_records={nrec} modified_records={neg} forged_AST={astNeg}"
  let runInput ← IO.FS.readFile runs
  let o ← IO.FS.Handle.mk out .write
  let mut n := 0
  for line in runInput.splitOn "\n" do
    if line.isEmpty then continue
    let [id,a,b,budget,poll,statusText,value,steps,polls] := line.splitOn "\t" | throw (IO.userError "run line")
    let some (w,rs) := works[id]? | throw (IO.userError "work")
    let some a' := a.toInt? | throw (IO.userError "a")
    let some b' := b.toInt? | throw (IO.userError "b")
    let some p := budget.toNat? | throw (IO.userError "budget")
    let some q := poll.toNat? | throw (IO.userError "poll")
    let initial : State := {budget := p, cancelAt := q}
    let actual := recordInvoke sicCeiling a' b' w rs initial
    let model := run sicCeiling a' b' w p q
    require (decide (actual = model)) ("full outcome/trace mismatch: "++id)
    let expected := match actual with
      | .ok v st => ["ok",toString v,toString st.steps,toString st.polls]
      | .failed r st => [SIC.FV1b.status r,"",toString st.steps,toString st.polls]
    require (expected == [statusText,value,steps,polls]) ("go/model mismatch: "++line)
    o.putStrLn (String.intercalate "\t" ([id,a,b,budget,poll]++expected))
    n := n+1
  IO.println s!"FV1D_FULL_MODEL_TRACE_AND_GO_SUMMARY_PASS rows={n}"
end SIC.FV1c
def main (args : List String) : IO Unit :=
  match args with
  | [a,b,c] => SIC.FV1c.runBridge a b c
  | _ => throw (IO.userError "three paths required")

import FV1bSource
namespace SIC.FV1b
open SIC.FV1a

def hexNibble (c : Char) : Option Nat :=
  if '0' ≤ c && c ≤ '9' then some (c.toNat-'0'.toNat)
  else if 'a' ≤ c && c ≤ 'f' then some (c.toNat-'a'.toNat+10)
  else none

def unhex : List Char → Option (List UInt8)
  | [] => some []
  | c::d::tail => do
      let a ← hexNibble c
      let b ← hexNibble d
      let rest ← unhex tail
      pure (UInt8.ofNat (16*a+b)::rest)
  | _ => none

def parseSpan : List String → Option Span
  | [a,b,c,d,e,f] => do
      let x ← a.toNat?
      let y ← b.toNat?
      let z ← c.toNat?
      let u ← d.toNat?
      let v ← e.toNat?
      let w ← f.toNat?
      pure (span x y z u v w)
  | _ => none

def parseNode : Nat → List String → Option (Expr × List String)
  | 0, _ | _, [] => none
  | fuel+1, head::tail => do
      let fields := head.splitOn ","
      if fields.length != 8 then none else do
      let s ← parseSpan (fields.tail.take 6)
      let v ← fields[7]?
      match fields.head? with
      | some "r" =>
        if v == "capacity" then pure (.ref s .capacity,tail)
        else if v == "demand" then pure (.ref s .demand,tail)
        else none
      | some "i" => do
          let n ← v.toNat?
          pure (.literal s n,tail)
      | some "n" => do
          if v != "-" then none else do
          let (x,rest) ← parseNode fuel tail
          pure (.neg s x,rest)
      | some "b" => do
          let o ← if v == "+" then some Binary.add else if v == "-" then some Binary.sub else if v == "*" then some Binary.mul else none
          let (l,rest) ← parseNode fuel tail
          let (r,rest) ← parseNode fuel rest
          pure (.binary s o l r,rest)
      | _ => none

def parseWork (wire : String) : Option Work :=
  match wire.splitOn "|" with
  | w::b::nodes => do
    let work ← parseSpan (w.splitOn ",")
    let bestow ← parseSpan (b.splitOn ",")
    let (body,rest) ← parseNode 16 nodes
    if rest.isEmpty then some ⟨work,bestow,body⟩ else none
  | _ => none

def spanText (s : Span) : String := String.intercalate "," [toString s.start.offset,toString s.start.line,toString s.start.column,toString s.stop.offset,toString s.stop.line,toString s.stop.column]

def stampVariants (s : Span) : List Span :=
  [{s with start := {s.start with offset := s.start.offset+1}},
   {s with start := {s.start with line := s.start.line+1}},
   {s with start := {s.start with column := s.start.column+1}},
   {s with stop := {s.stop with offset := s.stop.offset+1}},
   {s with stop := {s.stop with line := s.stop.line+1}},
   {s with stop := {s.stop with column := s.stop.column+1}}]

def otherOp : Binary → Binary
  | .add => .sub | .sub => .mul | .mul => .add

def corruptions : Expr → List Expr
  | .literal s n => (.literal s (n+1)) :: ((stampVariants s).map fun t => .literal t n)
  | .ref s p => (.ref s (match p with | .capacity => .demand | .demand => .capacity)) :: ((stampVariants s).map fun t => .ref t p)
  | .neg s x => [x] ++ ((stampVariants s).map fun t => .neg t x) ++ ((corruptions x).map fun y => .neg s y)
  | .binary s o l r => [.binary s (otherOp o) l r, .binary s o r l, l, r] ++
      ((stampVariants s).map fun t => .binary t o l r) ++
      ((corruptions l).map fun x => .binary s o x r) ++ ((corruptions r).map fun x => .binary s o l x)

def forged (w : Work) : List Work :=
  ((stampVariants w.source).map fun s => {w with source := s}) ++
  ((stampVariants w.bestow).map fun s => {w with bestow := s}) ++
  ((corruptions w.body).map fun body => {w with body})

def status (r : Refusal) : String :=
  match r with
  | .hostCancelled => "host-cancel"
  | .cancelled s => "C1-R018@" ++ spanText s
  | .budget s => "C1-R001-budget@" ++ spanText s
  | .ceiling s => "C1-R001-ceiling@" ++ spanText s

def modelRow (w : Work) (a b : Int) (budget atPoll : Nat) : List String :=
  match run sicCeiling a b w budget atPoll with
  | .ok v st => ["ok",toString v,toString st.steps,toString st.polls]
  | .failed r st => [status r,"",toString st.steps,toString st.polls]

def require (b : Bool) (msg : String) : IO Unit :=
  if b then pure () else throw (IO.userError msg)

def bridge (admission runFile admissionOut runOut : String) : IO Unit := do
  let input ← IO.FS.readFile admission
  let o ← IO.FS.Handle.mk admissionOut .write
  let ro ← IO.FS.Handle.mk runOut .write
  let mut works : Std.HashMap String Work := {}
  let mut rows := 0
  let mut admitted := 0
  let mut forgedCount := 0
  let mut rejectedOutside := 0
  let mut projectedOutside := 0
  for line in input.splitOn "\n" do
    if line.isEmpty then continue
    let [id,hex,status,wire,want] := line.splitOn "\t" | throw (IO.userError "bad admission row")
    let some src := unhex hex.toList | throw (IO.userError "bad hex")
    let w := parseWork wire
    let sh := decode src
    let accepted := match w with | some w => certify src w | none => false
    let expected := want == "true"
    require (sh.isSome == expected) ("source grammar mismatch: "++id)
    require (accepted == expected) ("structured certificate mismatch: "++id)
    if expected then
      require (status == "projected") ("Go not projected: "++id)
      let some work := w | throw (IO.userError "missing AST")
      works := works.insert id work
      admitted := admitted+1
      for v in forged work do
        if decide (v=work) then continue
        require (!certify src v) ("forged accepted: "++id)
        forgedCount := forgedCount+1
    else
      rejectedOutside := rejectedOutside+1
      if status == "projected" then projectedOutside := projectedOutside+1
    o.putStrLn (String.intercalate "\t" [id,toString sh.isSome,toString accepted,status])
    rows := rows+1
  IO.println s!"FV1B_BRIDGE_PASS source_rows={rows} admitted={admitted} outside={rejectedOutside} projected_outside={projectedOutside} forged_AST_rejected={forgedCount}"
  let runInput ← IO.FS.readFile runFile
  let mut runCount := 0
  let mut mismatch := 0
  for line in runInput.splitOn "\n" do
    if line.isEmpty then continue
    let [id,a,b,budget,atPoll,status,value,steps,polls] := line.splitOn "\t" | throw (IO.userError "bad run row")
    let some w := works[id]? | throw (IO.userError "run for unadmitted source")
    let some x := a.toInt? | throw (IO.userError "bad a")
    let some y := b.toInt? | throw (IO.userError "bad b")
    let some p := budget.toNat? | throw (IO.userError "bad budget")
    let some q := atPoll.toNat? | throw (IO.userError "bad atPoll")
    let modeled := modelRow w x y p q
    let got := [status,value,steps,polls]
    if modeled != got then mismatch := mismatch+1
    ro.putStrLn (String.intercalate "\t" ([id,a,b,budget,atPoll]++modeled))
    runCount := runCount+1
  IO.println s!"FV1B_EXECUTION_SUMMARY rows={runCount} mismatch={mismatch}"
  require (mismatch == 0) "model/implementation execution summary differs"

end SIC.FV1b
def main (args : List String) : IO Unit :=
  match args with
  | [a,b,c,d] => SIC.FV1b.bridge a b c d
  | _ => throw (IO.userError "expected four path arguments")

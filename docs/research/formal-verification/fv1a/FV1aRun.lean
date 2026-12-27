import FV1a
open SIC.FV1a

def posStr (p : Position) := s!"{p.offset},{p.line},{p.column}"
def spanStr (s : Span) := posStr s.start ++ "-" ++ posStr s.stop
def spanOptStr : Option Span → String
  | none => "_"
  | some s => spanStr s
def refusalStr : Refusal → String
  | .hostCancelled => "host-cancel"
  | .cancelled s => "C1-R018@" ++ spanStr s
  | .budget s => "C1-R001-budget@" ++ spanStr s
  | .ceiling s => "C1-R001-ceiling@" ++ spanStr s

def eventStr : Event → String
  | .poll s => "P@" ++ spanOptStr s
  | .charge s => "C@" ++ spanStr s
  | .math s v => "M@" ++ spanStr s ++ "=" ++ toString v
  | .returned s v => "R@" ++ spanStr s ++ "=" ++ toString v
  | .captured s v => "H@" ++ spanStr s ++ "=" ++ toString v
  | .refused r => "F@" ++ refusalStr r

def cases : List (String × Int × Int) :=
  let m := sicCeiling-1
  [("firstlight",120,85),("reserve-counterexample",120,115),("zero",0,0),
   ("negative",-5,9),("positive-promote",9223372036854775807,-1),
   ("negative-promote",-9223372036854775808,1),
   ("wide-positive-boundary",m,0),("wide-negative-boundary",-m,0),
   ("wide-positive-refusal",m,-1),("wide-negative-refusal",-m,1),
   ("wide-intermediate-demotion",m,m),("wide-opposite-sign",m,-m)]

def row (label : String) (budget cancelAt : Nat) (o : Outcome Int) : String :=
  let (result, status, s) := match o with
    | .ok v st => (toString v,"ok",st)
    | .failed r st => ("",refusalStr r,st)
  String.intercalate "\t" [label,toString budget,toString cancelAt,status,result,toString s.steps,toString s.polls,String.intercalate ";" (s.trace.map eventStr)]

def main : IO Unit := do
  for (label,a,b) in cases do
    for budget in List.range 7 do
      for cancelAt in List.range 12 do
        IO.println (row label budget cancelAt (run sicCeiling a b calibrate budget cancelAt))

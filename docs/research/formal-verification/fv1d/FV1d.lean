import FV1c
namespace SIC.FV1d
open SIC.FV1a SIC.FV1c

-- Exact certified instruction interpreter, not a decoder for arbitrary records.
def checkedPush (cap : Int) (s : Span) (v : Int) (xs : List Int) : Run (List Int) :=
  bindRun (checked cap s v) fun z => pureRun (z::xs)

def recordStep (cap a b : Int) (r : OpRecord) (xs : List Int) : Run (List Int) :=
  match r.kind, xs with
  | 1, _ => bindRun (charge r.source) fun _ => pureRun xs
  | 2, _ | 3, _ => bindRun (poll (some r.source)) fun _ => pureRun xs
  | 4, _ => checkedPush cap r.source r.value xs
  | 5, _ => pureRun ((if r.a = 0 then a else b)::xs)
  | 14, x::rest => checkedPush cap r.source (-x) rest
  | 15, y::x::rest => checkedPush cap r.source (x+y) rest
  | 16, y::x::rest => checkedPush cap r.source (x-y) rest
  | 17, y::x::rest => checkedPush cap r.source (x*y) rest
  | 13, x::rest => bindRun (poll (some r.source)) fun _ =>
      bindRun (emit (.returned r.source x)) fun _ => pureRun (x::rest)
  | _, _ => refuse (.ceiling r.source) -- unreachable in certified stream

def runRecords (cap a b : Int) (rs : List OpRecord) (xs : List Int) : Run (List Int) :=
  match rs with
  | [] => pureRun xs
  | r::rest => bindRun (recordStep cap a b r xs) fun ys => runRecords cap a b rest ys

theorem bindAssoc (r : Run α) (f : α → Run β) (g : β → Run γ) :
    bindRun (bindRun r f) g = bindRun r (fun x => bindRun (f x) g) := by
  funext s
  unfold bindRun
  cases r s <;> rfl

theorem bindPure (a : α) (f : α → Run β) : bindRun (pureRun a) f = f a := rfl

theorem bindRight (r : Run α) : bindRun r pureRun = r := by
  funext s
  unfold bindRun pureRun
  cases r s <;> rfl

theorem recordsAppend (cap a b : Int) (rs ts : List OpRecord) (xs : List Int) :
    runRecords cap a b (rs ++ ts) xs =
      bindRun (runRecords cap a b rs xs) (runRecords cap a b ts) := by
  induction rs generalizing xs with
  | nil => rfl
  | cons r rs ih =>
    simp only [List.cons_append, runRecords, bindAssoc]
    simp only [ih]

theorem expressionGoverned (cap a b : Int) (e : Expr) (xs : List Int) :
    runRecords cap a b (emitExpr e) xs =
      bindRun (eval cap a b e) (fun v => pureRun (v::xs)) := by
  induction e generalizing xs with
  | literal s n => simp [emitExpr, runRecords, recordStep, simple, eval, checkedPush, bindAssoc, bindPure, bindRight]
  | ref s p => cases p <;> simp [emitExpr, runRecords, recordStep, simple, eval, bindAssoc, bindPure, bindRight]
  | neg s x ih =>
    simp only [emitExpr, recordsAppend, ih, runRecords, recordStep, simple, eval, checkedPush, bindAssoc, bindPure, bindRight]
  | binary s o x y ihx ihy =>
    cases o <;> simp only [emitExpr, recordsAppend, ihx, ihy, runRecords, recordStep, simple, opcode, eval, applyBinary, checkedPush, bindAssoc, bindPure, bindRight]

def recordInvoke (cap a b : Int) (w : Work) (rs : List Record) : Run Int :=
  bindRun (poll none) fun _ =>
  bindRun (charge w.source) fun _ =>
  bindRun (runRecords cap a b (erase rs) []) fun xs =>
    match xs with
    | [v] => bindRun (poll (some w.source)) fun _ =>
        bindRun (emit (.captured w.source v)) fun _ => pureRun v
    | _ => refuse (.ceiling w.source)

theorem certifiedGoverned (cap a b : Int) (x : Shape) (src : List UInt8) (w : Work) (rs : List Record)
    (h : certified x src w rs = true) :
    recordInvoke cap a b w rs = invoke cap a b w := by
  rw [(certificate_sound x src w rs h).2.2]
  simp only [recordInvoke, erase_number, emitWork, recordsAppend, expressionGoverned, runRecords, recordStep, simple, invoke, bindAssoc, bindPure, bindRight]

#print axioms bindAssoc
#print axioms bindPure
#print axioms bindRight
#print axioms recordsAppend
#print axioms expressionGoverned
#print axioms certifiedGoverned
end SIC.FV1d

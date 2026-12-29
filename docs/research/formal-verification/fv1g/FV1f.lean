import Std.Tactic
import Init.Data.BitVec.Lemmas

/-! FV.1a: independently defined, typed, effect-free INTEGER AST witness.
    No parsing, CHECK, arbitrary source, or Runic implementation theorem.
    An invocation assumes two admitted ordinary INTEGER parameters, a fresh
    frame without observation metadata, and a deterministic lifetime schedule.
    Every successful charge first observes lifetime, including exhausted budget.
-/
namespace SIC.FV1f

structure Position where
  offset : Nat
  line : Nat
  column : Nat
  deriving Repr, DecidableEq
structure Span where
  start : Position
  stop : Position
  deriving Repr, DecidableEq

def span (so sl sc eo el ec : Nat) : Span := ⟨⟨so,sl,sc⟩,⟨eo,el,ec⟩⟩

-- INTEGER is bounded by absolute magnitude, not by two's complement width.
def sicCeiling : Int := Int.ofNat (2 ^ 65536 : Nat)
def inDomain (cap x : Int) : Prop := -cap < x ∧ x < cap
instance (cap x : Int) : Decidable (inDomain cap x) :=
  inferInstanceAs (Decidable (-cap < x ∧ x < cap))

inductive Param where | capacity | demand
  deriving Repr, DecidableEq
inductive Binary where | add | sub | mul | quo | rem
  deriving Repr, DecidableEq
inductive Expr where
  | literal (source : Span) (value : Nat)
  | ref (source : Span) (parameter : Param)
  | neg (source : Span) (child : Expr)
  | binary (source : Span) (op : Binary) (left right : Expr)
  deriving Repr

def Expr.source : Expr → Span
  | .literal s _ | .ref s _ | .neg s _ | .binary s _ _ _ => s

def Expr.cost : Expr → Nat
  | .literal .. | .ref .. => 1
  | .neg _ x => 1 + x.cost
  | .binary _ _ x y => 1 + x.cost + y.cost

structure Work where
  source : Span
  bestow : Span
  body : Expr

inductive Refusal where
  | hostCancelled
  | cancelled (s : Span)
  | budget (s : Span)
  | ceiling (s : Span)
  | zeroDivisor (s : Span)
  deriving Repr, DecidableEq

-- Polls are attempts including the failing one; charges are committed costs.
-- A pre- or post-expression publication check in this effect-free subset
-- reduces to an uncharged lifetime poll. Raw host poll has no source span.
inductive Event where
  | poll (s : Option Span)
  | charge (s : Span)
  | math (s : Span) (value : Int)
  | returned (s : Span) (value : Int)
  | captured (s : Span) (value : Int)
  | refused (r : Refusal)
  deriving Repr, DecidableEq

structure State where
  budget : Nat
  cancelAt : Nat
  steps : Nat := 0
  polls : Nat := 0
  trace : List Event := []
  deriving Repr, DecidableEq

inductive Outcome (α : Type) where
  | ok (value : α) (state : State)
  | failed (why : Refusal) (state : State)
  deriving Repr, DecidableEq

def Run (α : Type) : Type := State → Outcome α
def pureRun (a : α) : Run α := fun s => .ok a s
def bindRun (r : Run α) (k : α → Run β) : Run β := fun s =>
  match r s with
  | .ok a t => k a t
  | .failed why t => .failed why t

instance : Monad Run where
  pure := pureRun
  bind := bindRun

def emit (e : Event) : Run Unit := fun s => .ok () {s with trace := s.trace ++ [e]}
def refuse (r : Refusal) : Run α := fun s => .failed r {s with trace := s.trace ++ [.refused r]}
def poll (source : Option Span) : Run Unit := fun s =>
  let t := {s with polls := s.polls + 1, trace := s.trace ++ [.poll source]}
  if t.cancelAt > 0 ∧ t.cancelAt ≤ t.polls then
    refuse (match source with | none => .hostCancelled | some x => .cancelled x) t
  else .ok () t

def commitCharge (source : Span) : Run Unit := fun s =>
  if s.steps < s.budget then .ok () {s with steps := s.steps + 1, trace := s.trace ++ [.charge source]}
  else refuse (.budget source) s

def charge (source : Span) : Run Unit :=
  bindRun (poll (some source)) fun _ => commitCharge source

def checked (cap : Int) (source : Span) (z : Int) : Run Int := fun s =>
  if inDomain cap z then .ok z {s with trace := s.trace ++ [.math source z]}
  else refuse (.ceiling source) s

def applyBinary (b : Binary) (x y : Int) : Int :=
  match b with | .add => x+y | .sub => x-y | .mul => x*y | .quo => Int.tdiv x y | .rem => Int.tmod x y

def checkedBinary (cap : Int) (sp : Span) (op : Binary) (x y : Int) : Run Int :=
  if (op = .quo ∨ op = .rem) ∧ y = 0 then refuse (.zeroDivisor sp)
  else checked cap sp (applyBinary op x y)

-- Left child precedes right child. Check every evaluated intermediate.
def eval (cap a b : Int) : Expr → Run Int
  | .literal s v => bindRun (charge s) fun _ => checked cap s v
  | .ref s r => bindRun (charge s) fun _ =>
      pureRun (match r with | .capacity => a | .demand => b)
  | .neg s x => bindRun (charge s) fun _ =>
      bindRun (eval cap a b x) fun v => checked cap s (-v)
  | .binary s op x y =>
      bindRun (charge s) fun _ =>
      bindRun (eval cap a b x) fun l =>
      bindRun (eval cap a b y) fun r =>
      checkedBinary cap s op l r

def invoke (cap a b : Int) (work : Work) : Run Int :=
  bindRun (poll none) fun _ =>
  bindRun (charge work.source) fun _ =>
  bindRun (charge work.bestow) fun _ =>
  bindRun (poll (some work.bestow)) fun _ =>
  -- Root expression consequence admission, independent of expression charge.
  bindRun (poll (some work.body.source)) fun _ =>
  bindRun (eval cap a b work.body) fun v =>
  bindRun (poll (some work.bestow)) fun _ =>
  bindRun (emit (.returned work.bestow v)) fun _ =>
  bindRun (poll (some work.source)) fun _ =>
  bindRun (emit (.captured work.source v)) fun _ =>
  pureRun v

def run (cap a b : Int) (w : Work) (budget cancelAt : Nat) : Outcome Int :=
  invoke cap a b w { budget, cancelAt }


structure OpRecord where
  kind : Nat
  a : Nat
  source : Span
  value : Int
  deriving Repr, DecidableEq

def simple (k : Nat) (s : Span) : OpRecord := ⟨k,0,s,0⟩
def opcode : Binary → Nat
  | .add => 15 | .sub => 16 | .mul => 17 | .quo => 28 | .rem => 29

def emitExpr : Expr → List OpRecord
  | .literal s n => [simple 1 s, ⟨4,0,s,Int.ofNat n⟩]
  | .ref s p => [simple 1 s, ⟨5, (match p with | .capacity => 0 | .demand => 1),s,0⟩]
  | .neg s x => [simple 1 s] ++ emitExpr x ++ [simple 14 s]
  | .binary s o l r => [simple 1 s] ++ emitExpr l ++ emitExpr r ++ [simple (opcode o) s]


def checkedPush (cap : Int) (s : Span) (v : Int) (xs : List Int) : Run (List Int) :=
  bindRun (checked cap s v) fun z => pureRun (z::xs)

def checkedBinaryPush (cap : Int) (sp : Span) (op : Binary) (x y : Int) (xs : List Int) : Run (List Int) :=
  bindRun (checkedBinary cap sp op x y) fun z => pureRun (z::xs)

def recordStep (cap a b : Int) (r : OpRecord) (xs : List Int) : Run (List Int) :=
  match r.kind, xs with
  | 1, _ => bindRun (charge r.source) fun _ => pureRun xs
  | 2, _ | 3, _ => bindRun (poll (some r.source)) fun _ => pureRun xs
  | 4, _ => checkedPush cap r.source r.value xs
  | 5, _ => pureRun ((if r.a = 0 then a else b)::xs)
  | 14, x::rest => checkedPush cap r.source (-x) rest
  | 15, y::x::rest => checkedBinaryPush cap r.source .add x y rest
  | 16, y::x::rest => checkedBinaryPush cap r.source .sub x y rest
  | 17, y::x::rest => checkedBinaryPush cap r.source .mul x y rest
  | 28, y::x::rest => checkedBinaryPush cap r.source .quo x y rest
  | 29, y::x::rest => checkedBinaryPush cap r.source .rem x y rest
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
    cases o <;> simp only [emitExpr, recordsAppend, ihx, ihy, runRecords, recordStep, simple, opcode, eval, checkedBinaryPush, bindAssoc, bindPure, bindRight]


-- A nonrecursive two-argument invocation, fresh child frame, one capture,
-- and caller continuation. The child has only BESTOW. No mutation or aliasing.
structure Composition where
  root : Span
  call : Span
  childReturn : Span
  parentReturn : Span
  arg1 : Expr
  arg2 : Expr
  child : Expr
  continuation : Expr

def sourceExpr (cap a b : Int) (e : Expr) : Run Int :=
  bindRun (poll (some e.source)) fun _ => eval cap a b e

def sourceReturn (cap a b : Int) (s : Span) (e : Expr) : Run Int :=
  bindRun (charge s) fun _ =>
  bindRun (poll (some s)) fun _ =>
  bindRun (sourceExpr cap a b e) fun v =>
  bindRun (poll (some s)) fun _ =>
  bindRun (emit (.returned s v)) fun _ => pureRun v

def sourceCall (cap a b : Int) (c : Composition) : Run Int :=
  bindRun (charge c.call) fun _ =>
  bindRun (sourceExpr cap a b c.arg1) fun x =>
  bindRun (sourceExpr cap a b c.arg2) fun y =>
  bindRun (charge c.call) fun _ =>
  bindRun (sourceReturn cap x y c.childReturn c.child) fun v =>
  bindRun (poll (some c.call)) fun _ =>
  bindRun (emit (.captured c.call v)) fun _ =>
  sourceReturn cap a v c.parentReturn c.continuation

-- Independent record execution uses a fresh operand stack for each expression.
-- Slots 0,1 are abstracted to the two admitted parameters; the parent
-- continuation's actual capture slot is normalized from slot 2 to slot 1.
def recordExpr (cap a b : Int) (sp : Span) (rs : List OpRecord) : Run Int :=
  bindRun (poll (some sp)) fun _ =>
  bindRun (runRecords cap a b rs []) fun xs =>
  match xs with
  | [v] => pureRun v
  | _ => refuse (.ceiling sp)

def recordReturn (cap a b : Int) (s sp : Span) (rs : List OpRecord) : Run Int :=
  bindRun (charge s) fun _ =>
  bindRun (poll (some s)) fun _ =>
  bindRun (recordExpr cap a b sp rs) fun v =>
  bindRun (poll (some s)) fun _ =>
  bindRun (emit (.returned s v)) fun _ => pureRun v

-- The protocol records 30-35 are represented by their exact admitted
-- ordering, not by a general decoder. Actual numeric descriptors checked
-- independently by the empirical bridge before this normalized model.
def recordCall (cap a b : Int) (c : Composition)
    (r1 r2 rc rp : List OpRecord) : Run Int :=
  bindRun (charge c.call) fun _ =>
  bindRun (recordExpr cap a b c.arg1.source r1) fun x =>
  bindRun (recordExpr cap a b c.arg2.source r2) fun y =>
  bindRun (charge c.call) fun _ =>
  bindRun (recordReturn cap x y c.childReturn c.child.source rc) fun v =>
  bindRun (poll (some c.call)) fun _ =>
  bindRun (emit (.captured c.call v)) fun _ =>
  recordReturn cap a v c.parentReturn c.continuation.source rp

theorem expression_segment (cap a b : Int) (e : Expr) :
    recordExpr cap a b e.source (emitExpr e) = sourceExpr cap a b e := by
  simp [recordExpr, sourceExpr, expressionGoverned, bindAssoc, bindPure, bindRight]

theorem return_segment (cap a b : Int) (s : Span) (e : Expr) :
    recordReturn cap a b s e.source (emitExpr e) = sourceReturn cap a b s e := by
  simp only [recordReturn, sourceReturn, expression_segment]

theorem composition_correspondence (cap a b : Int) (c : Composition) :
    recordCall cap a b c (emitExpr c.arg1) (emitExpr c.arg2)
      (emitExpr c.child) (emitExpr c.continuation) = sourceCall cap a b c := by
  simp only [recordCall, sourceCall, expression_segment, return_segment]

def finish (root : Span) (r : Run Int) : Run Int :=
  bindRun (poll none) fun _ =>
  bindRun (charge root) fun _ =>
  bindRun r fun v =>
  bindRun (poll (some root)) fun _ =>
  bindRun (emit (.captured root v)) fun _ => pureRun v

theorem invocation_correspondence (cap a b : Int) (c : Composition) :
    finish c.root (recordCall cap a b c (emitExpr c.arg1) (emitExpr c.arg2)
       (emitExpr c.child) (emitExpr c.continuation)) =
    finish c.root (sourceCall cap a b c) := by rw [composition_correspondence]

theorem failed_child_no_continuation (r : Run Int) (k : Int → Run Int)
    (s t : State) (why : Refusal) (h : r s = .failed why t) :
    bindRun r k s = .failed why t := by simp [bindRun,h]

theorem failed_post_no_capture (s t : State) (why : Refusal) (sp : Span) (v : Int)
    (h : poll (some sp) s = .failed why t) :
    bindRun (poll (some sp)) (fun _ => emit (.captured sp v)) s = .failed why t := by
  simp [bindRun,h]

#print axioms expression_segment
#print axioms return_segment
#print axioms composition_correspondence
#print axioms invocation_correspondence
#print axioms failed_child_no_continuation
#print axioms failed_post_no_capture

#print axioms expressionGoverned

theorem quotient_magnitude (a b : Int) :
    (a.tdiv b).natAbs = a.natAbs / b.natAbs := Int.natAbs_tdiv a b

theorem quotient_sign (a b : Int) (h : b ≠ 0) :
    Int.sign (a.tdiv b) =
      if a.natAbs < b.natAbs then 0 else Int.sign a * Int.sign b :=
  Int.sign_tdiv a b

theorem remainder_signed (a b : Int) :
    Int.sign (a.tmod b) = if b ∣ a then 0 else Int.sign a := Int.sign_tmod a b

theorem exact_decomposition (a b : Int) :
    a.tdiv b * b + a.tmod b = a := Int.tdiv_mul_add_tmod a b

theorem remainder_magnitude (a b : Int) (h : b ≠ 0) :
    (a.tmod b).natAbs < b.natAbs := by
  rw [Int.natAbs_tmod]
  apply Nat.mod_lt
  omega

theorem quotient_in_domain (cap a b : Int) (h : inDomain cap a) :
    inDomain cap (a.tdiv b) := by
  unfold inDomain at *
  have hh := Int.natAbs_tdiv_le_natAbs a b
  omega

theorem remainder_in_domain (cap a b : Int) (h : inDomain cap a) :
    inDomain cap (a.tmod b) := by
  unfold inDomain at *
  have hh : (a.tmod b).natAbs ≤ a.natAbs := by
    rw [Int.natAbs_tmod]
    exact Nat.mod_le _ _
  omega

theorem zero_quotient_refusal (cap x : Int) (sp : Span) (s : State) :
    checkedBinary cap sp .quo x 0 s =
    .failed (.zeroDivisor sp) {s with trace := s.trace ++ [.refused (.zeroDivisor sp)]} := by
  simp [checkedBinary, refuse]

theorem zero_remainder_refusal (cap x : Int) (sp : Span) (s : State) :
    checkedBinary cap sp .rem x 0 s =
    .failed (.zeroDivisor sp) {s with trace := s.trace ++ [.refused (.zeroDivisor sp)]} := by
  simp [checkedBinary, refuse]

theorem failed_intermediate_no_arithmetic (cap v : Int) (sp : Span)
    (s : State) (h : ¬ inDomain cap v) (k : Int → Run Int) :
    bindRun (checked cap sp v) k s =
    .failed (.ceiling sp) {s with trace := s.trace ++ [.refused (.ceiling sp)]} := by
  simp [bindRun, checked, h, refuse]

#print axioms quotient_magnitude
#print axioms quotient_sign
#print axioms remainder_signed
#print axioms exact_decomposition
#print axioms remainder_magnitude
#print axioms quotient_in_domain
#print axioms remainder_in_domain
#print axioms zero_quotient_refusal
#print axioms zero_remainder_refusal
#print axioms failed_intermediate_no_arithmetic
end SIC.FV1f

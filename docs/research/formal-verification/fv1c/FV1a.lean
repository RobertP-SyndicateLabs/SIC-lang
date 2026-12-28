import Std.Tactic
import Init.Data.BitVec.Lemmas

/-! FV.1a: independently defined, typed, effect-free INTEGER AST witness.
    No parsing, CHECK, arbitrary source, or Runic implementation theorem.
    An invocation assumes two admitted ordinary INTEGER parameters, a fresh
    frame without observation metadata, and a deterministic lifetime schedule.
    Every successful charge first observes lifetime, including exhausted budget.
-/
namespace SIC.FV1a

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
inductive Binary where | add | sub | mul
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
  match b with | .add => x+y | .sub => x-y | .mul => x*y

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
      checked cap s (applyBinary op l r)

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

-- Exact source spans independently compared to the pinned checked AST.
def workSpan := span 86 7 1 236 14 12
def returnSpan := span 199 12 5 223 12 29
def exprSpan := span 206 12 12 223 12 29
def capacitySpan := span 206 12 12 214 12 20
def demandSpan := span 217 12 23 223 12 29
def calibrate : Work :=
  ⟨workSpan, returnSpan,
   .binary exprSpan .sub (.ref capacitySpan .capacity) (.ref demandSpan .demand)⟩

def preArithmeticTrace : List Event :=
  [.poll none, .poll (some workSpan), .charge workSpan,
   .poll (some returnSpan), .charge returnSpan, .poll (some returnSpan),
   .poll (some exprSpan), .poll (some exprSpan), .charge exprSpan, .poll (some capacitySpan), .charge capacitySpan,
   .poll (some demandSpan), .charge demandSpan]

def successTrace (v : Int) : List Event := preArithmeticTrace ++
  [.math exprSpan v, .poll (some returnSpan), .returned returnSpan v,
   .poll (some workSpan), .captured workSpan v]

-- General statements about the typed operations, not a source proof.
theorem check_exact (cap v : Int) (sp : Span) (s : State) (h : inDomain cap v) :
    checked cap sp v s = .ok v {s with trace := s.trace ++ [.math sp v]} := by
  simp [checked,h]

theorem check_ceiling (cap v : Int) (sp : Span) (s : State) (h : ¬ inDomain cap v) :
    checked cap sp v s = .failed (.ceiling sp) {s with trace := s.trace ++ [.refused (.ceiling sp)]} := by
  simp [checked,h,refuse]

theorem cancelled_charge_precedes_budget (sp : Span) (s : State)
    (hc : s.cancelAt > 0 ∧ s.cancelAt ≤ s.polls+1) :
    charge sp s = .failed (.cancelled sp)
      {s with polls := s.polls+1, trace := s.trace ++ [.poll (some sp), .refused (.cancelled sp)]} := by
  simp [charge,bindRun,poll,hc,refuse,List.append_assoc]

theorem exhausted_charge_refuses (sp : Span) (s : State)
    (hc : ¬ (s.cancelAt > 0 ∧ s.cancelAt ≤ s.polls+1)) (hb : ¬ s.steps < s.budget) :
    charge sp s = .failed (.budget sp)
      {s with polls := s.polls+1, trace := s.trace ++ [.poll (some sp), .refused (.budget sp)]} := by
  simp [charge,bindRun,poll,hc,commitCharge,hb,refuse,List.append_assoc]

theorem successful_charge_once (sp : Span) (s : State)
    (hc : ¬ (s.cancelAt > 0 ∧ s.cancelAt ≤ s.polls+1)) (hb : s.steps < s.budget) :
    charge sp s = .ok ()
      {s with polls := s.polls+1, steps := s.steps+1, trace := s.trace ++ [.poll (some sp), .charge sp]} := by
  simp [charge,bindRun,poll,hc,commitCharge,hb,List.append_assoc]

theorem calibrate_success (cap a b : Int) (budget : Nat)
    (h : inDomain cap (a-b)) (hb : 5 ≤ budget) :
    run cap a b calibrate budget 0 = .ok (a-b)
      {budget, cancelAt := 0, steps := 5, polls := 10, trace := successTrace (a-b)} := by
  have h0 : 0 < budget := by omega
  have h1 : 1 < budget := by omega
  have h2 : 2 < budget := by omega
  have h3 : 3 < budget := by omega
  have h4 : 4 < budget := by omega
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,
        h,h0,h1,h2,h3,h4,emit,successTrace,preArithmeticTrace]

theorem calibrate_ceiling_refusal (cap a b : Int) (budget : Nat)
    (h : ¬ inDomain cap (a-b)) (hb : 5 ≤ budget) :
    run cap a b calibrate budget 0 = .failed (.ceiling exprSpan)
      {budget, cancelAt := 0, steps := 5, polls := 8,
       trace := preArithmeticTrace ++ [.refused (.ceiling exprSpan)]} := by
  have h0 : 0 < budget := by omega
  have h1 : 1 < budget := by omega
  have h2 : 2 < budget := by omega
  have h3 : 3 < budget := by omega
  have h4 : 4 < budget := by omega
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,
        h,h0,h1,h2,h3,h4,refuse,preArithmeticTrace]

theorem sicCeiling_gt_2000 : (2000 : Int) < sicCeiling := by
  have hn : (2 : Nat)^11 ≤ 2^65536 := Nat.pow_le_pow_right (by decide) (by decide)
  have hsmall : 2000 < (2 : Nat)^11 := by decide
  change (2000 : Int) < Int.ofNat (2^65536)
  exact Int.ofNat_lt.mpr (Nat.lt_of_lt_of_le hsmall hn)

theorem concrete_35 :
    run sicCeiling 120 85 calibrate 5 0 = .ok 35
      {budget := 5, cancelAt := 0, steps := 5, polls := 10, trace := successTrace 35} := by
  have h : inDomain sicCeiling (120-85) := by
    unfold inDomain
    have hcap := sicCeiling_gt_2000
    omega
  exact calibrate_success sicCeiling 120 85 5 h (by decide)

theorem reserve_not_authorized :
    run sicCeiling 120 115 calibrate 5 0 = .ok 5
      {budget := 5, cancelAt := 0, steps := 5, polls := 10, trace := successTrace 5} := by
  have h : inDomain sicCeiling (120-115) := by
    unfold inDomain
    have hcap := sicCeiling_gt_2000
    omega
  exact calibrate_success sicCeiling 120 115 5 h (by decide)

theorem positive_boundary_refuses :
    run sicCeiling (sicCeiling-1) (-1) calibrate 5 0 = .failed (.ceiling exprSpan)
      {budget := 5, cancelAt := 0, steps := 5, polls := 8,
       trace := preArithmeticTrace ++ [.refused (.ceiling exprSpan)]} := by
  apply calibrate_ceiling_refusal
  · unfold inDomain
    omega
  · decide

theorem negative_boundary_refuses :
    run sicCeiling (-(sicCeiling-1)) 1 calibrate 5 0 = .failed (.ceiling exprSpan)
      {budget := 5, cancelAt := 0, steps := 5, polls := 8,
       trace := preArithmeticTrace ++ [.refused (.ceiling exprSpan)]} := by
  apply calibrate_ceiling_refusal
  · unfold inDomain
    omega
  · decide

theorem positive_boundary_admitted :
    inDomain sicCeiling (sicCeiling-1) := by
  unfold inDomain
  have hcap := sicCeiling_gt_2000
  omega

-- Typed hypothetical specialization domain. No change to accepted inputs.
theorem bounded_subtraction (a b : Int) (ha : -1000 ≤ a ∧ a ≤ 1000)
    (hb : -1000 ≤ b ∧ b ≤ 1000) :
    -2000 ≤ a-b ∧ a-b ≤ 2000 ∧ inDomain sicCeiling (a-b) := by
  unfold inDomain
  have hcap := sicCeiling_gt_2000
  omega

-- Actual 64-bit signed BitVec model: both operands and the result are in
-- range. This is not an emitted native instruction theorem.
theorem bounded_signed64 (a b : Int) (ha : -1000 ≤ a ∧ a ≤ 1000)
    (hb : -1000 ≤ b ∧ b ≤ 1000) :
    (BitVec.ofInt 64 a - BitVec.ofInt 64 b).toInt = a-b := by
  have h1 : (BitVec.ofInt 64 a).toInt = a := by
    apply BitVec.toInt_ofInt_eq_self (by decide)
    all_goals omega
  have h2 : (BitVec.ofInt 64 b).toInt = b := by
    apply BitVec.toInt_ofInt_eq_self (by decide)
    all_goals omega
  rw [BitVec.toInt_sub,h1,h2]
  apply Int.bmod_eq_of_le
  all_goals omega


#print axioms check_exact
#print axioms check_ceiling
#print axioms cancelled_charge_precedes_budget
#print axioms exhausted_charge_refuses
#print axioms successful_charge_once
#print axioms calibrate_success
#print axioms calibrate_ceiling_refusal
#print axioms sicCeiling_gt_2000
#print axioms concrete_35
#print axioms reserve_not_authorized
#print axioms positive_boundary_refuses
#print axioms negative_boundary_refuses
#print axioms positive_boundary_admitted
#print axioms bounded_subtraction
#print axioms bounded_signed64

end SIC.FV1a

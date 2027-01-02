import FV1f
/-!
FV.1j: governed short-circuit correspondence for arbitrary finite Boolean
expression trees with abstract typed primitive computations. A primitive may
itself charge, poll, refuse or produce a Boolean. It is assumed agreed at the
source/target boundary, not proved here. The destination-checked physical
decoder and concrete certificates are a separate finite qualification.
-/
namespace SIC.FV1j
open SIC.FV1f

inductive BoolExpr where
  | atom (source : Span) (id : Nat)
  | constant (source : Span) (b : Bool)
  | negate (source : Span) (x : BoolExpr)
  | both (source : Span) (l r : BoolExpr)
  | either (source : Span) (l r : BoolExpr)
  deriving Repr, DecidableEq

abbrev Primitive := Nat → Run Bool

def evaluate (p : Primitive) : BoolExpr → Run Bool
  | .atom s i => bindRun (charge s) fun _ => p i
  | .constant s b => bindRun (charge s) fun _ => pureRun b
  | .negate s x => bindRun (charge s) fun _ =>
      bindRun (evaluate p x) fun b => pureRun (!b)
  | .both s l r => bindRun (charge s) fun _ =>
      bindRun (evaluate p l) fun b => if b then evaluate p r else pureRun false
  | .either s l r => bindRun (charge s) fun _ =>
      bindRun (evaluate p l) fun b => if b then pureRun true else evaluate p r

-- Normalized structured target: explicit charge and conditional control.
-- A selected constant branch has no charge (the skipped RHS is not evaluated).
inductive Code where
  | tick (source : Span) (body : Code)
  | atom (id : Nat)
  | literal (b : Bool)
  | negate (x : Code)
  | choose (test yes no : Code)
  deriving Repr, DecidableEq

def compile : BoolExpr → Code
  | .atom s i => .tick s (.atom i)
  | .constant s b => .tick s (.literal b)
  | .negate s x => .tick s (.negate (compile x))
  | .both s l r => .tick s (.choose (compile l) (compile r) (.literal false))
  | .either s l r => .tick s (.choose (compile l) (.literal true) (compile r))

def execute (p : Primitive) : Code → Run Bool
  | .tick s x => bindRun (charge s) fun _ => execute p x
  | .atom i => p i
  | .literal b => pureRun b
  | .negate x => bindRun (execute p x) fun b => pureRun (!b)
  | .choose g y n => bindRun (execute p g) fun b =>
      if b then execute p y else execute p n

-- Equality of whole state-transforming runs: ordered poll, charge, primitive
-- trace, attempted cancellation, committed costs, returned value and refusal.
theorem expression_correspondence (p : Primitive) (x : BoolExpr) :
    execute p (compile x) = evaluate p x := by
  induction x with
  | atom s i => rfl
  | constant s b => rfl
  | negate s x ih => simp [compile, execute, evaluate, ih]
  | both s l r ihl ihr => simp [compile, execute, evaluate, ihl, ihr]
  | either s l r ihl ihr => simp [compile, execute, evaluate, ihl, ihr]

-- When the parent charge and the left test both succeed with false, AND
-- preserves exactly the post-left state even if the RHS would fail.
theorem and_skip (p : Primitive) (s : Span) (l r : BoolExpr)
    (before afterCharge afterLeft : State)
    (hc : charge s before = .ok () afterCharge)
    (hl : evaluate p l afterCharge = .ok false afterLeft) :
    execute p (compile (.both s l r)) before = .ok false afterLeft := by
  rw [expression_correspondence]
  simp [evaluate, bindRun, hc, hl, pureRun]

theorem or_skip (p : Primitive) (s : Span) (l r : BoolExpr)
    (before afterCharge afterLeft : State)
    (hc : charge s before = .ok () afterCharge)
    (hl : evaluate p l afterCharge = .ok true afterLeft) :
    execute p (compile (.either s l r)) before = .ok true afterLeft := by
  rw [expression_correspondence]
  simp [evaluate, bindRun, hc, hl, pureRun]

theorem failed_left_no_continuation (p : Primitive) (s : Span)
    (l r : BoolExpr) (before afterCharge failed : State) (err : Refusal)
    (hc : charge s before = .ok () afterCharge)
    (hl : evaluate p l afterCharge = .failed err failed) :
    execute p (compile (.both s l r)) before = .failed err failed ∧
    execute p (compile (.either s l r)) before = .failed err failed := by
  rw [expression_correspondence, expression_correspondence]
  simp [evaluate, bindRun, hc, hl]

#print axioms expression_correspondence
#print axioms and_skip
#print axioms or_skip
#print axioms failed_left_no_continuation
end SIC.FV1j

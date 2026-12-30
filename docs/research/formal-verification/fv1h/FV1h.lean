import FV1f
namespace SIC.FV1h
open SIC.FV1f
/- Two ordinary owned INTEGER slots, sequential assignments, two-way DISCERN,
and bounded REPEAT WHILE with no early return, new local slots, or calls.
The source and normalized numeric control models preserve the complete modeled
outcome (value/state, accounting, polls, arithmetic, return/capture and refusal).
A distinct meta-level fuel cutoff returns none, not a SIC diagnostic; it never
publishes a completed result. Physical edges and spans are independently
validated against exact admitted numeric records outside this theorem. -/

abbrev Frame := Int × Int

def store (f : Frame) (slot : Param) (v : Int) : Frame :=
  match slot with
  | .capacity => (v, f.2)
  | .demand => (f.1, v)

inductive Cmp where
  | eq | ne | lt | le | gt | ge
  deriving Repr

def cmp (op : Cmp) (l r : Int) : Bool :=
  match op with
  | .eq => l == r
  | .ne => l != r
  | .lt => decide (l < r)
  | .le => decide (l ≤ r)
  | .gt => decide (l > r)
  | .ge => decide (l ≥ r)

def cmpOpcode : Cmp → Nat
  | .eq => 18 | .ne => 19 | .lt => 20 | .le => 21 | .gt => 22 | .ge => 23

def cmpRecord (k : Nat) (l r : Int) : Bool :=
  match k with
  | 18 => l == r | 19 => l != r | 20 => decide (l < r)
  | 21 => decide (l ≤ r) | 22 => decide (l > r) | 23 => decide (l ≥ r)
  | _ => false

structure Guard where
  source : Span
  op : Cmp
  left : Expr
  right : Expr

structure GuardCode where
  source : Span
  kind : Nat
  left : List OpRecord
  right : List OpRecord
  deriving Repr, DecidableEq

def compileGuard (g : Guard) : GuardCode :=
  ⟨g.source, cmpOpcode g.op, emitExpr g.left, emitExpr g.right⟩

def sourceGuard (cap : Int) (f : Frame) (g : Guard) : Run Bool :=
  bindRun (poll (some g.source)) fun _ =>
  bindRun (charge g.source) fun _ =>
  bindRun (eval cap f.1 f.2 g.left) fun l =>
  bindRun (eval cap f.1 f.2 g.right) fun r =>
  pureRun (cmp g.op l r)

def recordGuard (cap : Int) (f : Frame) (g : GuardCode) : Run Bool :=
  bindRun (poll (some g.source)) fun _ =>
  bindRun (runRecords cap f.1 f.2 ([simple 1 g.source] ++ g.left ++ g.right) []) fun xs =>
    match xs with
    | r::l::[] => pureRun (cmpRecord g.kind l r)
    | _ => refuse (.ceiling g.source)

theorem guard_correspondence (cap : Int) (f : Frame) (g : Guard) :
    recordGuard cap f (compileGuard g) = sourceGuard cap f g := by
  cases g with
  | mk s op l r =>
    cases op <;>
      simp [recordGuard, compileGuard, sourceGuard, runRecords, recordStep,
        simple, recordsAppend, expressionGoverned, bindAssoc, bindPure,
        cmp, cmpRecord, cmpOpcode]

inductive Stmt where
  | empty
  | seq (first second : Stmt)
  | assign (source : Span) (slot : Param) (expr : Expr)
  | choose (source branch : Span) (g : Guard) (yes no : Stmt)
  | loop (source : Span) (g : Guard) (body : Stmt)
  -- Internal continuation; skips the once-only initial instruction charge.
  | loopCheck (source : Span) (g : Guard) (body : Stmt)

inductive Code where
  | empty
  | seq (first second : Code)
  | assign (source : Span) (slot : Param) (exprSpan : Span) (records : List OpRecord)
  | choose (source branch : Span) (g : GuardCode) (yes no : Code)
  | loop (source : Span) (g : GuardCode) (body : Code)
  | loopCheck (source : Span) (g : GuardCode) (body : Code)
  deriving Repr, DecidableEq

def compile : Stmt → Code
  | .empty => .empty
  | .seq x y => .seq (compile x) (compile y)
  | .assign s p e => .assign s p e.source (emitExpr e)
  | .choose s bs g x y => .choose s bs (compileGuard g) (compile x) (compile y)
  | .loop s g x => .loop s (compileGuard g) (compile x)
  | .loopCheck s g x => .loopCheck s (compileGuard g) (compile x)

def thenFrame (r : Run (Option Frame)) (k : Frame → Run (Option Frame)) : Run (Option Frame) :=
  bindRun r fun result =>
    match result with
    | none => pureRun none
    | some f => k f

def sourceStmt (cap : Int) : Nat → Stmt → Frame → Run (Option Frame)
  | 0, _, _ => pureRun none
  | _n+1, .empty, f => pureRun (some f)
  | n+1, .seq x y, f => thenFrame (sourceStmt cap n x f) (sourceStmt cap n y)
  | _n+1, .assign s p e, f =>
      bindRun (charge s) fun _ =>
      bindRun (sourceExpr cap f.1 f.2 e) fun v =>
      bindRun (poll (some s)) fun _ =>
      pureRun (some (store f p v))
  | n+1, .choose s bs g yes no, f =>
      bindRun (charge s) fun _ =>
      bindRun (poll (some bs)) fun _ =>
      bindRun (poll (some bs)) fun _ =>
      bindRun (sourceGuard cap f g) fun c =>
      sourceStmt cap n (if c then yes else no) f
  | n+1, .loop s g x, f =>
      bindRun (charge s) fun _ =>
      sourceStmt cap n (.loopCheck s g x) f
  | n+1, .loopCheck s g x, f =>
      bindRun (charge s) fun _ =>
      bindRun (poll (some s)) fun _ =>
      bindRun (sourceGuard cap f g) fun c =>
      if c then thenFrame (sourceStmt cap n x f) (sourceStmt cap n (.loopCheck s g x))
      else pureRun (some f)

def recordStmt (cap : Int) : Nat → Code → Frame → Run (Option Frame)
  | 0, _, _ => pureRun none
  | _n+1, .empty, f => pureRun (some f)
  | n+1, .seq x y, f => thenFrame (recordStmt cap n x f) (recordStmt cap n y)
  | _n+1, .assign s p sp rs, f =>
      bindRun (charge s) fun _ =>
      bindRun (recordExpr cap f.1 f.2 sp rs) fun v =>
      bindRun (poll (some s)) fun _ =>
      pureRun (some (store f p v))
  | n+1, .choose s bs g yes no, f =>
      bindRun (charge s) fun _ =>
      bindRun (poll (some bs)) fun _ =>
      bindRun (poll (some bs)) fun _ =>
      bindRun (recordGuard cap f g) fun c =>
      if c then recordStmt cap n yes f else recordStmt cap n no f
  | n+1, .loop s g x, f =>
      bindRun (charge s) fun _ =>
      recordStmt cap n (.loopCheck s g x) f
  | n+1, .loopCheck s g x, f =>
      bindRun (charge s) fun _ =>
      bindRun (poll (some s)) fun _ =>
      bindRun (recordGuard cap f g) fun c =>
      if c then thenFrame (recordStmt cap n x f) (recordStmt cap n (.loopCheck s g x))
      else pureRun (some f)

theorem statement_correspondence (cap : Int) (fuel : Nat) (s : Stmt) (f : Frame) :
    recordStmt cap fuel (compile s) f = sourceStmt cap fuel s f := by
  induction fuel generalizing s f with
  | zero => rfl
  | succ n ih =>
    cases s with
    | empty => rfl
    | seq x y =>
      simp only [compile, recordStmt, sourceStmt, ih]
      congr
      funext v
      exact ih y v
    | assign sp p e =>
      simp only [compile, recordStmt, sourceStmt, expression_segment]
    | choose sp bs g yes no =>
      simp only [compile, recordStmt, sourceStmt, guard_correspondence, ih]
      have h : (fun c : Bool => if c then sourceStmt cap n yes f else sourceStmt cap n no f) =
          (fun c : Bool => sourceStmt cap n (if c then yes else no) f) := by
        funext c
        cases c <;> rfl
      rw [h]
    | loop sp g x =>
      have h : recordStmt cap n (.loopCheck sp (compileGuard g) (compile x)) f =
          sourceStmt cap n (.loopCheck sp g x) f := ih (.loopCheck sp g x) f
      simp only [compile, recordStmt, sourceStmt, h]
    | loopCheck sp g x =>
      have h (v : Frame) : recordStmt cap n (.loopCheck sp (compileGuard g) (compile x)) v =
          sourceStmt cap n (.loopCheck sp g x) v := ih (.loopCheck sp g x) v
      simp only [compile, recordStmt, sourceStmt, guard_correspondence, ih, funext h]

-- Meta-level exhausted fuel is not a real refusal. It cannot publish.
def after (root : Span) (r : Run (Option Frame)) (ret : Frame → Run Int) : Run (Option Int) :=
  bindRun (poll none) fun _ =>
  bindRun (charge root) fun _ =>
  bindRun r fun result =>
    match result with
    | none => pureRun none
    | some f =>
      bindRun (ret f) fun v =>
      bindRun (poll (some root)) fun _ =>
      bindRun (emit (.captured root v)) fun _ => pureRun (some v)

def sourceProgram (cap : Int) (fuel : Nat) (root ret : Span) (s : Stmt) (e : Expr) (f : Frame) : Run (Option Int) :=
  after root (sourceStmt cap fuel s f) (fun z => sourceReturn cap z.1 z.2 ret e)

def recordProgram (cap : Int) (fuel : Nat) (root ret : Span) (s : Code) (es : Span)
    (rs : List OpRecord) (f : Frame) : Run (Option Int) :=
  after root (recordStmt cap fuel s f) (fun z => recordReturn cap z.1 z.2 ret es rs)

theorem program_correspondence (cap : Int) (fuel : Nat) (root ret : Span)
    (s : Stmt) (e : Expr) (f : Frame) :
    recordProgram cap fuel root ret (compile s) e.source (emitExpr e) f =
    sourceProgram cap fuel root ret s e f := by
  simp only [recordProgram, sourceProgram, statement_correspondence, return_segment]

theorem failed_statement_no_continuation (r : Run (Option Frame)) (k : Frame → Run (Option Frame))
    (s t : State) (why : Refusal) (h : r s = .failed why t) :
    thenFrame r k s = .failed why t := by simp [thenFrame, bindRun, h]

theorem bounded_cutoff_no_continuation (r : Run (Option Frame)) (k : Frame → Run (Option Frame))
    (s t : State) (h : r s = .ok none t) :
    thenFrame r k s = .ok none t := by simp [thenFrame, bindRun, pureRun, h]

#print axioms guard_correspondence
#print axioms statement_correspondence
#print axioms program_correspondence
#print axioms failed_statement_no_continuation
#print axioms bounded_cutoff_no_continuation
end SIC.FV1h

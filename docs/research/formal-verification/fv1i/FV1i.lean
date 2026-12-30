import FV1h
namespace SIC.FV1i
open SIC.FV1f SIC.FV1h
/- Combined structured control and finite unrolled acyclic call scopes:
two ordinary mutable integer parameters per WORK, one lexically scoped
fresh capture immediately copied into either parameter. Child statements
may themselves call, branch, or loop. No general PC decoder theorem. -/
inductive Stmt where
  | empty
  | seq (first second : Stmt)
  | assign (source : Span) (slot : Param) (expr : Expr)
  | choose (source branch : Span) (g : Guard) (yes no : Stmt)
  | loop (source : Span) (g : Guard) (body : Stmt)
  -- Internal continuation; skips the once-only initial instruction charge.
  | loopCheck (source : Span) (g : Guard) (body : Stmt)
  | callAssign (source : Span) (arg1 arg2 : Expr) (child : Stmt)
      (ret : Span) (result : Expr) (assignment refSpan : Span) (slot : Param)

inductive Code where
  | empty
  | seq (first second : Code)
  | assign (source : Span) (slot : Param) (exprSpan : Span) (records : List OpRecord)
  | choose (source branch : Span) (g : GuardCode) (yes no : Code)
  | loop (source : Span) (g : GuardCode) (body : Code)
  | loopCheck (source : Span) (g : GuardCode) (body : Code)
  | callAssign (source arg1Span arg2Span : Span) (arg1 arg2 : List OpRecord)
      (child : Code) (ret retExprSpan : Span) (result : List OpRecord)
      (assignment refSpan : Span) (slot : Param)
  deriving Repr, DecidableEq

def compile : Stmt → Code
  | .empty => .empty
  | .seq x y => .seq (compile x) (compile y)
  | .assign s p e => .assign s p e.source (emitExpr e)
  | .choose s bs g x y => .choose s bs (compileGuard g) (compile x) (compile y)
  | .loop s g x => .loop s (compileGuard g) (compile x)
  | .loopCheck s g x => .loopCheck s (compileGuard g) (compile x)
  | .callAssign s a b child ret result assignment refSpan slot =>
    .callAssign s a.source b.source (emitExpr a) (emitExpr b)
      (compile child) ret result.source (emitExpr result) assignment refSpan slot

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
  | n+1, .callAssign sp a b child ret result assignment refSpan slot, f =>
      bindRun (charge sp) fun _ =>
      bindRun (sourceExpr cap f.1 f.2 a) fun l =>
      bindRun (sourceExpr cap f.1 f.2 b) fun r =>
      bindRun (charge sp) fun _ =>
      thenFrame (sourceStmt cap n child (l,r)) fun c =>
        bindRun (sourceReturn cap c.1 c.2 ret result) fun v =>
        bindRun (poll (some sp)) fun _ =>
        bindRun (emit (.captured sp v)) fun _ =>
        bindRun (charge assignment) fun _ =>
        bindRun (sourceExpr cap v v (.ref refSpan .capacity)) fun z =>
        bindRun (poll (some assignment)) fun _ =>
        pureRun (some (store f slot z))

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
  | n+1, .callAssign sp aspan bspan a b child ret esp result assignment refSpan slot, f =>
      bindRun (charge sp) fun _ =>
      bindRun (recordExpr cap f.1 f.2 aspan a) fun l =>
      bindRun (recordExpr cap f.1 f.2 bspan b) fun r =>
      bindRun (charge sp) fun _ =>
      thenFrame (recordStmt cap n child (l,r)) fun c =>
        bindRun (recordReturn cap c.1 c.2 ret esp result) fun v =>
        bindRun (poll (some sp)) fun _ =>
        bindRun (emit (.captured sp v)) fun _ =>
        bindRun (charge assignment) fun _ =>
        bindRun (recordExpr cap v v refSpan [simple 1 refSpan, ⟨5,0,refSpan,0⟩]) fun z =>
        bindRun (poll (some assignment)) fun _ =>
        pureRun (some (store f slot z))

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
    | callAssign sp a b child ret result assignment refSpan slot =>
      have h (x y : Int) : recordStmt cap n (compile child) (x,y) =
          sourceStmt cap n child (x,y) := ih child (x,y)
      have hr (v : Int) :
          recordExpr cap v v refSpan [simple 1 refSpan, ⟨5,0,refSpan,0⟩] =
          sourceExpr cap v v (.ref refSpan .capacity) :=
        expression_segment cap v v (.ref refSpan .capacity)
      simp only [compile, recordStmt, sourceStmt, expression_segment, return_segment, ih, hr]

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

#print axioms statement_correspondence
#print axioms program_correspondence
#print axioms failed_statement_no_continuation
#print axioms bounded_cutoff_no_continuation
end SIC.FV1i

import FV1d
namespace SIC.FV1e
open SIC.FV1a SIC.FV1c SIC.FV1d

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
end SIC.FV1e

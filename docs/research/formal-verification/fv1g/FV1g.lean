import FV1f
namespace SIC.FV1g
open SIC.FV1f
/- Finite unrolled acyclic two-argument calls, capture replacing the abstract
second binding, fresh child frame. Physical records checked externally. -/
inductive Body where
  | ret (source : Span) (expr : Expr)
  | call (source : Span) (arg1 arg2 : Expr) (child tail : Body)
inductive Code where
  | ret (source exprSpan : Span) (records : List OpRecord)
  | call (source aSpan bSpan : Span) (aRecords bRecords : List OpRecord)
      (child tail : Code)
def compile : Body → Code
  | .ret s e => .ret s e.source (emitExpr e)
  | .call s a b child tail =>
      .call s a.source b.source (emitExpr a) (emitExpr b) (compile child) (compile tail)
def sourceBody (cap a b : Int) : Body → Run Int
  | .ret s e => sourceReturn cap a b s e
  | .call s x y child tail =>
      bindRun (charge s) fun _ =>
      bindRun (sourceExpr cap a b x) fun l =>
      bindRun (sourceExpr cap a b y) fun r =>
      bindRun (charge s) fun _ =>
      bindRun (sourceBody cap l r child) fun v =>
      bindRun (poll (some s)) fun _ =>
      bindRun (emit (.captured s v)) fun _ =>
      sourceBody cap a v tail
def recordBody (cap a b : Int) : Code → Run Int
  | .ret s sp rs => recordReturn cap a b s sp rs
  | .call s ls rs lcode rcode child tail =>
      bindRun (charge s) fun _ =>
      bindRun (recordExpr cap a b ls lcode) fun l =>
      bindRun (recordExpr cap a b rs rcode) fun r =>
      bindRun (charge s) fun _ =>
      bindRun (recordBody cap l r child) fun v =>
      bindRun (poll (some s)) fun _ =>
      bindRun (emit (.captured s v)) fun _ =>
      recordBody cap a v tail
theorem body_correspondence (cap a b : Int) (body : Body) :
    recordBody cap a b (compile body) = sourceBody cap a b body := by
  induction body generalizing a b with
  | ret s e => exact return_segment cap a b s e
  | call s x y child tail hc ht =>
    simp only [compile, sourceBody, recordBody, expression_segment, hc, ht]
theorem invocation_correspondence (cap a b : Int) (root : Span) (body : Body) :
    finish root (recordBody cap a b (compile body)) = finish root (sourceBody cap a b body) := by
  rw [body_correspondence]
theorem failed_child_no_tail (r : Run Int) (k : Int → Run Int)
    (s t : State) (why : Refusal) (h : r s = .failed why t) :
    bindRun r k s = .failed why t := SIC.FV1f.failed_child_no_continuation r k s t why h
#print axioms body_correspondence
#print axioms invocation_correspondence
#print axioms failed_child_no_tail
end SIC.FV1g

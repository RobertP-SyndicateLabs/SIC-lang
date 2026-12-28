import FV1bSource
namespace SIC.FV1c
open SIC.FV1a SIC.FV1b

-- Recursive exact source relation: every binary is parenthesized, no optional whitespace.
inductive Shape where
  | atom (a : Atom)
  | neg (x : Shape)
  | bin (op : Op) (x y : Shape)
  deriving Repr, DecidableEq

def body : Shape → List UInt8
  | .atom a => atomBytes a
  | .neg x => [45] ++ body x
  | .bin o x y => [40] ++ body x ++ [32] ++ opBytes o ++ [32] ++ body y ++ [41]

def source (x : Shape) := pre ++ body x ++ post

def expr : Shape → Nat → Expr
  | .atom a, p => atomModel a p
  | .neg x, p => .neg (atBody p (p + (body (.neg x)).length)) (expr x (p+1))
  | .bin o x y, p => .binary (atBody p (p + (body (.bin o x y)).length))
       (opModel o) (expr x (p+1)) (expr y (p+4+(body x).length))

def work (x : Shape) : Work :=
  let n := (body x).length
  ⟨span 86 7 1 (219+n) 14 12, span 199 12 5 (206+n) 12 (12+n), expr x 0⟩

structure Record where
  kind : Nat
  reserved : Nat
  a : Nat
  b : Nat
  index : Nat
  source : Span
  value : Int
  deriving Repr, DecidableEq

-- Abstract emitted op prior to assigning canonical sequential span index.
structure OpRecord where
  kind : Nat
  a : Nat
  source : Span
  value : Int
  deriving Repr, DecidableEq

def simple (k : Nat) (s : Span) : OpRecord := ⟨k,0,s,0⟩
def opcode : Binary → Nat
  | .add => 15 | .sub => 16 | .mul => 17

def emitExpr : Expr → List OpRecord
  | .literal s n => [simple 1 s, ⟨4,0,s,Int.ofNat n⟩]
  | .ref s p => [simple 1 s, ⟨5, (match p with | .capacity => 0 | .demand => 1),s,0⟩]
  | .neg s x => [simple 1 s] ++ emitExpr x ++ [simple 14 s]
  | .binary s o l r => [simple 1 s] ++ emitExpr l ++ emitExpr r ++ [simple (opcode o) s]

def emitWork (w : Work) : List OpRecord :=
  [simple 1 w.bestow, simple 3 w.bestow, simple 2 w.body.source] ++ emitExpr w.body ++ [simple 13 w.bestow]

def number (xs : List OpRecord) (i : Nat) : List Record :=
  match xs with
  | [] => []
  | x::rest => ⟨x.kind,0,x.a,0,i,x.source,x.value⟩ :: number rest (i+1)

def certified (x : Shape) (src : List UInt8) (w : Work) (records : List Record) : Bool :=
  decide (src = source x ∧ w = work x ∧ records = number (emitWork w) 0)

theorem certificate_sound (x : Shape) (src : List UInt8) (w : Work) (records : List Record)
    (h : certified x src w records = true) :
    src = source x ∧ w = work x ∧ records = number (emitWork w) 0 := of_decide_eq_true h

theorem certificate_complete (x : Shape) :
    certified x (source x) (work x) (number (emitWork (work x)) 0) = true := by
  simp [certified]

def meaning (a b : Int) : Expr → Int
  | .literal _ n => n
  | .ref _ .capacity => a
  | .ref _ .demand => b
  | .neg _ x => -(meaning a b x)
  | .binary _ o x y => applyBinary o (meaning a b x) (meaning a b y)

def step (a b : Int) (r : OpRecord) (stack : List Int) : List Int :=
  match r.kind, stack with
  | 4, _ => r.value :: stack
  | 5, _ => (if r.a = 0 then a else b) :: stack
  | 14, x::xs => (-x)::xs
  | 15, y::x::xs => (x+y)::xs
  | 16, y::x::xs => (x-y)::xs
  | 17, y::x::xs => (x*y)::xs
  | _, _ => stack

def execute (a b : Int) (code : List OpRecord) (stack : List Int) : List Int :=
  code.foldl (fun st r => step a b r st) stack

theorem execute_append (a b : Int) (x y : List OpRecord) (s : List Int) :
    execute a b (x ++ y) s = execute a b y (execute a b x s) := by
  simp [execute,List.foldl_append]

theorem expr_stack_correct (a b : Int) (e : Expr) (stack : List Int) :
    execute a b (emitExpr e) stack = meaning a b e :: stack := by
  induction e generalizing stack with
  | literal s n => rfl
  | ref s p => cases p <;> rfl
  | neg s x ih =>
    simp only [emitExpr,execute_append]
    simp [execute,step,simple,meaning] at *
    -- use the fold equality for the child
    rw [ih stack]; rfl
  | binary s o x y ihx ihy =>
    simp only [emitExpr,execute_append]
    cases o <;> simp [execute,step,simple,opcode,meaning,applyBinary] at * <;> rw [ihx stack, ihy (meaning a b x :: stack)] <;> rfl

-- Actual number fields uniquely determine the semantic record list.
def erase (rs : List Record) : List OpRecord :=
  rs.map fun r => ⟨r.kind,r.a,r.source,r.value⟩

theorem erase_number (xs : List OpRecord) (i : Nat) : erase (number xs i) = xs := by
  induction xs generalizing i with
  | nil => rfl
  | cons x xs ih =>
    cases x
    unfold number erase
    change _ :: erase (number xs (i+1)) = _
    rw [ih]

theorem certified_stack_meaning (x : Shape) (src : List UInt8) (w : Work) (rs : List Record)
    (h : certified x src w rs = true) (a b : Int) :
    execute a b (erase rs) [] = [meaning a b w.body] := by
  rw [(certificate_sound x src w rs h).2.2,erase_number]
  simp only [emitWork,execute_append]
  change execute a b [simple 13 w.bestow] (execute a b (emitExpr w.body) []) = _
  rw [expr_stack_correct]
  rfl

def charges (rs : List OpRecord) : List Span :=
  rs.filterMap fun r => if r.kind = 1 then some r.source else none

def preorder : Expr → List Span
  | .literal s _ | .ref s _ => [s]
  | .neg s x => s :: preorder x
  | .binary s _ x y => s :: (preorder x ++ preorder y)

theorem expression_charge_order (e : Expr) : charges (emitExpr e) = preorder e := by
  induction e with
  | literal s n => rfl
  | ref s p => cases p <;> rfl
  | neg s x ih =>
    simp [emitExpr, charges, preorder, simple, List.filterMap_append] at *
    exact ih
  | binary s o x y ihx ihy =>
    cases o <;> simp [emitExpr,charges,preorder,simple,opcode,List.filterMap_append] at * <;> rw [ihx,ihy] <;> rfl

theorem certificate_charge_order (x : Shape) (src : List UInt8) (w : Work) (rs : List Record)
    (h : certified x src w rs = true) :
    charges (erase rs) = w.bestow :: preorder w.body := by
  rw [(certificate_sound x src w rs h).2.2,erase_number]
  simp [emitWork, charges, simple,List.filterMap_append]
  exact expression_charge_order w.body

#print axioms expression_charge_order
#print axioms certificate_charge_order
#print axioms certificate_sound
#print axioms certificate_complete
#print axioms execute_append
#print axioms expr_stack_correct
#print axioms erase_number
#print axioms certified_stack_meaning
end SIC.FV1c

import FV1bSource
import FV1aExprProofs
namespace SIC.FV1b
open SIC.FV1a
set_option maxRecDepth 12000
set_option maxHeartbeats 1500000

-- A source-shape meaning, independent of the Expr representation.
def atomMeaning (a b : Int) : Atom → Int
  | .capacity => a | .demand => b
  | .zero => 0 | .one => 1 | .seven => 7 | .nine => 9
def termMeaning (a b : Int) : Term → Int
  | .pos x => atomMeaning a b x
  | .neg x => -atomMeaning a b x
def shapeMeaning (a b : Int) : Shape → Int
  | .single t => termMeaning a b t
  | .binary l o r =>
      match o with
      | .plus => termMeaning a b l + termMeaning a b r
      | .minus => termMeaning a b l - termMeaning a b r
      | .times => termMeaning a b l * termMeaning a b r

theorem atom_span (a : Atom) (p : Nat) :
    (atomModel a p).source = atBody p (p+(atomBytes a).length) := by
  cases a <;> rfl

theorem term_span (t : Term) (p : Nat) :
    (termModel t p).source = atBody p (p+(termBytes t).length) := by
  cases t with
  | pos a => exact atom_span a p
  | neg a => rfl

theorem op_width (o : Op) : (opBytes o).length = 1 := by
  cases o <;> rfl

theorem body_span (s : Shape) :
    (bodyModel s).source = atBody 0 (renderBody s).length := by
  cases s with
  | single t => simpa [bodyModel,renderBody,tokens] using term_span t 0
  | binary l o r =>
      simp [bodyModel,Expr.source,renderBody,tokens,List.intercalate_cons_cons,op_width,atBody,span]
      omega

theorem atom_meaning (a b : Int) (x : Atom) (p : Nat) :
    meaning a b (atomModel x p) = atomMeaning a b x := by
  cases x <;> rfl

theorem term_meaning (a b : Int) (t : Term) (p : Nat) :
    meaning a b (termModel t p) = termMeaning a b t := by
  cases t with
  | pos x => exact atom_meaning a b x p
  | neg x => simp [termModel,termMeaning,meaning,atom_meaning]

theorem body_meaning (a b : Int) (s : Shape) :
    meaning a b (bodyModel s) = shapeMeaning a b s := by
  cases s with
  | single t => exact term_meaning a b t 0
  | binary l o r => cases o <;> simp [bodyModel,opModel,meaning,shapeMeaning,term_meaning]

theorem model_body_meaning (a b : Int) (s : Shape) :
    meaning a b (model s).body = shapeMeaning a b s := by
  unfold model
  exact body_meaning a b s

theorem invocation_success_exact (cap a b : Int) (ha : inDomain cap a) (hb : inDomain cap b)
    (w : Work) (budget atPoll : Nat) (v : Int) (s : State)
    (h : run cap a b w budget atPoll = .ok v s) :
    v = meaning a b w.body ∧ inDomain cap v := by
  simp only [run,invoke] at h
  obtain ⟨_,s1,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s2,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s3,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s4,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s5,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨z,s6,he,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s7,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s8,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s9,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  obtain ⟨_,s10,_,h⟩ := bind_success_inversion _ _ _ _ _ h
  simp [pureRun] at h
  obtain ⟨hval,_⟩ := h
  subst v
  exact expression_success_exact_domain cap a b ha hb w.body s5 s6 z he

-- No claim that source authority implies success: this theorem requires a
-- successful run in the modeled governance semantics with admitted parameters.
theorem certified_success_source_meaning (src : List UInt8) (w : Work)
    (hc : certify src w = true) (cap a b : Int)
    (ha : inDomain cap a) (hb : inDomain cap b)
    (budget atPoll : Nat) (v : Int) (st : State)
    (hr : run cap a b w budget atPoll = .ok v st) :
    ∃ shape, src = render shape ∧ v = shapeMeaning a b shape ∧ inDomain cap v := by
  obtain ⟨shape,hs,hw⟩ := certificate_sound src w hc
  obtain ⟨hm,hd⟩ := invocation_success_exact cap a b ha hb w budget atPoll v st hr
  exact ⟨shape,hs,hm.trans (by rw [hw,model_body_meaning]),hd⟩

#print axioms atom_span
#print axioms term_span
#print axioms op_width
#print axioms body_span
#print axioms atom_meaning
#print axioms term_meaning
#print axioms body_meaning
#print axioms model_body_meaning
#print axioms invocation_success_exact
#print axioms certified_success_source_meaning

end SIC.FV1b

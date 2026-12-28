import FV1a
namespace SIC.FV1a

-- A second, non-governed interpretation of the mathematical denotation.
def meaning (a b : Int) : Expr → Int
  | .literal _ v => v
  | .ref _ .capacity => a
  | .ref _ .demand => b
  | .neg _ x => -(meaning a b x)
  | .binary _ op x y =>
    match op with
    | .add => meaning a b x + meaning a b y
    | .sub => meaning a b x - meaning a b y
    | .mul => meaning a b x * meaning a b y

theorem bind_success_inversion (r : Run α) (k : α → Run β)
    (s t : State) (v : β) (h : bindRun r k s = .ok v t) :
    ∃ a u, r s = .ok a u ∧ k a u = .ok v t := by
  unfold bindRun at h
  cases hr : r s with
  | ok a u =>
    simp [hr] at h
    exact ⟨a,u,rfl,h⟩
  | failed why u => simp [hr] at h

theorem checked_success_inversion (cap z : Int) (sp : Span) (s t : State) (v : Int)
    (h : checked cap sp z s = .ok v t) : v = z ∧ inDomain cap v := by
  by_cases hz : inDomain cap z
  · simp [checked,hz] at h
    rcases h with ⟨hval,_⟩
    subst v
    exact ⟨rfl,hz⟩
  · simp [checked,hz,refuse] at h

-- For every expression in this independently typed subset, given ordinary,
-- admitted bound-valid references, a successful modeled evaluation has the
-- exact mathematical denotation and lies in the INTEGER magnitude domain.
-- It does not imply totality: checked intermediate results may still refuse.
theorem expression_success_exact_domain (cap a b : Int)
    (ha : inDomain cap a) (hb : inDomain cap b) (e : Expr)
    (s t : State) (v : Int) (h : eval cap a b e s = .ok v t) :
    v = meaning a b e ∧ inDomain cap v := by
  induction e generalizing s t v with
  | literal sp n =>
    simp only [eval] at h
    obtain ⟨_,u,_,hr⟩ := bind_success_inversion _ _ _ _ _ h
    simpa [meaning] using checked_success_inversion _ _ _ _ _ _ hr
  | ref sp param =>
    simp only [eval] at h
    obtain ⟨_,u,_,hr⟩ := bind_success_inversion _ _ _ _ _ h
    cases param with
    | capacity =>
      simp [pureRun] at hr
      rcases hr with ⟨hv,_⟩
      subst v
      exact ⟨rfl,ha⟩
    | demand =>
      simp [pureRun] at hr
      rcases hr with ⟨hv,_⟩
      subst v
      exact ⟨rfl,hb⟩
  | neg sp child ih =>
    simp only [eval] at h
    obtain ⟨_,u,_,hr⟩ := bind_success_inversion _ _ _ _ _ h
    obtain ⟨x,w,hchild,hr'⟩ := bind_success_inversion _ _ _ _ _ hr
    obtain ⟨hx,_⟩ := ih _ _ _ hchild
    obtain ⟨hv,hvdom⟩ := checked_success_inversion _ _ _ _ _ _ hr'
    exact ⟨by simpa [meaning,hx] using hv,hvdom⟩
  | binary sp op left right ihl ihr =>
    simp only [eval] at h
    obtain ⟨_,u,_,hr⟩ := bind_success_inversion _ _ _ _ _ h
    obtain ⟨x,w,hl,hr'⟩ := bind_success_inversion _ _ _ _ _ hr
    obtain ⟨y,k,hy,hr''⟩ := bind_success_inversion _ _ _ _ _ hr'
    obtain ⟨hx,_⟩ := ihl _ _ _ hl
    obtain ⟨hyv,_⟩ := ihr _ _ _ hy
    obtain ⟨hv,hvdom⟩ := checked_success_inversion _ _ _ _ _ _ hr''
    exact ⟨by cases op <;> simpa [meaning,applyBinary,hx,hyv] using hv,hvdom⟩

theorem calibrate_cancel_during_capture (cap a b : Int) (budget : Nat)
    (h : inDomain cap (a-b)) (hb : 5 ≤ budget) :
    run cap a b calibrate budget 10 = .failed (.cancelled workSpan)
      {budget, cancelAt := 10, steps := 5, polls := 10,
       trace := preArithmeticTrace ++ [.math exprSpan (a-b),
         .poll (some returnSpan),.returned returnSpan (a-b),
         .poll (some workSpan),.refused (.cancelled workSpan)]} := by
  have h0 : 0 < budget := by omega
  have h1 : 1 < budget := by omega
  have h2 : 2 < budget := by omega
  have h3 : 3 < budget := by omega
  have h4 : 4 < budget := by omega
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,
    checked,applyBinary,h,h0,h1,h2,h3,h4,emit,preArithmeticTrace,refuse]

#print axioms bind_success_inversion
#print axioms checked_success_inversion
#print axioms expression_success_exact_domain
#print axioms calibrate_cancel_during_capture

end SIC.FV1a

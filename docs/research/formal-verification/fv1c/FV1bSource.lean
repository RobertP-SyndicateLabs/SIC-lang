import FV1a
import Init.Data.List.SplitOn.Lemmas
namespace SIC.FV1b
open SIC.FV1a
set_option maxRecDepth 12000
set_option maxHeartbeats 1500000

/- A strict, fixed-envelope byte language for FirstLight Calibrate.
   A refusal here means outside this witness language, NOT a SIC CHECK error.
   All source bytes, including the unchanged MAIN, must match the envelope.
   No claim about arbitrary SIC source, lexical normalization or admission. -/
def bytes (s : String) : List UInt8 := s.toUTF8.data.toList
def pre : List UInt8 := bytes "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL FirstLight.\nMODE CHANT.\nPROFILE CIVIL.\n\nWORK Calibrate\n    WITH SIGIL capacity AS INTEGER,\n         SIGIL demand AS INTEGER\n    MUST YIELD INTEGER:\n\n    BESTOW "
def post : List UInt8 := bytes "\n\nCEASE WORK.\n\nWORK MAIN:\n\n    SIGIL capacity BE 120\n    SIGIL demand BE 85\n\n    SUMMON WORK Calibrate\n        WITH SIGIL capacity, SIGIL demand\n        TO YIELD SIGIL reserve\n\n    DISCERN reserve IS AT LEAST 10:\n\n        SAY: \"The core is stable.\"\n        SAY: reserve\n\n    OTHERWISE:\n\n        RAISE OMEN \"insufficient_capacity\"\n\n    CEASE DISCERN\n\nCEASE WORK.\n"
inductive Atom where
  | capacity | demand | zero | one | seven | nine
  deriving Repr, DecidableEq
inductive Term where
  | pos (a : Atom)
  | neg (a : Atom)
  deriving Repr, DecidableEq
inductive Op where | plus | minus | times
  deriving Repr, DecidableEq
inductive Shape where
  | single (t : Term)
  | binary (l : Term) (o : Op) (r : Term)
  deriving Repr, DecidableEq

def atomBytes : Atom → List UInt8
  | .capacity => bytes "capacity"
  | .demand => bytes "demand"
  | .zero => bytes "0"
  | .one => bytes "1"
  | .seven => bytes "7"
  | .nine => bytes "9"

def termBytes : Term → List UInt8
  | .pos a => atomBytes a
  | .neg a => 45 :: atomBytes a

def opBytes : Op → List UInt8
  | .plus => [43]
  | .minus => [45]
  | .times => [42]

def tokens : Shape → List (List UInt8)
  | .single t => [termBytes t]
  | .binary l o r => [termBytes l, opBytes o, termBytes r]

def renderBody (s : Shape) := ([32] : List UInt8).intercalate (tokens s)
def render (s : Shape) := pre ++ renderBody s ++ post

-- A reader, not an enumeration of complete manuscripts.
def parseAtom (b : List UInt8) : Option Atom :=
  if b = bytes "capacity" then some .capacity
  else if b = bytes "demand" then some .demand
  else if b = [48] then some .zero
  else if b = [49] then some .one
  else if b = [55] then some .seven
  else if b = [57] then some .nine
  else none

def parseTerm (b : List UInt8) : Option Term :=
  if b.head? = some 45 then (parseAtom b.tail).map .neg
  else (parseAtom b).map .pos

def parseOp (b : List UInt8) : Option Op :=
  if b = [43] then some .plus
  else if b = [45] then some .minus
  else if b = [42] then some .times
  else none

def parseTokens : List (List UInt8) → Option Shape
  | [t] => (parseTerm t).map .single
  | [l,o,r] => do
      let x ← parseTerm l
      let y ← parseOp o
      let z ← parseTerm r
      pure (.binary x y z)
  | _ => none

def bodyPart (src : List UInt8) : List UInt8 :=
  (src.drop pre.length).take (src.length - pre.length - post.length)

def decode (src : List UInt8) : Option Shape := do
  let s ← parseTokens ((bodyPart src).splitOn 32)
  if src = render s then some s else none

theorem atoms_roundtrip (a : Atom) : parseAtom (atomBytes a) = some a := by
  cases a <;> decide

theorem terms_roundtrip (t : Term) : parseTerm (termBytes t) = some t := by
  cases t with
  | pos a => cases a <;> decide
  | neg a => cases a <;> decide

theorem ops_roundtrip (o : Op) : parseOp (opBytes o) = some o := by
  cases o <;> decide

theorem token_roundtrip (s : Shape) : parseTokens (tokens s) = some s := by
  cases s with
  | single t => simp [tokens, parseTokens, terms_roundtrip]
  | binary l o r => simp [tokens, parseTokens, terms_roundtrip, ops_roundtrip]

theorem term_no_space (t : Term) : (32 : UInt8) ∉ termBytes t := by
  cases t with
  | pos a => cases a <;> decide
  | neg a => cases a <;> decide

theorem op_no_space (o : Op) : (32 : UInt8) ∉ opBytes o := by
  cases o <;> decide

theorem token_no_space (s : Shape) : ∀ b ∈ tokens s, (32 : UInt8) ∉ b := by
  cases s <;> simp [tokens, term_no_space, op_no_space]

theorem token_nonempty (s : Shape) : tokens s ≠ [] := by
  cases s <;> simp [tokens]

theorem body_roundtrip (s : Shape) : (renderBody s).splitOn 32 = tokens s := by
  exact List.splitOn_intercalate 32 (token_no_space s) (token_nonempty s)

theorem bodyPart_roundtrip (s : Shape) : bodyPart (render s) = renderBody s := by
  unfold bodyPart render
  rw [List.append_assoc, List.drop_left]
  simp [List.length_append]

attribute [irreducible] render

theorem decode_complete (s : Shape) : decode (render s) = some s := by
  simp [decode, bodyPart_roundtrip, body_roundtrip, token_roundtrip]

theorem decode_sound (src : List UInt8) (s : Shape) (h : decode src = some s) :
    src = render s := by
  unfold decode at h
  cases hp : parseTokens ((bodyPart src).splitOn 32) with
  | none => simp [hp] at h
  | some sh =>
    rw [hp] at h
    change (if src = render sh then some sh else none) = some s at h
    by_cases he : src = render sh
    · have hh : sh = s := Option.some.inj (by simpa only [if_pos he] using h)
      exact he.trans (congrArg render hh)
    · rw [if_neg he] at h
      nomatch h

theorem render_injective {s t : Shape} (h : render s = render t) : s = t := by
  have h' := congrArg decode h
  simp [decode_complete] at h'
  exact h'

theorem decode_iff (src : List UInt8) (s : Shape) :
    decode src = some s ↔ src = render s := by
  constructor
  · exact decode_sound src s
  · intro h
    rw [h, decode_complete]

-- Independently construct the typed AST of FV.1a with exact byte coordinates.
def atBody (start stop : Nat) : Span := span (206+start) 12 (12+start) (206+stop) 12 (12+stop)
def atomModel (a : Atom) (p : Nat) : Expr :=
  let s := atBody p (p + (atomBytes a).length)
  match a with
  | .capacity => .ref s .capacity
  | .demand => .ref s .demand
  | .zero => .literal s 0
  | .one => .literal s 1
  | .seven => .literal s 7
  | .nine => .literal s 9

def termModel (t : Term) (p : Nat) : Expr :=
  match t with
  | .pos a => atomModel a p
  | .neg a => .neg (atBody p (p + (termBytes t).length)) (atomModel a (p+1))

def opModel : Op → Binary
  | .plus => .add
  | .minus => .sub
  | .times => .mul

def bodyModel : Shape → Expr
  | .single t => termModel t 0
  | .binary l o r => .binary (atBody 0 ((termBytes l).length + 3 + (termBytes r).length))
      (opModel o) (termModel l 0) (termModel r ((termBytes l).length + 3))

def model (s : Shape) : Work :=
  let n := (renderBody s).length
  ⟨span 86 7 1 (219+n) 14 12, span 199 12 5 (206+n) 12 (12+n), bodyModel s⟩

deriving instance DecidableEq for SIC.FV1a.Expr
deriving instance DecidableEq for SIC.FV1a.Work

def certify (src : List UInt8) (w : Work) : Bool :=
  match decode src with
  | none => false
  | some s => decide (w = model s)

attribute [irreducible] model

theorem certificate_complete (s : Shape) : certify (render s) (model s) = true := by
  unfold certify
  rw [decode_complete]
  apply decide_eq_true
  rfl

theorem certificate_sound (src : List UInt8) (w : Work) (h : certify src w = true) :
    ∃ s, src = render s ∧ w = model s := by
  unfold certify at h
  cases hd : decode src with
  | none => simp [hd] at h
  | some s =>
    simp [hd] at h
    exact ⟨s, decode_sound src s hd, h⟩

theorem certificate_unique (src : List UInt8) (w v : Work)
    (hw : certify src w = true) (hv : certify src v = true) : w = v := by
  obtain ⟨s, hs, hws⟩ := certificate_sound src w hw
  obtain ⟨t, ht, hvt⟩ := certificate_sound src v hv
  have hst : s = t := render_injective (hs.symm.trans ht)
  rw [hws, hvt, hst]

def firstShape : Shape := .binary (.pos .capacity) .minus (.pos .demand)

theorem firstlight_model : model firstShape = calibrate := by unfold model; rfl
theorem firstlight_admission : certify (render firstShape) calibrate = true := by
  rw [← firstlight_model]
  exact certificate_complete firstShape

theorem firstlight_math (cap a b : Int) (budget : Nat)
    (h : inDomain cap (a-b)) (hb : 5 ≤ budget) :
    run cap a b (model firstShape) budget 0 = .ok (a-b)
      {budget, cancelAt := 0, steps := 5, polls := 10, trace := successTrace (a-b)} := by
  rw [firstlight_model]
  exact calibrate_success cap a b budget h hb

#print axioms atoms_roundtrip
#print axioms terms_roundtrip
#print axioms ops_roundtrip
#print axioms token_roundtrip
#print axioms term_no_space
#print axioms op_no_space
#print axioms token_no_space
#print axioms token_nonempty
#print axioms body_roundtrip
#print axioms bodyPart_roundtrip
#print axioms decode_complete
#print axioms decode_sound
#print axioms render_injective
#print axioms decode_iff
#print axioms certificate_complete
#print axioms certificate_sound
#print axioms certificate_unique
#print axioms firstlight_model
#print axioms firstlight_admission
#print axioms firstlight_math

end SIC.FV1b

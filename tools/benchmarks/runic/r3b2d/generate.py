import pathlib,sys
w=pathlib.Path(sys.argv[1]);r=pathlib.Path(sys.argv[2])
lo=(r/'r2b/lowering.go.txt').read_text();a=lo.index('func r1VerifyOwned(');b=lo.index('func r1StructureEqual(',a);typedverify=lo[a:b].replace('func r1VerifyOwned(', 'func r3b2dVerifyTypedOwned(').replace('reflect.DeepEqual(want, p)','r3b2dPlanEqual(want, p)')
head='''package compiler
import("fmt";"github.com/RobertP-SyndicateLabs/SIC-lang/canonical")
// Compile-time conversion catches added/reordered plan fields that need review.
type r3b2dPlanShape struct {Parameters int; Slots int; Code []r1Node; Spans []canonical.Span; Source [32]byte; Work string}
var _ = r3b2dPlanShape(r1Plan{})
type r3b2dNodeShape struct{ Op r1Op; Slot, Target int; Literal string }; var _ = r3b2dNodeShape(r1Node{})
type r3b2dSpanShape struct{ Start, End canonical.Position }; var _ = r3b2dSpanShape(canonical.Span{})
type r3b2dPositionShape struct{ Offset, Line, Column int }; var _ = r3b2dPositionShape(canonical.Position{})
func r3b2dPlanEqual(a,b r1Plan) bool {
 if a.Parameters!=b.Parameters||a.Slots!=b.Slots||a.Source!=b.Source||a.Work!=b.Work{return false}
 if (a.Code==nil)!=(b.Code==nil)||(a.Spans==nil)!=(b.Spans==nil)||len(a.Code)!=len(b.Code)||len(a.Spans)!=len(b.Spans){return false}
 for i,n:=range a.Code{if n!=b.Code[i]{return false}}
 for i,s:=range a.Spans{if s!=b.Spans[i]{return false}}
 return true
}
'''
direct=(r/'r3b2a/direct.go.txt').read_text();a=direct.index('func r3b2VerifyOwnedDirect(');b=direct.index('func r3b2Full(',a);verify=direct[a:b]
exact=(r/'r3b2b/exact.go.txt').read_text();a=exact.index('func r3b2bFull(');b=exact.index('// Count only syntax',a);full=exact[a:b]
for name,old,new in [('Typed','r1VerifyOwned','r3b2dVerifyTypedOwned'),('Width','r1Structural','r3b2dWidthStructural'),('Compact','r1Structural','r2dCompactStructural')]:
 vn='r3b2dVerify'+name;fn='r3b2dFull'+name
 head+=verify.replace('r3b2VerifyOwnedDirect',vn).replace(old+'(',new+'(')
 head+=full.replace('r3b2bFull',fn).replace('r3b2VerifyOwnedDirect',vn)
(w/'r3b2d_verify_test.go').write_text(head+typedverify)
compact=(r/'r2d2/compact.go.txt').read_text();(w/'r3b2d_fixed_test.go').write_text(compact)
s=compact.replace('r2dCompactStructural','r3b2dWidthStructural').replace('"reflect"','"reflect"\n"slices"')
a=s.index('\t// Each slot is represented by one bit.');b=s.index('\treturns := 0',a)
s=s[:a]+''' // Width-adaptive contiguous predecessor masks; all slot/PC bounds
 // and ordered source obligations were checked above. Per-row masks
 // never alias scratch. Zero-width rows are valid for a zero-slot plan.
 type state struct { depth,mutation int; cond,history,present bool }
 words:=(p.Slots+63)/64
 states:=make([]state,len(p.Code)+1)
 masks:=make([]uint64,(len(p.Code)+1)*words)
 row:=func(pc int)[]uint64{return masks[pc*words:(pc+1)*words]}
 var tmp [8]uint64
 scratch:=tmp[:words]
 isLive:=func(slot int)bool{return scratch[slot>>6]&(uint64(1)<<uint(slot&63))!=0}
 setLive:=func(slot int){scratch[slot>>6]|=uint64(1)<<uint(slot&63)}
 clearLive:=func(slot int){scratch[slot>>6]&^=uint64(1)<<uint(slot&63)}
 states[0]=state{mutation:-1,present:true}
 for i:=0;i<p.Parameters;i++{setLive(i)}
 copy(row(0),scratch)
 merge:=func(pc int,s state)error{
  old:=&states[pc]
  if old.present {
   if old.depth!=s.depth||old.cond!=s.cond||old.history!=s.history||old.mutation!=s.mutation{return bad("inconsistent join")}
   if !slices.Equal(row(pc),scratch){return bad("inconsistent live bindings at join")}
  }else{*old=s;copy(row(pc),scratch)}
  return nil
 }
'''+s[b:]
def rep(a,b,n):
 global s
 assert s.count(a)==n,(a,s.count(a));s=s.replace(a,b)
rep('s := states[pc]','s := states[pc]\n copy(scratch,row(pc))',1)
rep('isLive(&s, n.Slot)','isLive(n.Slot)',4)
rep('setLive(&s, n.Slot)','setLive(n.Slot)',1)
rep('clearLive(&s, i)','clearLive(i)',1)
rep('states[n.Target] != s','states[n.Target] != s || !slices.Equal(row(n.Target),scratch)',1)
(w/'r3b2d_width_test.go').write_text(s)
q=(r/'r2d2/qualification.go.txt').read_text();a='if old != new {';assert q.count(a)==1;q=q.replace(a,'if old != r2d2Error(r3b2dWidthStructural(src,m,p)) {t.Fatalf("width verifier drift: old %q adaptive %q",old,r2d2Error(r3b2dWidthStructural(src,m,p)))}\n'+a)
a='func TestR2D2QualificationConcurrent';i=q.index(a);q=q[:i]+q[i:].replace('r2dCompactStructural(', 'r3b2dWidthStructural(');(w/'r3b2d_structural_qualification_test.go').write_text(q)

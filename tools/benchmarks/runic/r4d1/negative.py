from pathlib import Path
import sys
root=Path(sys.argv[1])/'compiler';mode=sys.argv[2]
if mode=='guard':
 p=root/'canonical_bridge.go';x='v != nil && v.eligible(arguments)';y='v != nil && (v.eligible(arguments) || v.plan.r4cCode != nil)'
else:
 p=root/'r4d1_reuse_test.go'
 if mode=='exact-source':x='e.id.source == id.source && ';y=''
 elif mode=='exact-domain':x=' && slices.Equal(e.id.domain, id.domain)';y=''
 elif mode=='generation':x='e.plan == nil || e.revoked || e.generation != h.generation';y='e.plan == nil || e.revoked'
 else:raise ValueError(mode)
s=p.read_text();assert s.count(x)==(2 if mode=='generation' else 1),(mode,s.count(x));p.write_text(s.replace(x,y,1))

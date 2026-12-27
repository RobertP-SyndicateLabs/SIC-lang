#!/usr/bin/env python3
from pathlib import Path
import sys
root=Path(sys.argv[1]);a=Path(__file__).resolve().parent
p=root/'compiler/execution_lifetime.go';s=p.read_text();old='\treturn l.ctx.Err()';i=s.index(old)
p.write_text(s[:i]+'''\tif hook, ok := l.ctx.(interface { r4m0BeforePoll() }); ok {
\t\thook.r4m0BeforePoll()
\t}
'''+s[i:])
p=root/'compiler/r4c_trace_test.go';s=p.read_text();q=s[s.index('func r4c1TraceRun'):s.index('func TestR4C4TracePrefixes')]
q=q.replace('func r4c1TraceRun(', 'func r4m0TraceHandshake(',1)
assert q.count('api, events bool)')==1;q=q.replace('api, events bool)', 'api, events bool, ctx *r4m0HookContext)',1)
assert q.count('ctx := &previewPoll{Context: context.Background(), at: at}')==1;q=q.replace('ctx := &previewPoll{Context: context.Background(), at: at}','',1)
p.write_text(s+'\n'+q);(root/'compiler/r4m0_cancel_test.go').write_bytes((a/'cancel.go.txt').read_bytes())

"""Scratch-only linear trace and actual child binding/expiry witnesses."""
import pathlib,sys
d=pathlib.Path(sys.argv[1])
for fn in ('r1_differential_test.go','r3b1a_differential_test.go'):
 p=d/fn;s=p.read_text();a='var out bytes.Buffer';assert s.count(a)==1
 s=s.replace(a,a+'\n var traceBuffer bytes.Buffer')
 a='f.Trace += fmt.Sprintf("%s:%d:%d;", kind, span.Start.Offset, span.End.Offset)';assert s.count(a)==1
 s=s.replace(a,'fmt.Fprintf(&traceBuffer,"%s:%d:%d;",kind,span.Start.Offset,span.End.Offset)')
 a='f.Output = out.String()';assert s.count(a)==1
 s=s.replace(a,'f.Trace = traceBuffer.String()\n '+a)
 p.write_text(s)
p=d/'canonical_bridge.go';s=p.read_text()
a='\n}\n\nfunc (e *canonicalExecutor) reference(';assert s.count(a)==1
s=s.replace(a,'\n if e.r2SlotTrace != nil && name=="x" {entry,present,_:=readSigilBinding(frame.sigils,name); if present && entry.canonical!=nil {n,ok:=entry.canonical.asInteger(); if ok {e.r2SlotTrace("bind",2,true,n.String())}}}'+a)
a='''result := e.passage(
				instruction.Body,
				privateIterationStorage(frame, needsFrame, compactCapture, privateReads),
			)'''
assert s.count(a)==1
s=s.replace(a,'''loopFrame := privateIterationStorage(frame, needsFrame, compactCapture, privateReads)
            result := e.passage(instruction.Body,loopFrame)
            if e.r2SlotTrace != nil && loopFrame != frame {
                _, present, _ := readSigilBinding(loopFrame.sigils,"x")
                if present {
                    if _,_,exists := frame.resolve("x"); exists {panic("iteration local leaked into parent")}
                    e.r2SlotTrace("clear",2,false,"0")
                }
            }''')
p.write_text(s)

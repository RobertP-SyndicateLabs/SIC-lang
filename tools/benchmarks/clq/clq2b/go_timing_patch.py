import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
start=s.index('func (e *Engine) body()');end=s.index('func seed(',start)
body=s[start:end].replace('func (e *Engine) body()', 'func (e *Engine) bodyTiming()')
body=body.replace('e.X = e.B + 1','x := e.B + 1').replace('e.X','x')
for line in ['\n\t\t\te.Init = x','\n\t\t\te.Binds++','\n\t\t\te.Clears++']:
 assert body.count(line)==1,line
 body=body.replace(line,'')
start=s.index('func run(');end=s.index('func digest(',start)
run=s[start:end].replace('func run(', 'func runTiming(').replace('e.body()','e.bodyTiming()')
assert run!=s[start:end]
print('package main\nimport "math/big"\n'+body+run)

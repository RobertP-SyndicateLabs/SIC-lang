"""Retain every arithmetic ceiling/state check; avoid exception allocation."""
import pathlib,sys
w=pathlib.Path(sys.argv[1])
p=w/'python.py'
s=p.read_text();a=s.index('def run(');b=s.index('\nimport time',a)
s=s[:a]+'''def run(op,a,b):
    assert op=="addsub"
    z=a+b
    if z.bit_length()>65536:return "limit",a
    z=z-b
    if z.bit_length()>65536:return "limit",a
    return "ok",z
'''+s[b:]
(w/'python-status.py').write_text(s)
p=w/'node.js'
s=p.read_text();a=s.index('function run(');b=s.index('const cases=',a)
s=s[:a]+'''function run(op,a,b) {
 if(op!=="addsub")throw Error("op");
 let z=a+b;
 if(z>=upper||z<=lower)return ["limit",a];
 z=z-b;
 if(z>=upper||z<=lower)return ["limit",a];
 return ["ok",z];
}
'''+s[b:]
(w/'node-status.js').write_text(s)

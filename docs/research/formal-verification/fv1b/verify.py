"""Independent source, AST-coordinate and arithmetic recount, not the Lean checker."""
import collections,itertools,json,operator,pathlib,sys
root=pathlib.Path(sys.argv[1])
here=pathlib.Path(__file__).parent
raw=(here/'FirstLight.sic').read_bytes()
pre,post=raw[:206],raw[223:]
fixtures=[json.loads(x) for x in (root/'fixtures.jsonl').read_text().splitlines()]
rows=[x.split('\t') for x in (root/'go-admission.tsv').read_text().splitlines()]
certs=[x.split('\t') for x in (root/'lean-admissions.tsv').read_text().splitlines()]
assert len(fixtures)==len(rows)==len(certs)==1050
def span(src,a,b):
    def pos(x):return [x,src[:x].count(b'\n')+1,x-src.rfind(b'\n',0,x)]
    return ','.join(map(str,pos(a)+pos(b)))
def term(src,t,p):
    if t.startswith(b'-'):
        n,f=term(src,t[1:],p+1)
        return ['n,'+span(src,p,p+len(t))+',-']+n,lambda a,b:-f(a,b)
    if t==b'capacity':tag,f='r',lambda a,b:a
    elif t==b'demand':tag,f='r',lambda a,b:b
    else:tag,f='i',lambda a,b:int(t)
    return [tag+','+span(src,p,p+len(t))+','+t.decode()],f
known={}
outside=collections.Counter()
for fixture,actual,cert in zip(fixtures,rows,certs,strict=True):
    id,h,status,descriptor,want=actual
    assert (id,h,want)==(fixture['id'],fixture['source'],str(fixture['admit']).lower())
    assert cert==[id,want,want,status]
    src=bytes.fromhex(h)
    if want=='false':
        outside[status]+=1
        continue
    assert status=='projected' and src.startswith(pre) and src.endswith(post)
    body=src[len(pre):-len(post)]
    toks=body.split(b' ')
    left,lf=term(src,toks[0],len(pre))
    if len(toks)==1: nd,f=left,lf
    else:
        assert len(toks)==3
        o={b'+':operator.add,b'-':operator.sub,b'*':operator.mul}[toks[1]]
        right,rf=term(src,toks[2],len(pre)+len(toks[0])+3)
        nd=['b,'+span(src,len(pre),len(pre)+len(body))+','+toks[1].decode()]+left+right
        f=lambda a,b,lf=lf,rf=rf,o=o:o(lf(a,b),rf(a,b))
    stop=len(pre)+len(body)
    workspan=span(src,src.index(b'WORK Calibrate'),src.index(b'CEASE WORK.')+len(b'CEASE WORK.'))
    bestowspan=span(src,src.index(b'BESTOW'),stop)
    assert descriptor=='|'.join([workspan,bestowspan]+nd),id
    known[id]=f
assert len(known)==444 and len(outside)==3
assert (root/'go-run.tsv').read_bytes()==(root/'lean-run.tsv').read_bytes()
status_counts=collections.Counter(); count=0
for ln in (root/'go-run.tsv').read_text().splitlines():
    id,a,b,budget,at,status,value,steps,polls=ln.split('\t')
    assert id in known
    if status=='ok': assert int(value)==known[id](int(a),int(b))
    else: assert value==''
    status_counts[status.split('@')[0]]+=1; count+=1
assert count==9324
print('FV1B_INDEPENDENT_RECOUNT_PASS',len(known),'actual byte-coordinate ASTs;',sum(outside.values()),'outside;',dict(outside))
print('FV1B_INDEPENDENT_EXECUTION_ROWS',count,dict(status_counts))

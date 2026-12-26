import json,sys,hashlib,subprocess
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'clq2b'))
from python import cases
CAUSES={0:('',''),1:('C1-R018','context canceled'),2:('C1-R001','execution step limit exceeded'),3:('C1-R001','INTEGER resource ceiling exceeded')}
def digest(v):return hashlib.sha256(v.encode()).hexdigest() if v else ''
def project(line,s):
 f=line.rstrip('\n').split('\t');assert len(f)==14,f
 name,n,budget,at,steps,polls,status,site,a,b,v,init,binds,clears=f
 assert (name,int(n))==(s['Name'],s['N'])
 d,c=CAUSES[int(status)]
 return dict(Name=name,N=int(n),Budget=int(budget),At=int(at),Steps=int(steps),Polls=int(polls),Calls=0,Code=d,Cause=c,Span=[0,0] if site=='-' else s['Roles'][site],LastA=digest(a),LastB=digest(b),Value=digest(v),Init=digest(init),Binds=int(binds),Clears=int(clears))
def qualification(spec_path,binary):
 spec=[json.loads(l) for l in open(spec_path)];q={(s['Name'],s['N']):s for s in spec};data=''.join(f'{s["Name"]} {s["N"]} {b} {a}\n' for s in spec for b,a in cases(s))
 p=subprocess.run([binary,'qualify'],input=data,text=True,capture_output=True,check=True)
 for line in p.stdout.splitlines():
  name,n=line.split('\t',2)[:2];print(json.dumps(project(line,q[name,int(n)])))
if __name__=='__main__':qualification(sys.argv[1],sys.argv[2])

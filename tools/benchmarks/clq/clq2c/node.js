const fs=require('node:fs'),crypto=require('node:crypto');
const upper=1n<<65536n,lower=-upper;
const names=['ledger','threshold','promotion','wide','ceiling'];
const inputs=(name,n)=>[name==='promotion'?(1n<<63n)-1n:name==='wide'?(1n<<1024n)-1n:name==='ceiling'?(1n<<65535n)-1n:2,n];
const digest=v=>v===null?'':crypto.createHash('sha256').update(String(v)).digest('hex');
class Writer {
 constructor(name,observe,mode=""){this.name=name;this.observe=observe;this.mode=mode;this.lines=[];this.wide=['promotion','wide','ceiling'].includes(name)}
 put(x){this.lines.push(x)}
 fail(k,c,d){return `return [steps,polls,0,${JSON.stringify(c)},${JSON.stringify(d)},r[${JSON.stringify(k)}],a,b,value,init,binds,clears];`}
 poll(k){this.put('polls++;');this.put('if(at && polls>=at){'+this.fail(k,'C1-R018','context canceled')+'}')}
 charge(k){this.poll(k);this.put('if(steps>=budget){'+this.fail(k,'C1-R001','execution step limit exceeded')+'}');this.put('steps++;')}
 root(k,binary=true){this.poll(k);this.charge(k);if(binary){this.charge(k+'L');this.charge(k+'R')}}
 checked(expr,k,wide){this.put('z='+expr+';');if(wide)this.put('if(z>=upper || z<=lower){'+this.fail(k,'C1-R001','INTEGER resource ceiling exceeded')+'}')}
 mutate(k,dest,expr){this.charge(k);this.root(k+'e');this.checked(expr,k+'e',dest==='a'&&this.wide);if(this.mode!=='skip-mutation')this.poll(k);this.put(dest+'=z;')}
 branch(k,expr){this.charge(k);this.poll(k+'c0');this.poll(k+'c0');this.root(k+'c0e');this.put('if('+expr+'){')}
 build(){let n=this.name;this.put('const r=s.Roles;let [a,b]=prepared;let steps=0,polls=0,binds=0,clears=0,value=null,init=null,z;');this.charge('work');this.charge('s0');this.put('while(true){');if(this.mode==='skip-false')this.put('if(b>0){');this.charge('s0');if(this.mode==='skip-false')this.put('}');this.poll('s0');this.root('s0e');this.put('if(b<=0)break;');
 if(n==='ledger'){this.mutate('s0b0','a','a+b');this.mutate('s0b1','b','b-1')}
 else if(n==='wide'||n==='promotion'){this.put('let delta;');this.mutate('s0b0','a','a+(delta=BigInt(b))');this.mutate('s0b1','a','a-delta');this.mutate('s0b2','b','b-1')}
 else if(n==='threshold'){this.charge('s0b0');this.root('s0b0e');this.checked('b+1','s0b0e',false);this.put('const x=z;');if(this.observe)this.put('init=x;binds++;');this.branch('s0b1','x>50');this.branch('s0b1c0b0','x>500');this.mutate('s0b1c0b0c0b0','a','a+x');this.put('}else{');this.mutate('s0b1c0b0c1b0','a','a-x');this.put('}}else{');this.mutate('s0b1c1b0','a','a+1');this.put('}');this.mutate('s0b2','b','b-1');if(this.observe)this.put('clears++;')}
 else this.mutate('s0b0','b','b-1');this.put('}');let k='s1';if(n==='ceiling'){this.mutate('s1','a','a+1n');this.mutate('s2','a','a*2n');k='s3'}this.charge(k);this.poll(k);this.root(k+'e',false);this.poll(k);this.put('value=a;return [steps,polls,0,"","",[0,0],a,b,value,init,binds,clears];');return this.lines.join('\n')}
}
const kernels={};for(const n of names)for(const observe of [true,false])for(const mode of ['', 'skip-mutation','skip-false'])kernels[n+observe+mode]=new Function('upper','lower','s','budget','at','prepared',new Writer(n,observe,mode).build()).bind(null,upper,lower);
function runRaw(s,budget,at,prepared=inputs(s.Name,s.N),observe=true,mode=""){if(!Number.isInteger(s.N)||s.N<0||s.N>10000)throw Error('domain');return kernels[s.Name+observe+mode](s,budget,at,prepared)}
function row(s,budget,at,x){return {Name:s.Name,N:s.N,Budget:budget,At:at,Steps:x[0],Polls:x[1],Calls:x[2],Code:x[3],Cause:x[4],Span:x[5],LastA:digest(x[6]),LastB:digest(x[7]),Value:digest(x[8]),Init:digest(x[9]),Binds:x[10],Clears:x[11]}}
function cases(s){let S=s.Steps+1,P=s.Polls+1;if(s.N<=1){let q=[];for(let b=0;b<=S;b++)for(let p=0;p<=P;p++)q.push([b,p]);return q}let q=[[0,0],[1,0],[Math.floor(S/2),0],[S-2,0],[S-1,0],[S,0],...[1,Math.floor(P/2),P-2,P-1,P].map(p=>[S,p]),[Math.floor(S/2),Math.floor(P/2)],[S-2,P-2]];return Array.from(new Map(q.map(x=>[x.join(','),x])).values())}
const readLines=p=>fs.readFileSync(p,'utf8').trim().split('\n').map(JSON.parse);
if(require.main===module){const mode=process.argv[2],spec=readLines(process.argv[3]);if(mode==='qualify'){for(const s of spec){const p=inputs(s.Name,s.N);for(const [b,a] of cases(s))console.log(JSON.stringify(row(s,b,a,runRaw(s,b,a,p,process.argv[4]!=='fast',process.argv[4]?.startsWith('skip-')?process.argv[4]:''))))}}
else if(mode==='timing'){const x=JSON.parse(fs.readFileSync(process.argv[4],'utf8')),s=spec.find(s=>s.Name===x.Name&&s.N===x.N),p=inputs(s.Name,s.N),raw=runRaw(s,x.Budget,x.At,p,true),observed=row(s,x.Budget,x.At,raw);for(const k of Object.keys(observed))if(JSON.stringify(observed[k])!==JSON.stringify(x[k]))throw Error('qualification '+k);const kernel=kernels[s.Name+false],call=()=>kernel(s,x.Budget,x.At,p),check=v=>{for(let i=0;i<5;i++)if(v[i]!==raw[i])throw Error('status');if(v[5][0]!==raw[5][0]||v[5][1]!==raw[5][1]||v[8]!==raw[8])throw Error('span/value')};let v=call();check(v);if(v[6]!==raw[6]||v[7]!==raw[7])throw Error('state');const batch=k=>{let st=process.hrtime.bigint();for(let i=0;i<k;i++)check(call());return process.hrtime.bigint()-st};let k=1;while(batch(k)<20000000n)k*=2;let st=process.hrtime.bigint();while(process.hrtime.bigint()-st<50000000n)batch(k);console.log('CLQ2B_RESULT',k,String(batch(k)))}else throw Error(mode)}

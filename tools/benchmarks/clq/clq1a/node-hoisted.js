"use strict";
const [name,ns,mode]=process.argv.slice(2); const n=Number(ns);
if(!Number.isInteger(n)||n<0||n>10000)throw Error("input");
const seed=1n<<1024n, limit=1n<<65536n, negativeLimit=-limit;
function counter(n){let i=0;while(i<n)i++;return i;}
function accum(n){let i=0,x=2;while(i<n){x+=i;i++;}return x;}
function conditional(n){let i=0,x=0,h=Math.floor(n/2);while(i<n){x=i<h?x+i:x-i;i++;}return x;}
function local(n){let i=0,x=2;while(i<n){let y=i+2;y++;x+=y;i++;}return x;}
function nested(n){let i=0,x=2;while(i<n){let j=0;while(j<3){if(j<2)x+=i+j;else x-=i*j;j++;}i++;}return x;}
function wide(n){let i=0,x=seed;while(i<n){let y=x+BigInt(i);x=y+1n;i++;}return x;}
function wideCeiling(n){let i=0,x=seed;while(i<n){let y=x+BigInt(i);if(y>=limit||y<=negativeLimit)throw Error("ceiling");x=y+1n;if(x>=limit||x<=negativeLimit)throw Error("ceiling");i++;}return x;}
const work={counter,accum,conditional,local,nested,wide:mode==="ceiling"?wideCeiling:wide}[name];
function oracle(n){
 const h=Math.floor(n/2);
 return {counter:n,accum:2+n*(n-1)/2,conditional:h*(h-1)-n*(n-1)/2,local:2+3*n+n*(n-1)/2,nested:2+n,wide:seed+BigInt(n*(n+1)/2)}[name];
}
const want=[oracle(n),oracle(n+1)];
function batch(k){const st=process.hrtime.bigint();for(let i=0;i<k;i++)if(work(n+(i&1))!==want[i&1])throw Error("result");return Number(process.hrtime.bigint()-st);}
batch(2);if(mode==="once"){console.log("CLQ_OK");process.exit();}
let k=1;while(batch(k)<8e6)k*=2;
// Explicit JIT warmup at calibrated invocation count.
let st=process.hrtime.bigint();while(process.hrtime.bigint()-st<50_000_000n)batch(k);
console.log("CLQ_RESULT",k,batch(k));

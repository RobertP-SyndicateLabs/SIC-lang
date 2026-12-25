const readline=require('readline');
const upper=1n<<65536n,lower=-upper;
const checked=v=>{if(v>=upper||v<=lower)throw new RangeError("limit");return v;};
function run(op,a,b){
 let x=a;
 try{
 switch(op){
 case "neg":x=checked(-x);break;
 case "add":x=checked(x+b);break;
 case "sub":x=checked(x-b);break;
 case "mul":x=checked(x*b);break;
 case "addsub":x=checked(checked(x+b)-b);break;
 case "mulsub":x=checked(checked(x*b)-x);break;
 case "two":x=checked(x+b);x=checked(x*b);break;
 default:throw new Error(op);
 }
 }catch(e){if(!(e instanceof RangeError)||e.message!=="limit")throw e;return ["limit",x]}
 return ["ok",x];
}
readline.createInterface({input:process.stdin,crlfDelay:Infinity}).on('line',line=>{
 const [id,op,a,b]=line.split('\t'); const [s,v]=run(op,BigInt(a),BigInt(b));
 console.log(id+'\t'+s+'\t'+v);
});

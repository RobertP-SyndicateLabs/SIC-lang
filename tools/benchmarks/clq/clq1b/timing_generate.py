"""Create temporary runners from qualified source, retaining actual check logic."""
import pathlib,sys
d=pathlib.Path(__file__).resolve().parent
w=pathlib.Path(sys.argv[1]);w.mkdir(exist_ok=True)
p=(d/'python.py').read_text().split('for line in sys.stdin:')[0]
(w/'python.py').write_text(p+'''
import time
cases=[]
for line in sys.stdin:
 i,o,a,b,s,x=line.rstrip().split("\\t");cases.append((o,int(a),int(b),s,int(x)))
def batch(k):
 start=time.perf_counter_ns()
 for i in range(k):
  o,a,b,s,x=cases[i%len(cases)];assert run(o,a,b)==(s,x)
 return time.perf_counter_ns()-start
k=len(cases)
while batch(k)<20_000_000:k*=2
print("CLQ1B_RESULT",k,batch(k))
''')
p=(d/'node.js').read_text().split('readline.createInterface')[0]
(w/'node.js').write_text(p+'''
const cases=[];
readline.createInterface({input:process.stdin,crlfDelay:Infinity}).on("line",line=>{
 const [id,o,a,b,s,x]=line.split("\\t");cases.push([o,BigInt(a),BigInt(b),s,BigInt(x)]);
}).on("close",()=>{
 function batch(k){
  const start=process.hrtime.bigint();
  for(let i=0;i<k;i++){
   const [o,a,b,s,x]=cases[i%cases.length];const [got,v]=run(o,a,b);
   if(got!==s||v!==x)throw Error("oracle");
  }
  return Number(process.hrtime.bigint()-start);
 }
 let k=cases.length;
 while(batch(k)<20000000)k*=2;
 const start=process.hrtime.bigint();while(process.hrtime.bigint()-start<50000000n)batch(k);
 console.log("CLQ1B_RESULT",k,batch(k));
});
''')
p=(d/'external.go.txt').read_text().split('func main(){')[0].replace('"strings")','"strings";"time")')
(w/'external.go').write_text(p+'''
func main(){
 type item struct{op string;a,b,x *big.Int;s string}
 var items []item
 sc:=bufio.NewScanner(os.Stdin);sc.Buffer(make([]byte,65536),1<<20)
 for sc.Scan(){f:=strings.Split(sc.Text(),"\\t");items=append(items,item{f[1],num(f[2]),num(f[3]),num(f[5]),f[4]})}
 if sc.Err()!=nil{panic(sc.Err())}
 batch:=func(k int)int64{st:=time.Now();for i:=0;i<k;i++{v:=items[i%len(items)];s,x:=run(v.op,v.a,v.b);if s!=v.s||x.Cmp(v.x)!=0{panic("oracle")}};return time.Since(st).Nanoseconds()}
 k:=len(items);for batch(k)<20000000{k*=2};fmt.Println("CLQ1B_RESULT",k,batch(k))
}
''')
# Native uses its exact qualified ADD/SUB commit functions, retains per-call
# fresh mutable local, no decimal IO within interval.
p=(d/'native.c').read_text().split('int main(void){')[0]
(w/'native.c').write_text(p+'''
#include <time.h>
#include <stdint.h>
struct fixture {mpz_t a,b,x;int ok;};
static struct fixture cases[64];static int n;
static uint64_t now(void){struct timespec x;clock_gettime(CLOCK_MONOTONIC,&x);return ((uint64_t)x.tv_sec)*1000000000u+x.tv_nsec;}
static uint64_t batch(size_t k){
 uint64_t st=now();
 for(size_t i=0;i<k;i++){struct fixture *c=&cases[i%n];mpz_t x,z;mpz_inits(x,z,NULL);mpz_set(x,c->a);
 int ok=1;mpz_add(z,x,c->b);if(mpz_sizeinbase(z,2)>65536)ok=0;else{mpz_sub(z,z,c->b);ok=commit(x,z);}
 if(ok!=c->ok||mpz_cmp(x,c->x))abort();mpz_clears(x,z,NULL);}
 return now()-st;
}
int main(void){
 char *line=NULL;size_t cap=0;
 while(getline(&line,&cap,stdin)>=0){
 if(n>=64)abort();
 char *id=strtok(line,"\\t"),*op=strtok(NULL,"\\t"),*a=strtok(NULL,"\\t"),*b=strtok(NULL,"\\t"),*s=strtok(NULL,"\\t"),*x=strtok(NULL,"\\t\\n");
 if(!id||!op||strcmp(op,"addsub")||!a||!b||!s||!x)abort();
 struct fixture *c=&cases[n++];mpz_inits(c->a,c->b,c->x,NULL);
 if(mpz_set_str(c->a,a,10)||mpz_set_str(c->b,b,10)||mpz_set_str(c->x,x,10))abort();c->ok=!strcmp(s,"ok");
 }
 free(line);if(n==0)abort();size_t k=n;while(batch(k)<20000000)k*=2;
 printf("CLQ1B_RESULT %zu %llu\\n",k,(unsigned long long)batch(k));
 for(int i=0;i<n;i++)mpz_clears(cases[i].a,cases[i].b,cases[i].x,NULL);
}
''')

#define _POSIX_C_SOURCE 200809L
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <inttypes.h>
#include <string.h>
#include <time.h>
#include <gmp.h>
#ifndef OBSERVE
#define OBSERVE 1
#endif
enum {LEDGER,THRESHOLD,PROMOTION,WIDE,CEILING};
static const char*names[]={"ledger","threshold","promotion","wide","ceiling"};
typedef struct {mpz_t seed,a,z,want;int kind,n,wide;} Workspace;
typedef struct {int steps,polls,status,binds,clears;const char*site;int64_t a,b,init;} Outcome;
static int kind(const char*s){for(int i=0;i<5;i++)if(!strcmp(s,names[i]))return i;abort();}
static void init(Workspace*w,const char*name,int n){if(n<0||n>10000)abort();w->kind=kind(name);w->n=n;w->wide=w->kind>=PROMOTION;mpz_inits(w->seed,w->a,w->z,w->want,NULL);if(w->wide){unsigned bits=w->kind==PROMOTION?63:w->kind==WIDE?1024:65535;mpz_set_ui(w->seed,1);mpz_mul_2exp(w->seed,w->seed,bits);mpz_sub_ui(w->seed,w->seed,1);}}
static void destroy(Workspace*w){mpz_clears(w->seed,w->a,w->z,w->want,NULL);}
#define FAIL(K,C) do{r.status=(C);r.site=(K);goto done;}while(0)
#define POLL(K) do{++r.polls;if(at && r.polls>=at)FAIL(K,1);}while(0)
#define CHARGE(K) do{POLL(K);if(r.steps>=budget)FAIL(K,2);++r.steps;}while(0)
#define BINARY(K) do{POLL(K);CHARGE(K);CHARGE(K "L");CHARGE(K "R");}while(0)
#ifndef SKIP_MUTATION
#define SKIP_MUTATION 0
#endif
#ifndef SKIP_FALSE
#define SKIP_FALSE 0
#endif
#define ATOMIC(K,D,EXPR) do{CHARGE(K);BINARY(K "e");zsmall=(EXPR);if(!SKIP_MUTATION)POLL(K);D=zsmall;}while(0)
#define WIDE_MUT(K,EXPR) do{CHARGE(K);BINARY(K "e");EXPR;if(mpz_sizeinbase(w->z,2)>65536)FAIL(K "e",3);if(!SKIP_MUTATION)POLL(K);mpz_swap(w->a,w->z);}while(0)
#define BRANCH(K) do{CHARGE(K);POLL(K "c0");POLL(K "c0");BINARY(K "c0e");}while(0)
#define RETURN(K) do{CHARGE(K);POLL(K);POLL(K "e");CHARGE(K "e");POLL(K);}while(0)
__attribute__((noipa)) static Outcome run(Workspace*w,int budget,int at){Outcome r={0,0,0,0,0,"-",2,w->n,0};int64_t zsmall=0;if(w->wide)mpz_set(w->a,w->seed);CHARGE("work");CHARGE("s0");while(1){if(!SKIP_FALSE||r.b>0)CHARGE("s0");POLL("s0");BINARY("s0e");if(r.b<=0)break;switch(w->kind){
 case LEDGER:ATOMIC("s0b0",r.a,r.a+r.b);ATOMIC("s0b1",r.b,r.b-1);break;
 case THRESHOLD:{CHARGE("s0b0");BINARY("s0b0e");int64_t x=r.b+1;if(OBSERVE){r.init=x;++r.binds;}BRANCH("s0b1");if(x>50){BRANCH("s0b1c0b0");if(x>500){ATOMIC("s0b1c0b0c0b0",r.a,r.a+x);}else{ATOMIC("s0b1c0b0c1b0",r.a,r.a-x);}}else{ATOMIC("s0b1c1b0",r.a,r.a+1);}ATOMIC("s0b2",r.b,r.b-1);if(OBSERVE)++r.clears;break;}
 case PROMOTION:case WIDE:WIDE_MUT("s0b0",mpz_add_ui(w->z,w->a,(unsigned long)r.b));WIDE_MUT("s0b1",mpz_sub_ui(w->z,w->a,(unsigned long)r.b));ATOMIC("s0b2",r.b,r.b-1);break;
 case CEILING:ATOMIC("s0b0",r.b,r.b-1);break;
 default:abort();}}
 if(w->kind==CEILING){WIDE_MUT("s1",mpz_add_ui(w->z,w->a,1));WIDE_MUT("s2",mpz_mul_ui(w->z,w->a,2));RETURN("s3");}else{RETURN("s1");}
 done:return r;}
static void showa(Workspace*w,Outcome*r){if(w->wide)mpz_out_str(stdout,10,w->a);else printf("%" PRId64,r->a);}
static void show(Workspace*w,Outcome*r,int budget,int at){printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t",names[w->kind],w->n,budget,at,r->steps,r->polls,r->status,r->site);showa(w,r);printf("\t%" PRId64 "\t",r->b);if(!r->status)showa(w,r);putchar('\t');if(r->binds)printf("%" PRId64,r->init);printf("\t%d\t%d\n",r->binds,r->clears);}
static uint64_t now(void){struct timespec t;if(clock_gettime(CLOCK_MONOTONIC,&t))abort();return (uint64_t)t.tv_sec*1000000000u+(uint64_t)t.tv_nsec;}
static uint64_t batch(Workspace*w,int budget,int at,Outcome want,uint64_t k,int freshScratch){uint64_t st=now();for(uint64_t i=0;i<k;i++){
 // The separate fresh-scratch lane retains only prepared seed and expected
 // result; its execution destinations are genuinely fresh on each call.
 if(freshScratch&&w->wide){mpz_clear(w->a);mpz_clear(w->z);mpz_init(w->a);mpz_init(w->z);}
 Outcome v=run(w,budget,at);
 if(v.steps!=want.steps||v.polls!=want.polls||v.status!=want.status||strcmp(v.site,want.site))abort();
 if(!v.status){if(w->wide){if(mpz_cmp(w->a,w->want))abort();}else if(v.a!=want.a)abort();}
 }return now()-st;}
int main(int argc,char**argv){if(argc<2)return 2;if(!strcmp(argv[1],"qualify")){char name[32];int n,budget,at;while(scanf("%31s%d%d%d",name,&n,&budget,&at)==4){Workspace w;init(&w,name,n);Outcome r=run(&w,budget,at);show(&w,&r,budget,at);destroy(&w);}if(!feof(stdin))return 2;return 0;}if(argc!=6||(strcmp(argv[1],"timing")&&strcmp(argv[1],"timing-fresh-scratch")))return 2;int freshScratch=!strcmp(argv[1],"timing-fresh-scratch");Workspace w;init(&w,argv[2],atoi(argv[3]));int budget=atoi(argv[4]),at=atoi(argv[5]);Outcome want=run(&w,budget,at);if(w.wide)mpz_set(w.want,w.a);printf("BASE\t");show(&w,&want,budget,at);uint64_t k=1;while(batch(&w,budget,at,want,k,freshScratch)<20000000u)k*=2;printf("CLQ2B_RESULT %" PRIu64 " %" PRIu64 "\n",k,batch(&w,budget,at,want,k,freshScratch));destroy(&w);return 0;}

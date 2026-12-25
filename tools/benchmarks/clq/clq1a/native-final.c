#define _POSIX_C_SOURCE 200809L
#include <stdint.h>
#include <inttypes.h>
#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include <time.h>
#include <gmp.h>
enum {COUNTER,ACCUM,COND,LOCAL,NESTED,WIDE};
static const char *names[]={"counter","accum","conditional","local","nested","wide"};
static int64_t now(void){struct timespec t;clock_gettime(CLOCK_MONOTONIC,&t);return (int64_t)t.tv_sec*1000000000+t.tv_nsec;}
/* Keep callable WORK boundary while allowing native optimization inside it. */
__attribute__((noipa)) static int64_t counter(int64_t n){int64_t i=0;while(i<n)i++;return i;}
__attribute__((noipa)) static int64_t accum(int64_t n){int64_t i=0,x=2;while(i<n){x+=i;i++;}return x;}
__attribute__((noipa)) static int64_t conditional(int64_t n){int64_t i=0,x=0,h=n/2;while(i<n){x=i<h?x+i:x-i;i++;}return x;}
__attribute__((noipa)) static int64_t local(int64_t n){int64_t i=0,x=2;while(i<n){int64_t y=i+2;y++;x+=y;i++;}return x;}
__attribute__((noipa)) static int64_t nested(int64_t n){int64_t i=0,x=2;while(i<n){for(int64_t j=0;j<3;j++){if(j<2)x+=i+j;else x-=i*j;}i++;}return x;}
static int64_t (*works[])(int64_t)={counter,accum,conditional,local,nested};
__attribute__((noipa)) static void wide(mpz_t x,const mpz_t seed,unsigned long n,int ceiling){
 mpz_set(x,seed);
 for(unsigned long i=0;i<n;i++){mpz_add_ui(x,x,i);if(ceiling&&mpz_sizeinbase(x,2)>65536)abort();mpz_add_ui(x,x,1);if(ceiling&&mpz_sizeinbase(x,2)>65536)abort();}
}
static int64_t expect(int name,int64_t n){int64_t h=n/2;switch(name){case COUNTER:return n;case ACCUM:return 2+n*(n-1)/2;case COND:return h*(h-1)-n*(n-1)/2;case LOCAL:return 2+3*n+n*(n-1)/2;case NESTED:return 2+n;default:abort();}}
static int64_t batch(int name,int64_t n,int ceiling,int64_t k,const int64_t *want,mpz_t *w,const mpz_t seed){
 int64_t st=now();
 int64_t (*work)(int64_t)=name==WIDE?NULL:works[name];
 for(int64_t i=0;i<k;i++){
  int j=i&1;
  if(name==WIDE){mpz_t x;mpz_init(x);wide(x,seed,(unsigned long)(n+j),ceiling);if(mpz_cmp(x,w[j]))abort();mpz_clear(x);}
  else if(work(n+j)!=want[j])abort();
 }
 return now()-st;
}
int main(int argc,char **argv){
 if(argc!=4)return 2;
 int name=0;while(name<6&&strcmp(names[name],argv[1]))name++;if(name==6)return 2;
 int64_t n=strtol(argv[2],NULL,10);if(n<0||n>10000)return 2;
 int ceiling=!strcmp(argv[3],"ceiling");
 int64_t want[2]={0,0};mpz_t seed,w[2];mpz_init_set_ui(seed,1);mpz_mul_2exp(seed,seed,1024);
 for(int j=0;j<2;j++){mpz_init(w[j]);if(name==WIDE)mpz_add_ui(w[j],seed,(unsigned long)((n+j)*(n+j+1)/2));else want[j]=expect(name,n+j);}
 batch(name,n,ceiling,2,want,w,seed);
 if(!strcmp(argv[3],"once"))puts("CLQ_OK");
 else{int64_t k=1;while(batch(name,n,ceiling,k,want,w,seed)<8000000)k*=2;printf("CLQ_RESULT %" PRId64 " %" PRId64 "\n",k,batch(name,n,ceiling,k,want,w,seed));}
 mpz_clear(seed);mpz_clear(w[0]);mpz_clear(w[1]);return 0;
}

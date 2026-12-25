#define _POSIX_C_SOURCE 200809L
#include <stdio.h>
#include <gmp.h>
#include <stdlib.h>
#include <string.h>
static int commit(mpz_t x,mpz_t z){if(mpz_sizeinbase(z,2)>65536)return 0;mpz_set(x,z);return 1;}
int main(void){
 char *line=NULL;size_t cap=0;
 mpz_t x,b,z;mpz_inits(x,b,z,NULL);
 while(getline(&line,&cap,stdin)>=0){
 char *id=strtok(line,"\t"),*op=strtok(NULL,"\t"),*a=strtok(NULL,"\t"),*bs=strtok(NULL,"\t");
 if(!id||!op||!a||!bs||mpz_set_str(x,a,10)||mpz_set_str(b,bs,10))abort();
 int ok=1;
 if(!strcmp(op,"neg")){mpz_neg(z,x);ok=commit(x,z);}
 else if(!strcmp(op,"add")){mpz_add(z,x,b);ok=commit(x,z);}
 else if(!strcmp(op,"sub")){mpz_sub(z,x,b);ok=commit(x,z);}
 else if(!strcmp(op,"mul")){mpz_mul(z,x,b);ok=commit(x,z);}
 else if(!strcmp(op,"addsub")){mpz_add(z,x,b);if(mpz_sizeinbase(z,2)>65536)ok=0;else{mpz_sub(z,z,b);ok=commit(x,z);}}
 else if(!strcmp(op,"mulsub")){mpz_mul(z,x,b);if(mpz_sizeinbase(z,2)>65536)ok=0;else{mpz_sub(z,z,x);ok=commit(x,z);}}
 else if(!strcmp(op,"two")){mpz_add(z,x,b);if(!(ok=commit(x,z))){}else{mpz_mul(z,x,b);ok=commit(x,z);}}
 else abort();
 printf("%s\t%s\t",id,ok?"ok":"limit");mpz_out_str(stdout,10,x);puts("");
 }
 free(line);mpz_clears(x,b,z,NULL);return 0;
}

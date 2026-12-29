// Isolated target contract interpreter, not SIC runtime or production backend.
package main
import("encoding/json";"os";"bufio";"math/big";"fmt")
type Op struct{ Kind string; Line int; Dest string; A string; B string; Operator string }
type Req struct{ Records []Op; Input int; Budget int; Cancel_at int }
type Outcome struct { Value string `json:"value"`; Code string `json:"code"`; Cause string `json:"cause"`; Source string `json:"source"`; Output string `json:"output"`; Steps int `json:"steps"`; Polls int `json:"polls"`; Calls int `json:"calls"`; Returned bool `json:"returned"`; Line int `json:"line"` }
func eval(r Req) (f Outcome) {
 m:=new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1),65536),big.NewInt(1)).String()
 inputs:=[][]string{{"-7","3","2"},{"7","-3","-2"},{"-7","-3","0"},{"7","0","3"},{"0","1","-1"},{"9223372036854775807","2","2"},{m,"2","2"},{"-"+m,"-1","1"}}
 v:=map[string]*big.Int{};for i,n:=range []string{"a","b","c"}{v[n],_=new(big.Int).SetString(inputs[r.Input][i],10)}
 fail:=func(code,cause string,line int){f.Code=code;f.Cause=cause;f.Line=line;if line>0{f.Source="cov2-witness.sic"}}
 for _,o:=range r.Records {switch o.Kind {case "poll","charge":f.Polls++;if r.Cancel_at>0 && f.Polls>=r.Cancel_at {c:="";if o.Line>0{c="C1-R018"};fail(c,"context canceled",o.Line);return};if o.Kind=="charge"{if f.Steps>=r.Budget{fail("C1-R001","execution step limit exceeded",o.Line);return};f.Steps++}
 case "calculate": x,y:=v[o.A],v[o.B];z:=new(big.Int);switch o.Operator {case "+":z.Add(x,y);case "-":z.Sub(x,y);case "*":z.Mul(x,y);case "/","%":if y.Sign()==0{fail("C1-R010","INTEGER division by zero",o.Line);return};if o.Operator=="/"{z.Quo(x,y)}else{z.Rem(x,y)};default:panic("invalid operator")};if z.BitLen()>65536{fail("C1-R001","INTEGER resource ceiling exceeded",o.Line);return};v[o.Dest]=z
 case "publish":f.Returned=true;f.Value=v[o.A].String()
 default:panic("unknown record")
 }}
 return
}
func main(){s:=bufio.NewScanner(os.Stdin);s.Buffer(make([]byte,4096),1<<20);e:=json.NewEncoder(os.Stdout);for s.Scan(){var r Req;if err:=json.Unmarshal(s.Bytes(),&r);err!=nil{panic(err)};if err:=e.Encode(eval(r));err!=nil{panic(err)}};if err:=s.Err();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}

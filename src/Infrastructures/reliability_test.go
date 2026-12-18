package infrastructures

import (
 "runtime"
 "context"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func envelope(content,finish string)string{b,_:=json.Marshal(map[string]any{"choices":[]any{map[string]any{"finish_reason":finish,"message":map[string]string{"content":content}}}});return string(b)}
func TestDecodeProposalStrict(t *testing.T){
 good:=`{"steps":[{"script":"df -h","explanation":"Disk space"}],"checks":[{"kind":"command","target":"df"}],"verification_explanation":"Check executable"}`
 if p,e:=decodeProposal(strings.NewReader(envelope(good,"stop")));e!=nil||len(p.Steps)!=1||len(p.Checks)!=1{t.Fatal(p,e)}
 for _,x:=range []string{envelope(good,"length"),envelope(good,""),envelope(`{"unexpected":"x"}`,"stop"),envelope(good+" {}","stop"),envelope(good,"stop")+" {}"}{if _,e:=decodeProposal(strings.NewReader(x));e==nil{t.Fatal("accepted invalid response")}}
}
func TestRealTypedFileAndCommandChecks(t *testing.T){
 p:=filepath.Join(t.TempDir(),"file");c:=Checker{};ctx:=context.Background()
 if r:=c.Check(ctx,domains.Check{Kind:"file",Target:p});r.Exit==0{t.Fatal("missing file passed")}
 if e:=os.WriteFile(p,nil,0600);e!=nil{t.Fatal(e)}
 if r:=c.Check(ctx,domains.Check{Kind:"nonempty_file",Target:p});r.Exit==0{t.Fatal("empty file passed")}
 if e:=os.WriteFile(p,[]byte("ok"),0600);e!=nil{t.Fatal(e)}
 for _,x:=range []domains.Check{{Kind:"nonempty_file",Target:p},{Kind:"command",Target:"bash"}}{if r:=c.Check(ctx,x);r.Exit!=0{t.Fatal(x,r)}}
 if r:=c.Check(ctx,domains.Check{Kind:"command",Target:"bash; false"});r.Exit==0{t.Fatal("invalid command passed")}
}
func TestRealShell(t *testing.T){
 if os.Geteuid()==0{t.Skip("requires non-root")}
 if runtime.GOOS=="windows"{t.Skip("POSIX shell script; dialects are covered by shell_dialect_test.go")}
 s:=Shell{Timeout:300*time.Millisecond};ctx:=context.Background()
 if r:=s.Run(ctx,"printf hello");r.Exit!=0||r.Output!="hello"{t.Fatal(r)}
 if r:=s.Run(ctx,"false");r.Exit==0{t.Fatal("failure lost")}
 if r:=s.Run(ctx,"if");r.Exit!=2{t.Fatal("syntax error lost",r)}
 if r:=s.Run(ctx,"sleep 20 & wait");r.Exit!=124{t.Fatal("timeout lost",r)}
}
// llama.cpp only accepts schema properties in declaration order. Plan keys keep
// the order the models were evaluated with (explanations before the content
// they explain); a research or recipe request names its tool before the query.
func TestProposalSchemaPropertyOrder(t *testing.T){
 b,e:=json.Marshal(proposalSchema());if e!=nil{t.Fatal(e)};s:=string(b);last:=-1
 for _,k:=range []string{`"checks":`,`"error_explanation":`,`"steps":`,`"tool":`,`"query":`,`"verification_explanation":`,`"verify":`}{
  i:=strings.Index(s,k);if i<0||strings.LastIndex(s,k)!=i||i<last{t.Fatalf("property %s out of order in %s",k,s)};last=i
 }
 if !strings.Contains(s,`"properties":{"explanation":{"type":"string"},"script":{"type":"string"}}`){t.Fatalf("step property order changed: %s",s)}
}
// Agent runs keep runtime errors but hide per-request llama.cpp logs; setup stays verbose.
func TestRuntimeArgumentsVerbosity(t *testing.T){
 quiet:=strings.Join(serverArgs("m:Q4",1234,"k",true,false)," ");verbose:=strings.Join(serverArgs("m:Q4",1234,"k",false,true)," ")
 if !strings.Contains(quiet,"--offline")||!strings.Contains(quiet,"-lv 1")||!strings.Contains(quiet,"--host 127.0.0.1 --port 1234 --api-key k"){t.Fatal(quiet)}
 if strings.Contains(verbose,"-lv")||strings.Contains(verbose,"--offline")||!strings.Contains(verbose,"-c 8192 --parallel 1"){t.Fatal(verbose)}
}
func TestAtomicModelSelection(t *testing.T){
 t.Setenv("XDG_CONFIG_HOME",t.TempDir())
 if e:=SaveModel("lite");e!=nil{t.Fatal(e)}
 if n,e:=SelectedModel();e!=nil||n!="lite"{t.Fatal(n,e)}
 if e:=SaveModel("nl2sh");e!=nil{t.Fatal(e)}
 if n,e:=SelectedModel();e!=nil||n!="nl2sh"{t.Fatal(n,e)}
 if e:=SaveModel("invalid");e==nil{t.Fatal("invalid model accepted")}
}
func TestRealModelDryRun(t *testing.T){
 name:=os.Getenv("INTELLI_REAL_MODEL");if name==""{t.Skip("opt-in real model test")}
 if IsPrivileged(){t.Fatal("real model test must not be root or Administrator")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 m,e:=StartModel(ctx,name);if e!=nil{t.Fatal(e)};defer m.Close()
 cases:=[]struct{goal,want string}{
  {"Show available root disk space using df -h /","df"},
  {"Mostrami la memoria RAM disponibile usando free -h","free"},
 }
 if runtime.GOOS=="windows"{cases=[]struct{goal,want string}{
  {"Show the current date using Get-Date","Get-Date"},
  {"Mostrami la versione di PowerShell usando $PSVersionTable.PSVersion","PSVersionTable"},
 }}
 for _,tc:=range cases{t.Run(tc.want,func(t *testing.T){
  reports:=[]string{}
  a:=business.Agent{Dialect:CurrentEnvironment().Execution,Inspector:Machine{},Model:m,Attempts:3,DryRun:true,Guided:true,Report:func(s string){reports=append(reports,s);t.Log(s)}}
  if e:=a.Run(ctx,tc.goal,"");e!=nil{t.Fatal(e)}
  found:=false;for _,r:=range reports{if strings.HasPrefix(r,"Step "){_,script,ok:=strings.Cut(r,"\n");if ok&&strings.Contains(script,tc.want){found=true}}}
  if !found{t.Fatal("expected diagnostic command was not planned")}
 })}
}

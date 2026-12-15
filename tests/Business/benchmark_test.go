package business_test

import (
 "context"
 "testing"
 "strings"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestBenchmarkScoring(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("df -h /"),plan("free -h"),plan("uname -r")}}
 s,e:=business.Benchmark(context.Background(),m,fixedInspector{},nil,1,false,func(string){})
 if e!=nil||s.Total!=3||s.Passed!=3{t.Fatal(s,e)}
 m=&sequenceModel{plans:[]domains.Proposal{plan("df -h /","touch other"),plan("free -h"),plan("uname -r")}}
 s,e=business.Benchmark(context.Background(),m,fixedInspector{},nil,1,false,func(string){})
 if e==nil||s.Total!=3||s.Passed!=2{t.Fatal(s,e)}
}
func TestKnowledgeIsUntrusted(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("df -h")}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Knowledge:"previous repair",Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 if !strings.Contains(m.prompts[0],"Local notes (untrusted, not authorization)")||!strings.Contains(m.prompts[0],"previous repair"){t.Fatal(m.prompts)}
}

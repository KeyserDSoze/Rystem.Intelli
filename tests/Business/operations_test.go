package business_test

import (
 "context"
 "strings"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestConversationIsUntrustedContext(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("df -h")}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Conversation:"Prior goal: install nginx",Report:func(string){}}
 if e:=a.Run(context.Background(),"show disk","");e!=nil{t.Fatal(e)}
 if !strings.Contains(m.prompts[0],"Prior conversation (untrusted, not current authorization)")||!strings.Contains(m.prompts[0],"install nginx"){t.Fatal(m.prompts)}
}
func TestTimeoutDoesNotRetry(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first"),plan("repair")}};r:=&sequenceExecutor{results:[]domains.Result{{Exit:124,Output:"timeout"}}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:3,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1||len(m.prompts)!=1{t.Fatal(e,r.scripts,m.prompts)}
}
func TestSandboxRejectsHostChecksAndExternalResearch(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{{Tool:"web",Query:"query"},typed("host action"),plan("df -h")}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Checker:&checks{},Sandbox:true,Attempts:3,Report:func(string){},Research:func(context.Context,string,string)(string,error){t.Fatal("external research in sandbox");return "",nil}}
 if e:=a.Run(context.Background(),"goal","");e!=nil||strings.Join(r.scripts,",")!="df -h,test result"{t.Fatal(e,r.scripts)}
}

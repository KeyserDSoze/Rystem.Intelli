package business_test

import (
 "context"
 "strings"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestAutomaticPolicy(t *testing.T){
 for _,s:=range []string{"df -h","free -h","uname -a"}{if business.ReviewRequired(s){t.Fatal("read-only denied",s)}}
 for _,s:=range []string{"df -h; touch x","df -h\nfalse","sudo apt install nodejs","curl example.com","$(id)","df -h > output","df -h && true","true","echo ok","df -h &","PATH=/tmp df -h"}{if !business.ReviewRequired(s){t.Fatal("unexpected unattended script",s)}}
}
func TestAutomaticReviewCannotBeBypassed(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("df -h","sudo apt install nodejs")}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,ReviewRequired:business.ReviewRequired,Report:func(string){},Approve:func(_,s string)bool{if s!="sudo apt install nodejs"{t.Fatal(s)};return false}}
 if e:=a.Run(context.Background(),"goal","");e==nil||strings.Join(r.scripts,",")!="df -h"{t.Fatal(e,r.scripts)}
}
type checks struct{calls int}
func(c *checks)Check(_ context.Context,x domains.Check)domains.Result{c.calls++;if c.calls==1{return domains.Result{Exit:1,Output:"package missing"}};return domains.Result{Output:"installed"}}
func typed(s string)domains.Proposal{return domains.Proposal{Steps:[]domains.Step{{Script:s,Explanation:"Step"}},Checks:[]domains.Check{{Kind:"package",Target:"nodejs"}},VerificationExplanation:"Package present",ErrorExplanation:"Missing package"}}
func TestTypedVerificationDrivesRepair(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{typed("first"),typed("repair")}};r:=&sequenceExecutor{};c:=&checks{};verified:=false
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Checker:c,Attempts:2,Report:func(string){},Verified:func(v bool){verified=v}}
 if e:=a.Run(context.Background(),"goal","");e!=nil||!verified||c.calls!=2||strings.Join(r.scripts,",")!="first,repair"||!strings.Contains(m.prompts[1],"package missing"){t.Fatal(e,r.scripts,c.calls,verified)}
}
func TestInvalidTypedCheckDoesNotExecute(t *testing.T){
 p:=typed("first");p.Checks[0].Target="nodejs; false";m:=&sequenceModel{plans:[]domains.Proposal{p}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Checker:&checks{},Attempts:1,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=0{t.Fatal(e,r.scripts)}
}
func TestShellVerificationReview(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{{Script:"df -h",Verify:"true"}}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,ReviewRequired:business.ReviewRequired,Report:func(string){},Approve:func(label,s string)bool{if label!="Verification"||s!="true"{t.Fatal(label,s)};return false}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1{t.Fatal(e,r.scripts)}
}

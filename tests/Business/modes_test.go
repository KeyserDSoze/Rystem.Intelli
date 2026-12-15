package business_test

import (
 "context"
 "fmt"
 "strings"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type sequenceModel struct{plans []domains.Proposal;prompts []string}
func(m *sequenceModel)Propose(_ context.Context,p string)(domains.Proposal,error){m.prompts=append(m.prompts,p);if len(m.prompts)>len(m.plans){return domains.Proposal{},fmt.Errorf("out of plans")};return m.plans[len(m.prompts)-1],nil}
type sequenceExecutor struct{scripts []string;results []domains.Result;cancel context.CancelFunc}
func(e *sequenceExecutor)Run(_ context.Context,s string)domains.Result{e.scripts=append(e.scripts,s);if e.cancel!=nil{e.cancel()};if len(e.scripts)<=len(e.results){return e.results[len(e.scripts)-1]};return domains.Result{}}
func plan(s ...string)domains.Proposal{p:=domains.Proposal{Verify:"test result",VerificationExplanation:"Check result",ErrorExplanation:"Dependency missing"};for _,x:=range s{p.Steps=append(p.Steps,domains.Step{Script:x,Explanation:"Run "+x})};return p}
func TestAutomaticStepsAndRepair(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first","broken","skip"),plan("repair","finish")}}
 r:=&sequenceExecutor{results:[]domains.Result{{},{Exit:1,Output:"missing dependency"}}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:3,Report:func(string){},Approve:func(string,string)bool{t.Fatal("automatic approval");return false},ConfirmRepair:func(string)bool{t.Fatal("automatic repair approval");return false},ConfirmGoal:func(string)bool{t.Fatal("automatic goal approval");return false}}
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 if got:=strings.Join(r.scripts,",");got!="first,broken,repair,finish,test result"{t.Fatal(got)}
 if !strings.Contains(m.prompts[1],"missing dependency"){t.Fatal("missing error feedback")}
}
func TestGuidedApprovalOrder(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("broken","skip"),plan("repair","finish")}}
 r:=&sequenceExecutor{results:[]domains.Result{{Exit:1,Output:"missing dependency"}}}
 events:=[]string{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:3,Guided:true,Report:func(s string){if strings.HasPrefix(s,"Failure diagnosis:"){events=append(events,"diagnosis")}},Approve:func(_ ,s string)bool{events=append(events,"approve "+s);return true},ConfirmRepair:func(string)bool{events=append(events,"repair?");return true},ConfirmGoal:func(string)bool{events=append(events,"goal?");return true}}
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 if got:=strings.Join(events,",");got!="approve broken,diagnosis,repair?,approve repair,approve finish,approve test result,goal?"{t.Fatal(got)}
}
func TestDeclineRepair(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("broken"),plan("repair")}};r:=&sequenceExecutor{results:[]domains.Result{{Exit:1,Output:"error"}}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:3,Guided:true,Report:func(string){},Approve:func(string,string)bool{return true},ConfirmRepair:func(string)bool{return false},ConfirmGoal:func(string)bool{return true}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1{t.Fatal(e,r.scripts)}
}
func TestVerificationFailureRepairs(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first"),plan("repair")}};r:=&sequenceExecutor{results:[]domains.Result{{},{Exit:1,Output:"service inactive"}}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:2,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e!=nil||len(r.scripts)!=4||!strings.Contains(m.prompts[1],"service inactive"){t.Fatal(e,r.scripts)}
}
func TestCancellationStopsRemainingSteps(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first","second")}};r:=&sequenceExecutor{cancel:cancel}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:2,Report:func(string){}}
 if e:=a.Run(ctx,"goal","");e==nil||len(r.scripts)!=1{t.Fatal(e,r.scripts)}
}
func TestGuidedMissingExplanationFailsClosed(t *testing.T){
 p:=plan("one");p.Steps[0].Explanation="";m:=&sequenceModel{plans:[]domains.Proposal{p}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,Guided:true,Report:func(string){},Approve:func(string,string)bool{return true},ConfirmRepair:func(string)bool{return true},ConfirmGoal:func(string)bool{return true}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=0{t.Fatal(e,r.scripts)}
}
func TestRepeatedPlanStops(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("broken"),plan("broken")}};r:=&sequenceExecutor{results:[]domains.Result{{Exit:1,Output:"error"}}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:3,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1{t.Fatal(e,r.scripts)}
}

func TestVerificationDeclined(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first")}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,Guided:true,Report:func(string){},Approve:func(label,s string)bool{return label!="Verification"},ConfirmRepair:func(string)bool{return true},ConfirmGoal:func(string)bool{t.Fatal("goal confirmed after denial");return false}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1{t.Fatal(e,r.scripts)}
}
func TestResearchDeclinedStops(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{{Tool:"man",Query:"systemctl"},plan("first")}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:2,Report:func(string){},Research:func(context.Context,string,string)(string,error){return "",domains.ErrDeclined}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=0||len(m.prompts)!=1{t.Fatal(e,r.scripts)}
}
func TestExhaustedFailureDiagnosisDoesNotExecute(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("broken"),{ErrorExplanation:"Dependency missing",Script:"must not run"}}};r:=&sequenceExecutor{results:[]domains.Result{{Exit:1,Output:"missing dependency"}}};reports:=[]string{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,Report:func(s string){reports=append(reports,s)}}
 if e:=a.Run(context.Background(),"goal","");e==nil||len(r.scripts)!=1||!strings.Contains(strings.Join(reports,"\n"),"Failure diagnosis: Dependency missing"){t.Fatal(e,r.scripts,reports)}
}
func TestGuidedDryRunDoesNotApproveOrExecute(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first","second")}};r:=&sequenceExecutor{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:1,Guided:true,DryRun:true,Report:func(string){},Approve:func(string,string)bool{t.Fatal("approval during dry run");return false}}
 if e:=a.Run(context.Background(),"goal","");e!=nil||len(r.scripts)!=0{t.Fatal(e,r.scripts)}
}

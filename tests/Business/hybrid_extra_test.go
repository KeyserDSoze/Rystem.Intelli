package business_test

import (
 "context"
 "fmt"
 "testing"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestModelRecipeSelectionAndNoFallback(t *testing.T){
 for _,kind:=range []string{"success","denied","unknown","after-failure","offline","sandbox"}{t.Run(kind,func(t *testing.T){
  p:=domains.Proposal{Tool:"recipe",Query:"node"};if kind=="unknown"{p.Query="../node"}
  plans:=[]domains.Proposal{p};r:=&sequenceExecutor{}
  if kind=="after-failure"{plans=[]domains.Proposal{plan("broken"),p};r.results=[]domains.Result{{Exit:1}}}
  m:=&sequenceModel{plans:plans};called:=0
  a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:2,Report:func(string){},Offline:kind=="offline",Sandbox:kind=="sandbox",Recipe:func(_ context.Context,name string)error{called++;if name!="node"{t.Fatal(name)};if kind=="denied"{return domains.ErrDeclined};return nil}}
  e:=a.Run(context.Background(),"goal","")
  if kind=="success"{if e!=nil||called!=1{t.Fatal(e,called)}}else if kind=="denied"{if e==nil||called!=1||len(m.prompts)!=1{t.Fatal(e,called)}}else if e==nil||called!=0{t.Fatal(e,called)}
 })}
}
func TestMonitorBoundedRepairAndCancellation(t *testing.T){
 for _,kind:=range []string{"healthy","repair","denied","unhealthy","cancel"}{t.Run(kind,func(t *testing.T){
  ctx,cancel:=context.WithCancel(context.Background());defer cancel();checks,repairs:=0,0
  check:=func(context.Context)error{checks++;if kind=="cancel"{cancel();return fmt.Errorf("cancel")};if kind=="healthy"||(kind=="repair"&&checks>1){return nil};return fmt.Errorf("not ready")}
  repair:=func(context.Context)error{repairs++;if kind=="denied"{return domains.ErrDeclined};return nil}
  e:=business.Monitor(ctx,5*time.Second,1,check,repair,func(string){})
  if (e==nil)!=(kind=="healthy"||kind=="repair"){t.Fatal(e)}
  if repairs>1||((kind=="healthy"||kind=="cancel")&&repairs!=0){t.Fatal(repairs)}
 })}
}

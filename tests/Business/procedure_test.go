package business_test

import (
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestProcedureValidation(t *testing.T){
 for _,tc:=range []struct{p domains.Procedure;ok bool}{
  {domains.Procedure{Name:"health",Recipes:[]string{"disk","memory"}},true},
  {domains.Procedure{Name:"../escape",Recipes:[]string{"disk"}},false},
  {domains.Procedure{Name:"health",Recipes:[]string{"disk","disk"}},false},
  {domains.Procedure{Name:"health",Recipes:[]string{"df -h /"}},false},
  {domains.Procedure{Name:"health",Recipes:[]string{"disk","memory","node","openchamber","openchamber-service"}},false},
  {domains.Procedure{Name:"health"},false},
 }{if (business.ValidateProcedure(tc.p)==nil)!=tc.ok{t.Errorf("unexpected validation: %+v",tc)}}
}
func TestGenericRestartGuard(t *testing.T){
 for _,name:=range []string{"-x.service","x*.service","../x.service","x.service;id","x","x.service\n"}{
  if business.ValidateServiceName(name)==nil{t.Errorf("accepted %q",name)}
 }
 for _,name:=range []string{"demo.service","demo@instance.service"}{if e:=business.ValidateServiceName(name);e!=nil{t.Fatal(e)}}
 state:=domains.ServiceState{ID:"demo.service",Load:"loaded",Active:"failed",Sub:"failed"}
 if e:=business.Restartable("demo.service",true,state);e!=nil{t.Fatal(e)}
 if business.Restartable("demo.service",false,state)==nil{t.Fatal("system restart accepted")}
 if business.Restartable("alias.service",true,state)==nil{t.Fatal("alias accepted")}
 for _,active:=range []string{"active","activating","deactivating","unknown",""}{
  s:=state;s.Active=active;if business.Restartable("demo.service",true,s)==nil{t.Errorf("accepted %s",active)}
 }
 s:=state;s.Load="not-found";if business.Restartable("demo.service",true,s)==nil{t.Fatal("unloaded unit")}
 s=state;s.ID="intelli-openchamber.service";if business.Restartable(s.ID,true,s)==nil{t.Fatal("managed unit bypass")}
}

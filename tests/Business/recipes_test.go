package business_test

import (
 "context"
 "fmt"
 "strings"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestRecipeDryRunAndPinning(t *testing.T){
 for _,name:=range business.RecipeNames(){p,e:=business.GetRecipe(name);if e!=nil{t.Fatal(e)};r:=&sequenceExecutor{};reports:=[]string{};pre:=0
 runner:=business.RecipeRunner{Executor:r,DryRun:true,Preflight:func(context.Context,string)error{pre++;return nil},Report:func(s string){reports=append(reports,s)},Approve:func(string,string)bool{t.Fatal("unexpected approval");return false}}
 if e=runner.Run(context.Background(),p);e!=nil||len(r.scripts)!=0||pre!=len(p.Steps)+1{t.Fatal(e,r.scripts,pre)}
 out:=strings.Join(reports,"\n");if business.RecipeNeedsNetwork(name)&&(!strings.Contains(out,"sha256sum")||!strings.Contains(out,"24.24.0")){t.Fatal("missing pinned Node")};if name=="openchamber-service"&&(!strings.Contains(out,"--host 127.0.0.1")||!strings.Contains(out,"systemctl --user")||!strings.Contains(out,"cmp -s")){t.Fatal("missing service controls")}
 }
 if _,e:=business.GetRecipe("../node");e==nil{t.Fatal("unknown accepted")}
}
func TestRecipePreflightDenialAndFailure(t *testing.T){
 p,_:=business.GetRecipe("openchamber")
 for _,kind:=range []string{"syntax","deny","step-deny","failure","success"}{t.Run(kind,func(t *testing.T){
 r:=&sequenceExecutor{};if kind=="failure"{r.results=[]domains.Result{{Exit:1}}};approvals:=0;checks:=0
 runner:=business.RecipeRunner{Executor:r,Guided:kind=="step-deny",Preflight:func(context.Context,string)error{checks++;if kind=="syntax"&&checks==2{return fmt.Errorf("bad syntax")};return nil},Report:func(string){},Approve:func(string,string)bool{approvals++;return kind!="deny"&&(kind!="step-deny"||approvals==1)}}
 e:=runner.Run(context.Background(),p);want:=0;switch kind{case "failure","step-deny":want=1;case "success":want=3}
 if len(r.scripts)!=want||(e==nil)!=(kind=="success"){t.Fatal(e,r.scripts)}
 })}
}

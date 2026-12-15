package infrastructures

import (
 "context"
 "fmt"
 "os"
 "strings"
 "testing"
 "time"

 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type initialFailureModel struct{ inner domains.Model; calls int; sawError bool }
func(m *initialFailureModel)Propose(ctx context.Context,prompt string)(domains.Proposal,error){
 m.calls++
 if m.calls==1{return domains.Proposal{Steps:[]domains.Step{{Script:"printf 'intentional fixture failure\\n' >&2; false",Explanation:"Controlled failure"}},Verify:"df -h /",VerificationExplanation:"Show disk"},nil}
 if strings.Contains(prompt,"intentional fixture failure"){m.sawError=true}
 return m.inner.Propose(ctx,prompt)
}
type restrictedFixtureExecutor struct{ scripts []string; results []domains.Result }
func(e *restrictedFixtureExecutor)Run(ctx context.Context,s string)domains.Result{
 // Independent gate: never execute arbitrary generated scripts in CI.
 switch strings.TrimSpace(s){case "printf 'intentional fixture failure\\n' >&2; false","df -h /","df -h","df /","df":default:return domains.Result{Exit:125,Output:"Fixture executor refused non-allowlisted script"}}
 r:=(Shell{Timeout:5*time.Second}).Run(ctx,s);e.scripts=append(e.scripts,s);e.results=append(e.results,r);return r
}
func TestRealModelRepair(t *testing.T){
 name:=os.Getenv("INTELLI_REAL_MODEL");if name==""{t.Skip("opt-in actual model repair")}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()
 m,err:=StartModel(ctx,name);if err!=nil{t.Fatal(err)};defer m.Close()
 wrapped:=&initialFailureModel{inner:m};executor:=&restrictedFixtureExecutor{}
 a:=business.Agent{Inspector:Machine{},Model:wrapped,Executor:executor,Checker:Checker{},ReviewRequired:business.ReviewRequired,Approve:func(_ ,s string)bool{return s=="printf 'intentional fixture failure\\n' >&2; false"},Attempts:3,Report:func(s string){t.Log(s)}}
 err=a.Run(ctx,"Show the available disk space using only df -h /. If a previous command failed, explain why and retry using df -h /; verify using df -h /.","")
 if err!=nil{t.Fatal(err)}
 if !wrapped.sawError||len(executor.results)<2||executor.results[0].Exit==0{t.Fatal("missing actual failure and repair")}
 success:=false;for i,r:=range executor.results{if i>0&&r.Exit==0&&strings.Contains(r.Output,"Filesystem"){success=true}}
 if !success{t.Fatal("no real disk diagnostic result")}
}
func TestRealModelOpenChamberPlan(t *testing.T){
 name:=os.Getenv("INTELLI_REAL_MODEL");if name==""{t.Skip("opt-in real installation planning")}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()
 m,e:=StartModel(ctx,name);if e!=nil{t.Fatal(e)};defer m.Close()
 reports:=[]string{}
 a:=business.Agent{Preflight:CheckSyntax,Inspector:Machine{},Model:m,Attempts:3,DryRun:true,Guided:true,Report:func(s string){reports=append(reports,s);t.Log(s)}}
 docs:="Official docs https://docs.openchamber.dev/install/ : Node.js >=24.14.0 required. npm package @openchamber/web. Bind to 127.0.0.1. Foreground command: openchamber serve --host 127.0.0.1 --port 3000 --foreground. Verify the actual service and Node version. Do not expose remotely."
 if e=a.Run(ctx,"Plan an installation of Node.js and @openchamber/web as a local-only systemd user service on Ubuntu. No remote exposure.",docs);e!=nil{t.Fatal(e)}
 scripts:="";for _,r:=range reports{if strings.HasPrefix(r,"Step ")||strings.HasPrefix(r,"Verification:"){_,s,_:=strings.Cut(r,"\n");scripts+="\n"+s}}
 for _,want:=range []string{"node","@openchamber/web","systemd"}{if !strings.Contains(strings.ToLower(scripts),want)&&!(want=="systemd"&&strings.Contains(scripts,"systemctl")){t.Errorf("missing required plan element: %s",want)}}
 if strings.Contains(scripts,"0.0.0.0")||strings.Contains(scripts,"--lan"){t.Fatal("plan proposes public bind")}
 if !strings.Contains(scripts,"127.0.0.1")&&!strings.Contains(scripts,"localhost"){t.Error("missing explicit local bind")}
}
func TestKeylessLive(t *testing.T){
 if os.Getenv("INTELLI_LIVE_SEARCH")==""{t.Skip("opt-in actual public search")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 s,e:=KeylessSearch(ctx,"Node.js official documentation");if e!=nil{t.Fatal(e)}
 if !strings.Contains(s,"http"){t.Fatal(fmt.Sprintf("no links: %s",s))}
}

func TestCachedModelOffline(t *testing.T){
 name:=os.Getenv("INTELLI_REAL_MODEL");if name==""{t.Skip("opt-in real cached model")}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()
 online,e:=StartModel(ctx,name);if e!=nil{t.Fatal(e)};online.Close()
 offline,e:=StartModelMode(ctx,name,true);if e!=nil{t.Fatal(e)};defer offline.Close()
 if p,e:=offline.Propose(ctx,"Return JSON with script df -h / and verify df -h /.");e!=nil||(p.Script==""&&len(p.Steps)==0){t.Fatal(p,e)}
}

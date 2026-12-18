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

func TestReviewRequiredPerDialect(t *testing.T){
 for _,c:=range []struct{d domains.Shell;s string;want bool}{
  {domains.ShellBash,"df -h",false},{domains.ShellBash,"Get-Date",true},
  {domains.ShellZsh,"sw_vers",false},{domains.ShellZsh,"sw_vers; rm -rf ~",true},
  {domains.ShellPowerShell,"get-date",false},{domains.ShellPowerShell," Get-Volume\n",false},{domains.ShellPowerShell,"Get-Volume; Remove-Item x",true},{domains.ShellPowerShell,"df -h",true},
  {domains.ShellCmd,"VER",false},{domains.ShellCmd,"ver & del x",true},{domains.ShellCmd,"Get-Date",true},
 }{if got:=business.ReviewRequiredFor(c.d,c.s);got!=c.want{t.Errorf("%s %q: got %v want %v",c.d,c.s,got,c.want)}}
}

func promptFor(t *testing.T,d domains.Shell)string{
 t.Helper()
 m:=&sequenceModel{plans:[]domains.Proposal{plan("first")}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Executor:&sequenceExecutor{},Attempts:1,DryRun:true,Dialect:d,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 return m.prompts[0]
}
func TestPromptDialect(t *testing.T){
 bash:=promptFor(t,"")
 if promptFor(t,domains.ShellBash)!=bash||!strings.Contains(bash,"independent Bash script")||!strings.Contains(bash,"Use native sudo only when necessary"){t.Fatal("Bash prompt must stay the benchmarked text")}
 ps:=promptFor(t,domains.ShellPowerShell)
 for _,want:=range []string{"independent PowerShell script","read-only PowerShell script","never runs as Administrator","running Windows service"}{if !strings.Contains(ps,want){t.Errorf("PowerShell prompt misses %q",want)}}
 for _,bad:=range []string{"Bash script","native sudo","systemd unit"}{if strings.Contains(ps,bad){t.Errorf("PowerShell prompt still says %q",bad)}}
 z:=promptFor(t,domains.ShellZsh)
 if !strings.Contains(z,"independent Zsh script")||!strings.Contains(z,"systemd unit"){t.Error("Zsh prompt wrong")}
}

func TestBenchmarkMeasuresEachDialectOnItsOwnCases(t *testing.T){
 for d,want:=range map[domains.Shell]string{domains.ShellPowerShell:"Get-PSDrive",domains.ShellZsh:"sw_vers",domains.ShellCmd:"whoami",domains.ShellBash:"df -h /"}{
  plans:=[]domains.Proposal{};for i:=0;i<20;i++{plans=append(plans,plan("echo nothing"))}
  m:=&sequenceModel{plans:plans};reports:=[]string{}
  score,_:=business.BenchmarkFor(context.Background(),d,m,fixedInspector{},func(context.Context,string)error{return nil},1,true,func(s string){reports=append(reports,s)})
  all:=strings.Join(reports,"\n")
  if score.Total==0||score.Passed!=0||!strings.Contains(all,want){t.Errorf("%s: %+v %s",d,score,all)}
  if d!=domains.ShellBash&&strings.Contains(all,"systemd"){t.Errorf("%s must not run the systemd plan",d)}
  if d==domains.ShellPowerShell&&!strings.Contains(m.prompts[0],"independent PowerShell script"){t.Error("benchmark prompt ignores the dialect")}
 }
}

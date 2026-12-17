package business_test

import (
 "context"
 "fmt"
 "strings"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

// summaryModel plans like sequenceModel and also streams a final answer.
type summaryModel struct{*sequenceModel;prompts2 []string;chunks []string;err error}
func(m *summaryModel)Summarize(_ context.Context,prompt string,emit func(string))error{
 m.prompts2=append(m.prompts2,prompt)
 for _,c:=range m.chunks{emit(c)}
 return m.err
}
type capableModel struct{*summaryModel;can bool}
func(m capableModel)CanSummarize()bool{return m.can}
func TestSummaryPendingIndicatorEndsBeforeFirstChunk(t *testing.T){
 for _,kind:=range []string{"ok","error","unsupported"}{t.Run(kind,func(t *testing.T){
  sm:=&summaryModel{sequenceModel:&sequenceModel{plans:[]domains.Proposal{plan("first")}},chunks:[]string{"answer"}}
  if kind=="error"{sm.chunks=nil;sm.err=fmt.Errorf("boom")}
  events:=[]string{};var out strings.Builder;reports:=[]string{}
  a:=summaryAgent(capableModel{sm,kind!="unsupported"},&sequenceExecutor{},&out,&reports)
  a.Pending=func(on bool){events=append(events,fmt.Sprint("pending=",on))}
  a.Stream=func(s string){events=append(events,"chunk:"+s)}
  if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
  got:=strings.Join(events,",")
  want:=map[string]string{"ok":"pending=true,pending=false,chunk:answer,chunk:\n","error":"pending=true,pending=false","unsupported":""}[kind]
  if got!=want{t.Fatalf("%s: got %q want %q",kind,got,want)}
  if kind=="unsupported"&&len(sm.prompts2)!=0{t.Fatal("unsupported model was asked")}
 })}
}
func summaryAgent(m domains.Model,r domains.Executor,out *strings.Builder,reports *[]string)business.Agent{
 return business.Agent{Inspector:fixedInspector{},Model:m,Executor:r,Attempts:2,Report:func(s string){*reports=append(*reports,s)},Stream:func(s string){out.WriteString(s)}}
}
func TestSummaryStreamsObservedResultAfterVerifiedRun(t *testing.T){
 m:=&summaryModel{sequenceModel:&sequenceModel{plans:[]domains.Proposal{plan("df -h /")}},chunks:[]string{"You have ","60G free."}}
 r:=&sequenceExecutor{results:[]domains.Result{{Output:"/dev/sda1 100G 40G 60G 40% /"},{Output:"verified"}}};var out strings.Builder;reports:=[]string{}
 a:=summaryAgent(m,r,&out,&reports)
 if e:=a.Run(context.Background(),"Show disk space","");e!=nil{t.Fatal(e)}
 if out.String()!="You have 60G free.\n"||len(m.prompts2)!=1{t.Fatalf("%q %d",out.String(),len(m.prompts2))}
 p:=m.prompts2[0]
 for _,want:=range []string{`Goal: "Show disk space"`,"df -h /","/dev/sda1 100G 40G 60G","exit 0","verified","untrusted","language of the goal","no commands"}{if !strings.Contains(p,want){t.Errorf("summary prompt misses %q:\n%s",want,p)}}
 if !strings.Contains(strings.Join(reports,"\n"),"Summary (written by the local model"){t.Fatal(reports)}
}
func TestSummaryNotRequestedWithoutExecutionOrSuccess(t *testing.T){
 for _,kind:=range []string{"dry-run","failure","declined","no-stream"}{t.Run(kind,func(t *testing.T){
  plans:=[]domains.Proposal{plan("first")};r:=&sequenceExecutor{};if kind=="failure"{plans=[]domains.Proposal{plan("broken"),plan("still broken")};r.results=[]domains.Result{{Exit:1,Output:"no"},{Exit:1,Output:"no"}}}
  m:=&summaryModel{sequenceModel:&sequenceModel{plans:plans},chunks:[]string{"x"}};var out strings.Builder;reports:=[]string{}
  a:=summaryAgent(m,r,&out,&reports);a.DryRun=kind=="dry-run";if kind=="declined"{a.Guided=true;a.Approve=func(string,string)bool{return false};a.ConfirmRepair=func(string)bool{return false};a.ConfirmGoal=func(string)bool{return false}};if kind=="no-stream"{a.Stream=nil}
  _=a.Run(context.Background(),"goal","")
  if len(m.prompts2)!=0||out.Len()!=0{t.Fatalf("summary produced: %q %d",out.String(),len(m.prompts2))}
 })}
}
// A shell-command model (nl2sh) answers with commands, not prose: stay silent instead of showing them.
func TestSummaryUnsupportedModelIsSilent(t *testing.T){
 m:=&summaryModel{sequenceModel:&sequenceModel{plans:[]domains.Proposal{plan("first")}},err:domains.ErrSummaryUnsupported}
 var out strings.Builder;reports:=[]string{}
 a:=summaryAgent(m,&sequenceExecutor{},&out,&reports)
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 all:=strings.Join(reports,"\n");if out.Len()!=0||strings.Contains(all,"Summary"){t.Fatalf("%q %q",out.String(),all)}
}
func TestSummaryFailureNeverFailsVerifiedRun(t *testing.T){
 m:=&summaryModel{sequenceModel:&sequenceModel{plans:[]domains.Proposal{plan("first")}},err:fmt.Errorf("stream broke")}
 var out strings.Builder;reports:=[]string{}
 a:=summaryAgent(m,&sequenceExecutor{},&out,&reports)
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 if !strings.Contains(strings.Join(reports,"\n"),"Summary unavailable: stream broke"){t.Fatal(reports)}
}
func TestSummaryObservationsAreBoundedAndOnlyFromFinalAttempt(t *testing.T){
 m:=&summaryModel{sequenceModel:&sequenceModel{plans:[]domains.Proposal{plan("broken"),plan("repair")}},chunks:[]string{"ok"}}
 huge:=strings.Repeat("x",50000)+"TAIL-MARKER"
 r:=&sequenceExecutor{results:[]domains.Result{{Exit:1,Output:"old failure text"},{Output:huge}}};var out strings.Builder;reports:=[]string{}
 a:=summaryAgent(m,r,&out,&reports)
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 p:=m.prompts2[0]
 if len(p)>6500||!strings.Contains(p,"TAIL-MARKER")||strings.Contains(p,"old failure text")||strings.Contains(p,"broken"){t.Fatalf("%d %q",len(p),p[:300])}
}

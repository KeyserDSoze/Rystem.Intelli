package main

import (
 "bufio"
 "io"
 "path/filepath"
 "context"
 "flag"
 "fmt"
 "os"
 "os/signal"
 "strings"
 "unicode"
 "syscall"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)
var version="0.0.8"
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,"Intelli:",safe(e.Error()));os.Exit(1)}}
func run()error{
 if len(os.Args)==2 && (os.Args[1]=="--version"||os.Args[1]=="version"){fmt.Println(version);return nil}
 if os.Geteuid()==0{return fmt.Errorf("run as a normal user, not root")}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 if len(os.Args)>1 && os.Args[1]=="update"{
  f:=flag.NewFlagSet("intelli update",flag.ContinueOnError)
  check:=f.Bool("check",false,"check for updates without installing")
  if e:=f.Parse(os.Args[2:]);e!=nil{return e}
  if f.NArg()!=0{return fmt.Errorf("usage: intelli update [--check]")}
  u:=infrastructures.NewUpdater()
  fmt.Println("Installed version: "+version)
  release,e:=u.Latest(ctx);if e!=nil{return e}
  fmt.Println("Latest published version: "+release.Version)
  newer,e:=business.IsNewer(release.Version,version);if e!=nil{return e}
  if !newer{fmt.Println("Intelli is up to date (no downgrade).");return nil}
  if *check{fmt.Println("Update available. Run intelli update to install.");return nil}
  target,e:=os.Executable();if e!=nil{return e}
  fmt.Println("Downloading and verifying "+release.Version+"...")
  if e=u.Install(ctx,release,target);e!=nil{return e}
  fmt.Println("OK — Intelli updated to "+release.Version+". Run intelli --version to confirm.")
  return nil
 }
 if len(os.Args)>1 && os.Args[1]=="doctor"{fmt.Println(safe((infrastructures.Machine{}).Snapshot(ctx,strings.Join(os.Args[2:]," "))));return ctx.Err()}
 in:=bufio.NewReader(os.Stdin)
 readLine:=func()(string,error){
  if e:=ctx.Err();e!=nil{return "",e}
  type lineResult struct{s string;e error};ch:=make(chan lineResult,1)
  go func(){s,e:=in.ReadString('\n');ch<-lineResult{s,e}}()
  select{case <-ctx.Done():return "",ctx.Err();case r:=<-ch:return r.s,r.e}
 }
 ask:=func(q string)bool{
  if ctx.Err()!=nil{return false};fmt.Print(q+" [y/N]: ")
  s,e:=readLine();return e==nil&&(strings.EqualFold(strings.TrimSpace(s),"y")||strings.EqualFold(strings.TrimSpace(s),"s"))
 }
 if len(os.Args)>1 && os.Args[1]=="recipe"{
  flags:=flag.NewFlagSet("intelli recipe",flag.ContinueOnError);dry:=flags.Bool("dry-run",false,"show fixed plan only");guided:=flags.Bool("steps",false,"approve each fixed step");noHistory:=flags.Bool("no-history",false,"do not persist recipe run metadata")
  if e:=flags.Parse(os.Args[2:]);e!=nil{return e};if flags.NArg()!=1{return fmt.Errorf("usage: intelli recipe [--dry-run] [--steps] list|node|openchamber|openchamber-service")}
  name:=flags.Arg(0);if name=="list"{for _,n:=range business.RecipeNames(){fmt.Println(n)};return nil}
  p,e:=business.GetRecipe(name);if e!=nil{return e}
  if name=="openchamber-service"&&!*dry{if x:=os.Getenv("XDG_CONFIG_HOME");x!=""&&x!=filepath.Join(os.Getenv("HOME"),".config"){return fmt.Errorf("recipe requires default XDG_CONFIG_HOME for user service")}}
  runner:=business.RecipeRunner{Executor:infrastructures.Shell{},Preflight:infrastructures.CheckSyntax,Report:func(s string){fmt.Println(safe(s))},Approve:func(label,s string)bool{return ask("Approve "+label+"?")},DryRun:*dry,Guided:*guided}
  var state infrastructures.State;var record infrastructures.RunRecord
  if !*dry&&!*noHistory{state,e=infrastructures.OpenState();if e!=nil{return e};record,e=state.NewRun("recipe-"+name);if e!=nil{return e};runner.Executor=&recordedExecutor{inner:runner.Executor,record:&record,state:state}}
  e=runner.Run(ctx,p)
  if !*dry&&!*noHistory{record.Status="completed";if e!=nil{record.Status="failed"};if saveErr:=state.SaveRun(record);saveErr!=nil{fmt.Fprintln(os.Stderr,"History write failed:",safe(saveErr.Error()))}}
  if e!=nil{return e}
  if !*dry{fmt.Println("OK — fixed recipe verification passed");if name=="node"{fmt.Println("Use this Node.js in your shell: export PATH=\"$HOME/.local/share/intelli/apps/node-v24.24.0/bin:$PATH\"")}}
  return nil
 }
 if len(os.Args)>1 && os.Args[1]=="history"{
  if len(os.Args)>3{return fmt.Errorf("usage: intelli history [RUN_ID]")}
  state,e:=infrastructures.OpenState();if e!=nil{return e};if len(os.Args)==3{d,e:=state.Detail(os.Args[2]);if e!=nil{return e};fmt.Println("Goal:",safe(d.Goal));for _,c:=range d.Commands{fmt.Printf("%s\nExit %d\n%s\n",safe(c.Script),c.Exit,safe(c.Output))};return nil};rows,e:=state.Runs();if e!=nil{return e};if len(rows)>50{rows=rows[:50]}
  for _,r:=range rows{fmt.Printf("%s %s %s %s commands=%d failed=%d\n",r.ID,r.Started.Format("2006-01-02 15:04:05Z"),r.Mode,r.Status,r.Commands,r.Failed)};return nil
 }
 if len(os.Args)>1 && os.Args[1]=="inspect"{
  if len(os.Args)!=3{return fmt.Errorf("usage: intelli inspect services|processes|ports|containers|disks")};s,e:=infrastructures.Inspect(ctx,os.Args[2]);if e!=nil{return e};fmt.Println(safe(s));return nil
 }
 if len(os.Args)>1 && os.Args[1]=="file"{
  if len(os.Args)!=5||os.Args[2]!="write"{return fmt.Errorf("usage: intelli file write NAME SOURCE")}
  state,e:=infrastructures.OpenState();if e!=nil{return e};target,e:=state.ManagedPath(os.Args[3]);if e!=nil{return e}
  source,e:=os.OpenFile(os.Args[4],os.O_RDONLY|syscall.O_NONBLOCK,0);if e!=nil{return e};defer source.Close();st,e:=source.Stat();if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("source must be a regular file")}
  data,e:=io.ReadAll(io.LimitReader(source,256*1024+1));if e!=nil{return e};if len(data)>256*1024{return fmt.Errorf("source exceeds 256 KiB")}
  if !ask("Write managed file "+safe(target)+" from "+safe(filepath.Base(os.Args[4]))+"?"){return domains.ErrDeclined}
  r,e:=state.WriteManaged(os.Args[3],data);if e!=nil{return e};fmt.Println("Managed file:",safe(target),"Revision:",r.ID);return nil
 }
 if len(os.Args)>1 && os.Args[1]=="undo"{
  if len(os.Args)!=3{return fmt.Errorf("usage: intelli undo REVISION_ID")};state,e:=infrastructures.OpenState();if e!=nil{return e};r,e:=state.Revision(os.Args[2]);if e!=nil{return e}
  if !ask("Restore previous managed file "+safe(r.Name)+"?"){return domains.ErrDeclined};return state.Undo(r.ID)
 }
 if len(os.Args)>1 && os.Args[1]=="setup"{
  fmt.Print("1. NL2SH 1.5B (default)\n2. Qwen2.5-Coder 0.5B (experimental)\nChoose [1/2]: ")
  s,e:=readLine();if e!=nil{return e};name:="nl2sh";switch strings.TrimSpace(s){case "","1":case "2":name="lite";default:return fmt.Errorf("invalid selection")}
  if !ask("Download/cache model "+infrastructures.Models[name]+" and start local runtime?"){return fmt.Errorf("setup declined")}
  m,e:=infrastructures.StartModel(ctx,name);if e!=nil{return e};defer m.Close();return infrastructures.SaveModel(name)
 }
 chat:=len(os.Args)>1&&os.Args[1]=="chat"
 args:=os.Args[1:];if chat{args=args[1:]}
 f:=flag.NewFlagSet("intelli",flag.ContinueOnError);sandbox:=f.Bool("sandbox",false,"isolated shell experiment (bubblewrap, no host writes/network)");noHistory:=f.Bool("no-history",false,"do not persist run metadata");details:=f.Bool("record-details",false,"store sensitive command details locally");session:=f.String("session","","persist named chat context locally");offline:=f.Bool("offline",false,"use cached model and disable external research");dry:=f.Bool("dry-run",false,"propose only");steps:=f.Bool("steps",false,"explain and approve each step and repair");web:=f.String("web","","explicit web search query (Brave or keyless)");man:=f.String("man","","local manual name");attempts:=f.Int("attempts",3,"maximum attempts (1-5)")
 if e:=f.Parse(args);e!=nil{return e};goal:=strings.TrimSpace(strings.Join(f.Args()," "));if chat&&goal!=""{return fmt.Errorf("usage: intelli chat [flags]")};if !chat&&goal==""{f.Usage();return fmt.Errorf("usage: intelli [flags] \"goal\" or intelli setup/update/doctor/chat/history/inspect/file/undo")}
 if len(goal)>1600{return fmt.Errorf("goal exceeds 1600 bytes; split the request")}
 if *attempts<1||*attempts>5{return fmt.Errorf("attempts must be 1-5")}
 if *noHistory&&*details{return fmt.Errorf("--no-history conflicts with --record-details")}
 if !chat&&*session!=""{return fmt.Errorf("--session requires intelli chat")}
 if (*sandbox||*offline)&&*web!=""{return fmt.Errorf("sandbox/offline mode disallows external research")}
 if *sandbox&&!*dry{if e:=(infrastructures.Sandbox{}).Probe(ctx);e!=nil{return e}}
 research:=""
 if *man!=""{s,e:=infrastructures.Manual(ctx,*man);if e!=nil{return e};research+=s}
 if *web!=""{if !ask( "Send this search query to "+infrastructures.SearchProvider()+": "+safe(*web)){return fmt.Errorf("search declined")};s,e:=infrastructures.Search(ctx,*web);if e!=nil{return e};fmt.Println(safe(s));research+="\n"+s}
 if len(research)>1600{research=strings.ToValidUTF8(research[:1600],"")}
 if *details{fmt.Fprintln(os.Stderr,"Detailed history is local but may include sensitive command content and output.")}
 if *sandbox{fmt.Fprintln(os.Stderr,"Isolated shell experiment: no host changes; machine context and AI remain outside isolation.")}else if !*steps&&!*dry{fmt.Fprintln(os.Stderr,"Automatic mode: known read-only commands run unattended; other scripts require review. Use --steps to review everything. Not sandboxed.")}
 name,e:=infrastructures.SelectedModel();if e!=nil{return e}
 m,e:=infrastructures.StartModelMode(ctx,name,*offline||*sandbox);if e!=nil{return e};defer m.Close()
 deterministic:=false
 var executor domains.Executor=infrastructures.Shell{};if *sandbox{executor=infrastructures.Sandbox{}}
 a:=business.Agent{Preflight:infrastructures.CheckSyntax,Offline:*offline,Sandbox:*sandbox,Checker:infrastructures.Checker{},ReviewRequired:business.ReviewRequired,Verified:func(v bool){deterministic=v},Inspector:infrastructures.Machine{},Model:m,Executor:executor,Attempts:*attempts,DryRun:*dry,Guided:*steps,ConfirmRepair:ask,Research:func(ctx context.Context,tool,query string)(string,error){
  if len(query)>500 || strings.ContainsAny(query,"\r\n") || safe(query)!=query {return "",fmt.Errorf("invalid research query")}
  switch tool{
  case "inspect":
   if *steps&&!*dry&&!ask("Inspect "+query+"?"){return "",domains.ErrDeclined};return infrastructures.Inspect(ctx,query)
  case "man":
   if *steps&&!*dry&&!ask("Read local manual "+query+"?"){return "",domains.ErrDeclined};return infrastructures.Manual(ctx,query)
  case "web":
   if !ask("Send this search query to "+infrastructures.SearchProvider()+": "+query){return "",domains.ErrDeclined}
   return infrastructures.Search(ctx,query)
  case "docs":
   if !ask("Fetch this official documentation URL: "+query){return "",domains.ErrDeclined}
   return infrastructures.Documentation(ctx,query)
  default:return "",fmt.Errorf("unknown research tool")
  }
 },Report:func(s string){fmt.Println(safe(s))},Approve:func(label,s string)bool{if safe(s)!=s {fmt.Println("Script contains unsafe control characters; refusing.");return false};return ask("Approve "+label+"?")},ConfirmGoal:ask}
 runGoal:=func(goal,conversation string)error{
  deterministic=false
  current:=a;current.Conversation=conversation
  var state infrastructures.State;var record infrastructures.RunRecord;var detail *infrastructures.RunDetail
  if !*noHistory{
   var err error;state,err=infrastructures.OpenState();if err!=nil{return err};mode:="automatic";if *steps{mode="guided"};if *dry{mode="dry-run"};if *sandbox{mode+="-sandbox"}
   record,err=state.NewRun(mode);if err!=nil{return err}
   if *details{detail=&infrastructures.RunDetail{ID:record.ID,Goal:goal};if err=state.SaveDetail(*detail);err!=nil{return err}}
   current.Executor=&recordedExecutor{inner:executor,record:&record,state:state,detail:detail}
  }
  err:=current.Run(ctx,goal,research)
  if !*noHistory{record.Status="completed";if err!=nil{record.Status="failed"};if *dry&&err==nil{record.Status="planned"};if saveErr:=state.SaveRun(record);saveErr!=nil{fmt.Fprintln(os.Stderr,"History write failed:",safe(saveErr.Error()))}}
  if err!=nil{return err}
  if !*dry{if *sandbox{fmt.Println("Completed — isolated experiment, not host changes")}else if *steps{fmt.Println("OK — verification passed and user confirmed")}else if deterministic{fmt.Println("OK — host checks passed (coverage depends on selected checks)")}else{fmt.Println("Completed — generated verification passed; goal not independently verified")}}
  return nil
 }
 if !chat{return runGoal(goal,"")}
 fmt.Println("Intelli chat — /exit to quit; /reset clears session context. Each turn is a new goal.")
 conversation:="";var sessionState infrastructures.State
 if *session!=""{var err error;sessionState,err=infrastructures.OpenState();if err!=nil{return err};conversation,err=sessionState.Session(*session);if err!=nil{return err};fmt.Println("Local persistent session:",safe(*session))}
 for ctx.Err()==nil{
  fmt.Print("intelli> ");line,err:=readLine();if err!=nil{if ctx.Err()!=nil{return ctx.Err()};if err==io.EOF{return nil};return err};line=strings.TrimSpace(line)
  if line=="/exit"{return nil};if line=="/reset"{conversation="";if *session!=""{if e:=sessionState.SaveSession(*session,conversation);e!=nil{return e}};continue};if line==""{continue}
  if len(line)>1600{fmt.Println("Goal too long");continue}
  status:="completed";if e:=runGoal(line,conversation);e!=nil{fmt.Fprintln(os.Stderr,"Intelli:",safe(e.Error()));status="failed"}
  conversation+="\nGoal: "+line+"; status: "+status
  if len(conversation)>900{conversation=strings.ToValidUTF8(conversation[len(conversation)-900:],"")}
  if *session!=""{if e:=sessionState.SaveSession(*session,conversation);e!=nil{return e}}
 };return ctx.Err()
}

// Render control and format characters visibly, so generated text cannot hide commands.
func safe(s string) string {return strings.Map(func(r rune) rune {if r=='\n' || r=='\t' {return r};if unicode.IsControl(r)||unicode.In(r,unicode.Cf){return '�'};return r},s)}

type recordedExecutor struct{inner domains.Executor;record *infrastructures.RunRecord;state infrastructures.State;detail *infrastructures.RunDetail}
func(r *recordedExecutor)Run(ctx context.Context,s string)domains.Result{r.record.Commands++;if e:=r.state.SaveRun(*r.record);e!=nil{return domains.Result{Exit:125,Output:"Cannot persist run metadata; command not executed"}};v:=r.inner.Run(ctx,s);if v.Exit!=0{r.record.Failed++};if r.detail!=nil&&len(r.detail.Commands)<50{output:=v.Output;if len(output)>4000{output=strings.ToValidUTF8(output[len(output)-4000:],"")};r.detail.Commands=append(r.detail.Commands,infrastructures.CommandDetail{Script:s,Exit:v.Exit,Output:output});if e:=r.state.SaveDetail(*r.detail);e!=nil{return domains.Result{Exit:125,Output:"Cannot persist command details; command may have executed"}}};if e:=r.state.SaveRun(*r.record);e!=nil{return domains.Result{Exit:125,Output:"Cannot persist result metadata; command may have executed"}};return v}

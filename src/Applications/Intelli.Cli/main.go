package main

import (
 "bufio"
 "errors"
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
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)
var version="0.0.12"
// prog is the invoked command name (intelli or its rystem alias) for messages.
var prog="intelli"
func main(){if e:=run();e!=nil{if errors.Is(e,flag.ErrHelp){return};fmt.Fprintln(os.Stderr,"Intelli:",safe(e.Error()));os.Exit(1)}}
func run()error{
 prog=programName(os.Args[0]);infrastructures.UserAgent="Rystem.Intelli/"+version;infrastructures.StatusOut=os.Stderr
 if len(os.Args)>1&&(os.Args[1]=="--setup"||os.Args[1]=="-setup"){os.Args[1]="setup"}
 if len(os.Args)==2 && (os.Args[1]=="--version"||os.Args[1]=="version"){fmt.Println(version);return nil}
 if infrastructures.IsPrivileged(){return fmt.Errorf("run as a normal user, not root or Administrator")}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 if len(os.Args)>1 && os.Args[1]=="update"{
  f:=flag.NewFlagSet(prog+" update",flag.ContinueOnError)
  check:=f.Bool("check",false,"check for updates without installing")
  if e:=f.Parse(os.Args[2:]);e!=nil{return e}
  if f.NArg()!=0{return fmt.Errorf("usage: %s update [--check]",prog)}
  u:=infrastructures.NewUpdater()
  fmt.Println("Installed version: "+version)
  release,e:=u.Latest(ctx);if e!=nil{return e}
  fmt.Println("Latest published version: "+release.Version)
  newer,e:=business.IsNewer(release.Version,version);if e!=nil{return e}
  if *check{if newer{fmt.Println("Update available. Run "+prog+" update to install.")}else{fmt.Println("Intelli is up to date (no downgrade).")};return nil}
  // Resolve the real executable before replacement; the rystem alias points to it.
  target,e:=os.Executable();if e!=nil{return e}
  if newer{
   fmt.Println("Downloading and verifying "+release.Version+"...")
   if e=u.Install(ctx,release,target);e!=nil{return e}
   fmt.Println("OK — Intelli updated to "+release.Version+". Run "+prog+" --version to confirm.")
  }else{fmt.Println("Intelli is up to date (no downgrade).")}
  if p,e:=infrastructures.EnsureAlias(target);e!=nil{fmt.Println("Command alias not created: "+safe(e.Error()))}else if p!=""{fmt.Println("Created command alias "+safe(p)+" (same program as intelli).")}
  return nil
 }
 if len(os.Args)>1 && os.Args[1]=="doctor"{fmt.Println(safe((infrastructures.Machine{}).Snapshot(ctx,strings.Join(os.Args[2:]," "))));return ctx.Err()}
 in:=bufio.NewReader(os.Stdin)
 prompts:=&prompter{ctx:ctx,in:in,out:os.Stdout,terminal:infrastructures.IsTerminal(os.Stdin),discard:func(){infrastructures.DiscardTerminalInput(os.Stdin);if n:=in.Buffered();n>0{_,_=in.Discard(n)}}}
 readLine:=prompts.readLine
 ask:=prompts.confirm
 env:=infrastructures.CurrentEnvironment()
 nl2shNote:="";if env.Execution==domains.ShellPowerShell||env.Execution==domains.ShellCmd{nl2shNote="; writes Bash, not recommended for "+env.Execution.Label()}
 // doSetup installs the AI runtime when it is missing, then downloads and caches a model.
 doSetup:=func(arg string)error{
  name:="nl2sh"
  recommend3:="";if nl2shNote!=""{recommend3="; recommended for "+env.Execution.Label()}
  if arg!=""{name=arg}else{fmt.Print("1. NL2SH 1.5B (default"+nl2shNote+")\n2. Qwen2.5-Coder 0.5B (about 0.4 GB download; fast, plans simple tasks only)\n3. Qwen2.5-Coder 3B (experimental, about 2 GB"+recommend3+")\n4. Qwen2.5-Coder 7B (experimental, about 4.7 GB; more RAM, long download)\nChoose [1/2/3/4]: ");s,e:=readLine();if e!=nil{return e};switch strings.TrimSpace(s){case "","1":case "2":name="lite";case "3":name="coder3";case "4":name="coder7";default:return fmt.Errorf("invalid selection")}}
  if _,ok:=infrastructures.Models[name];!ok{return fmt.Errorf("unknown model")}
  if name=="nl2sh"&&nl2shNote!=""{fmt.Fprintln(os.Stderr,"Note: nl2sh is trained to write Bash and plans poorly for "+env.Execution.Label()+". Prefer lite, coder3 or coder7 ("+prog+" setup coder3, or --model coder3).")}
  if _,e:=infrastructures.FindServer();e!=nil{
   ri,e:=infrastructures.NewRuntimeInstaller(os.Stdout);if e!=nil{return e}
   if !ask("Download the pinned llama.cpp "+infrastructures.RuntimeTag+" CPU runtime ("+ri.Asset.Name+") from github.com, verify its SHA-256 and install it for your user only (no admin rights)?"){return fmt.Errorf("setup declined")}
   if _,e=ri.Install(ctx);e!=nil{return e}
  }
  if !ask("Download/cache model "+infrastructures.Models[name]+" (about "+humanSize(infrastructures.ModelApproxBytes[name])+") and start local runtime? Progress is shown; an interrupted download resumes when you run setup again."){return fmt.Errorf("setup declined")}
  m,e:=infrastructures.StartModel(ctx,name);if e!=nil{return e};defer m.Close()
  if e=infrastructures.SaveModel(name);e!=nil{return e}
  fmt.Println("Setup complete. Try: "+prog+" \"show free disk space\"");return nil
 }
 runRecipes:=func(names []string,goal string,dry,guided,noHistory,details,offline bool)error{
   if env.OS!="linux"{return fmt.Errorf("fixed recipes and procedures use Bash and systemd and are available on Linux only (this is %s)",env.OS)}
  // Resolve and validate every catalog name before any execution.
  plans:=[]business.Recipe{}
  for _,name:=range names{
   p,e:=business.GetRecipe(name);if e!=nil{return e}
   if offline&&!dry&&business.RecipeNeedsNetwork(name){return fmt.Errorf("offline mode refuses download-capable recipes; use --dry-run or run online")}
   if name=="openchamber-service"&&!dry{if x:=os.Getenv("XDG_CONFIG_HOME");x!=""&&x!=filepath.Join(os.Getenv("HOME"),".config"){return fmt.Errorf("recipe requires default XDG_CONFIG_HOME for user service")}}
   for _,s:=range append(append([]domains.Step{},p.Steps...),p.Verify){if e=infrastructures.CheckBashSyntax(ctx,s.Script);e!=nil{return e}}
   plans=append(plans,p)
  }
  fmt.Println("Fixed plan:",strings.Join(names," -> "))
  for i,p:=range plans{
   fmt.Printf("Subgoal %d/%d: %s\n",i+1,len(plans),p.Name)
   runner:=business.RecipeRunner{Executor:infrastructures.Shell{Dialect:domains.ShellBash},Preflight:infrastructures.CheckBashSyntax,Report:func(s string){fmt.Println(safe(s))},Approve:func(label,s string)bool{return ask("Approve "+label+"?")},DryRun:dry,Guided:guided,UnattendedReadOnly:true}
   var state infrastructures.State;var record infrastructures.RunRecord;var detail *infrastructures.RunDetail;var e error
   if !dry&&!noHistory{state,e=infrastructures.OpenState();if e!=nil{return e};record,e=state.NewRun("recipe-"+p.Name);if e!=nil{return e};if details{detail=&infrastructures.RunDetail{ID:record.ID,Goal:goal};if e=state.SaveDetail(*detail);e!=nil{return e}};runner.Executor=&recordedExecutor{inner:runner.Executor,record:&record,state:state,detail:detail}}
   e=runner.Run(ctx,p)
   if !dry&&!noHistory{record.Status="completed";if e!=nil{record.Status="failed"};if saveErr:=state.SaveRun(record);saveErr!=nil{fmt.Fprintln(os.Stderr,"History write failed:",safe(saveErr.Error()))}}
   if e!=nil{return fmt.Errorf("subgoal %d/%d (%s): %w",i+1,len(plans),p.Name,e)}
   if !dry{fmt.Println("OK — fixed recipe verification passed");if p.Name=="node"{fmt.Println("Use this Node.js in your shell: export PATH=\"$HOME/.local/share/intelli/apps/node-v24.24.0/bin:$PATH\"")}}
  };return nil
 }
 if len(os.Args)>1 && os.Args[1]=="procedure"{
  return procedureCommand(os.Args[2:],ask,runRecipes)
 }
 if len(os.Args)>1 && os.Args[1]=="recipe"{
  flags:=flag.NewFlagSet(prog+" recipe",flag.ContinueOnError);dry:=flags.Bool("dry-run",false,"show fixed plan only");guided:=flags.Bool("steps",false,"approve each fixed step");noHistory:=flags.Bool("no-history",false,"do not persist recipe run metadata")
  if e:=flags.Parse(os.Args[2:]);e!=nil{return e};if flags.NArg()!=1{return fmt.Errorf("usage: %s recipe [--dry-run] [--steps] list|NAME",prog)}
  name:=flags.Arg(0);if name=="list"{for _,n:=range business.RecipeNames(){fmt.Println(n)};return nil}
  return runRecipes([]string{name},"recipe "+name,*dry,*guided,*noHistory,false,false)
 }
 if len(os.Args)>1&&os.Args[1]=="monitor"{
  flags:=flag.NewFlagSet(prog+" monitor",flag.ContinueOnError);interval:=flags.Duration("interval",30*time.Second,"time between checks");count:=flags.Int("count",10,"number of checks (1–100)");repair:=flags.Bool("repair",false,"offer one approved restart if unhealthy");user:=flags.Bool("user",false,"select user systemd manager")
  if e:=flags.Parse(os.Args[2:]);e!=nil{return e};if flags.NArg()!=1{return fmt.Errorf("usage: %s monitor [--user] [--interval 30s] [--count 10] [--repair] openchamber|UNIT.service",prog)}
  if flags.Arg(0)!="openchamber"{return genericMonitor(ctx,flags.Arg(0),*user,*repair,*interval,*count,ask)}
  checkPlan,e:=business.GetRecipe("openchamber-status");if e!=nil{return e}
  if e=infrastructures.CheckBashSyntax(ctx,checkPlan.Verify.Script);e!=nil{return e}
  check:=func(ctx context.Context)error{v:=(infrastructures.Shell{Timeout:2*time.Minute,Dialect:domains.ShellBash}).Run(ctx,checkPlan.Verify.Script);fmt.Println(safe(v.Output));if v.Exit!=0{return fmt.Errorf("service check exit %d",v.Exit)};return nil}
  var fix func(context.Context)error
  if *repair{fix=func(context.Context)error{return runRecipes([]string{"openchamber-repair"},"monitor approved restart",false,false,false,false,false)}}
  return business.Monitor(ctx,*interval,*count,check,fix,func(s string){fmt.Println(safe(s))})
 }
 if len(os.Args)>1&&os.Args[1]=="knowledge"{
  if len(os.Args)<3{return fmt.Errorf("usage: %s knowledge list|search QUERY|add NAME FILE|remember RUN_ID NAME|remove NAME",prog)}
  state,e:=infrastructures.OpenState();if e!=nil{return e}
  switch os.Args[2]{
  case "list":
   if len(os.Args)!=3{return fmt.Errorf("usage: %s knowledge list",prog)};notes,e:=state.Notes();if e!=nil{return e};for _,n:=range notes{fmt.Println(safe(n.Name))};return nil
  case "search":
   if len(os.Args)<4{return fmt.Errorf("usage: %s knowledge search QUERY",prog)};notes,e:=state.SearchNotes(strings.Join(os.Args[3:]," "));if e!=nil{return e};for _,n:=range notes{fmt.Println(safe(n.Name+":\n"+n.Text))};return nil
  case "add":
   if len(os.Args)!=5{return fmt.Errorf("usage: %s knowledge add NAME FILE",prog)};file,e:=os.OpenFile(os.Args[4],os.O_RDONLY|infrastructures.OpenNonBlock,0);if e!=nil{return e};defer file.Close();st,e:=file.Stat();if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("note source must be a regular file")};b,e:=io.ReadAll(io.LimitReader(file,4097));if e!=nil{return e}
   if len(b)>4096{return fmt.Errorf("note exceeds 4096 bytes")};if !ask("Save local note (may contain sensitive content) "+safe(os.Args[3])+"?"){return domains.ErrDeclined};return state.SaveNote(os.Args[3],string(b))
  case "remember":
   if len(os.Args)!=5{return fmt.Errorf("usage: %s knowledge remember RUN_ID NAME",prog)};note,e:=state.RememberedRun(os.Args[3]);if e!=nil{return e}
   fmt.Println(safe(note));if !ask("Remember this local run as untrusted context, not executable replay?"){return domains.ErrDeclined};return state.SaveNote(os.Args[4],note)
  case "remove":
   if len(os.Args)!=4{return fmt.Errorf("usage: %s knowledge remove NAME",prog)};if !ask("Remove note "+safe(os.Args[3])+"?"){return domains.ErrDeclined};return state.RemoveNote(os.Args[3])
  default:return fmt.Errorf("unknown knowledge action")
  }
 }
 if len(os.Args)>1&&os.Args[1]=="completion"{
  if len(os.Args)!=3||os.Args[2]!="bash"{return fmt.Errorf("usage: %s completion bash",prog)}
  fmt.Print(bashCompletion);return nil
 }
 if len(os.Args)>1&&os.Args[1]=="benchmark"{
  flags:=flag.NewFlagSet(prog+" benchmark",flag.ContinueOnError);model:=flags.String("model","","model profile");repeat:=flags.Int("repeat",1,"repeat each scenario 1–5 times");offline:=flags.Bool("offline",false,"use cached model");complex:=flags.Bool("complex",false,"include complex OpenChamber planning")
  if e:=flags.Parse(os.Args[2:]);e!=nil{return e};if flags.NArg()!=0||*repeat<1||*repeat>5{return fmt.Errorf("invalid benchmark arguments")}
  name:=*model;if name==""{var e error;name,e=infrastructures.SelectedModel();if e!=nil{return e}}
  if !*offline&&!ask("Start local model "+safe(name)+" (may download weights)?"){return domains.ErrDeclined}
  fmt.Fprintln(os.Stderr,"Starting local model "+safe(name)+"...")
  modelRuntime,e:=infrastructures.StartModelMode(ctx,name,*offline);if e!=nil{return e};defer modelRuntime.Close()
  started:=time.Now();score,e:=business.BenchmarkFor(ctx,env.Execution,modelRuntime,infrastructures.Machine{},infrastructures.CheckSyntax,*repeat,*complex&&env.Execution==domains.ShellBash,func(s string){fmt.Println(safe(s))})
  fmt.Printf("Model %s: %d/%d passed in %s (no generated commands executed)\n",name,score.Passed,score.Total,time.Since(started).Round(time.Millisecond));return e
 }
 if len(os.Args)>1 && os.Args[1]=="history"{
  if len(os.Args)>3{return fmt.Errorf("usage: %s history [RUN_ID]",prog)}
  state,e:=infrastructures.OpenState();if e!=nil{return e};if len(os.Args)==3{d,e:=state.Detail(os.Args[2]);if e!=nil{return e};fmt.Println("Goal:",safe(d.Goal));for _,c:=range d.Commands{fmt.Printf("%s\nExit %d\n%s\n",safe(c.Script),c.Exit,safe(c.Output))};return nil};rows,e:=state.Runs();if e!=nil{return e};if len(rows)>50{rows=rows[:50]}
  for _,r:=range rows{fmt.Printf("%s %s %s %s commands=%d failed=%d\n",r.ID,r.Started.Format("2006-01-02 15:04:05Z"),r.Mode,r.Status,r.Commands,r.Failed)};return nil
 }
 if len(os.Args)>1 && os.Args[1]=="inspect"{
  if len(os.Args)>2&&os.Args[2]=="service"{return inspectServiceCommand(ctx,os.Args[3:])}
  if len(os.Args)!=3{return fmt.Errorf("usage: %s inspect services|processes|ports|containers|disks|service [flags] UNIT.service",prog)};s,e:=infrastructures.Inspect(ctx,os.Args[2]);if e!=nil{return e};fmt.Println(safe(s));return nil
 }
 if len(os.Args)>1 && os.Args[1]=="file"{
  if len(os.Args)!=5||os.Args[2]!="write"{return fmt.Errorf("usage: %s file write NAME SOURCE",prog)}
  state,e:=infrastructures.OpenState();if e!=nil{return e};target,e:=state.ManagedPath(os.Args[3]);if e!=nil{return e}
  source,e:=os.OpenFile(os.Args[4],os.O_RDONLY|infrastructures.OpenNonBlock,0);if e!=nil{return e};defer source.Close();st,e:=source.Stat();if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("source must be a regular file")}
  data,e:=io.ReadAll(io.LimitReader(source,256*1024+1));if e!=nil{return e};if len(data)>256*1024{return fmt.Errorf("source exceeds 256 KiB")}
  if !ask("Write managed file "+safe(target)+" from "+safe(filepath.Base(os.Args[4]))+"?"){return domains.ErrDeclined}
  r,e:=state.WriteManaged(os.Args[3],data);if e!=nil{return e};fmt.Println("Managed file:",safe(target),"Revision:",r.ID);return nil
 }
 if len(os.Args)>1 && os.Args[1]=="undo"{
  if len(os.Args)!=3{return fmt.Errorf("usage: %s undo REVISION_ID",prog)};state,e:=infrastructures.OpenState();if e!=nil{return e};r,e:=state.Revision(os.Args[2]);if e!=nil{return e}
  if !ask("Restore previous managed file "+safe(r.Name)+"?"){return domains.ErrDeclined};return state.Undo(r.ID)
 }
 if len(os.Args)>1 && os.Args[1]=="models"{
  if len(os.Args)!=2{return fmt.Errorf("usage: %s models",prog)}
  selected,e:=infrastructures.SelectedModel();if e!=nil{return e}
  for _,name:=range []string{"nl2sh","lite","coder3","coder7"}{marker:="";if name==selected{marker=" (selected)"};fmt.Println(name+marker+": "+infrastructures.Models[name])};return nil
 }
 if len(os.Args)>1 && os.Args[1]=="setup"{
  if len(os.Args)>3{return fmt.Errorf("usage: %s setup [nl2sh|lite|coder3|coder7]",prog)}
  arg:="";if len(os.Args)==3{arg=os.Args[2]}
  return doSetup(arg)
 }
 chat:=len(os.Args)>1&&os.Args[1]=="chat"
 args:=os.Args[1:];if chat{args=args[1:]}
 f:=flag.NewFlagSet(prog,flag.ContinueOnError);gf:=defineGoalFlags(f)
 sandbox,noHistory,details,session,offline,dry,steps,web,docsURL,man,attempts,noRecipes,modelChoice,knowledge:=gf.sandbox,gf.noHistory,gf.details,gf.session,gf.offline,gf.dry,gf.steps,gf.web,gf.docs,gf.man,gf.attempts,gf.noRecipes,gf.model,gf.knowledge
 noSummary:=gf.noSummary
 f.Usage=func(){printHelp(os.Stderr,prog,f)}
 if !chat&&len(args)==1&&(args[0]=="help"||args[0]=="--help"||args[0]=="-h"){printHelp(os.Stdout,prog,f);return nil}
 if e:=f.Parse(args);e!=nil{return e}
 if a:=trailingFlag(f,f.Args());a!=""{return fmt.Errorf("flag %s must be placed before the goal, for example: %s %s \"goal\"",a,prog,a)}
 goal:=strings.TrimSpace(strings.Join(f.Args()," "));if chat&&goal!=""{return fmt.Errorf("usage: %s chat [flags]",prog)};if !chat&&goal==""{f.Usage();hint:="";if _,e:=infrastructures.FindServer();e!=nil{hint=" (the AI runtime is not installed yet: run "+prog+" --setup)"};return fmt.Errorf("missing goal; run %s --help%s",prog,hint)}
 if len(goal)>1600{return fmt.Errorf("goal exceeds 1600 bytes; split the request")}
 if *attempts<1||*attempts>5{return fmt.Errorf("attempts must be 1-5")}
 if *noHistory&&*details{return fmt.Errorf("--no-history conflicts with --record-details")}
 if !chat&&*session!=""{return fmt.Errorf("--session requires %s chat",prog)}
 if (*sandbox||*offline)&&(*web!=""||*docsURL!=""){return fmt.Errorf("sandbox/offline mode disallows external research")}
 docsTarget:="";if *docsURL!=""{u,e:=infrastructures.DocumentationURL(*docsURL);if e!=nil{return e};docsTarget=u}
 if *sandbox&&!*dry{if e:=(infrastructures.Sandbox{}).Probe(ctx);e!=nil{return e}}
 research:=""
 // Explicit research is reduced to goal-relevant excerpts that keep their source line.
 if *man!=""{s,e:=infrastructures.Manual(ctx,*man);if e!=nil{return e};research+=business.Excerpt(s,goal,business.ResearchEntryBudget)}
 if *web!=""{if !ask( "Send this search query to "+infrastructures.SearchProvider()+": "+safe(*web)){return fmt.Errorf("search declined")};s,e:=infrastructures.Search(ctx,*web);if e!=nil{return e};fmt.Println(safe(s));research+="\n\n"+business.Excerpt(s,goal,business.ResearchEntryBudget)}
 if docsTarget!=""{
  if !ask("Fetch this official documentation URL (redirects stay on official hosts): "+docsTarget){return fmt.Errorf("documentation fetch declined")}
  s,e:=infrastructures.Documentation(ctx,docsTarget);if e!=nil{return e}
  excerpt:=business.Excerpt(s,goal,business.ResearchEntryBudget);fmt.Println(safe(excerpt));research+="\n\n"+excerpt
 }
 if *details{fmt.Fprintln(os.Stderr,"Detailed history is local but may include sensitive command content and output.")}
 if *sandbox{fmt.Fprintln(os.Stderr,"Isolated shell experiment: no host changes; machine context and AI remain outside isolation.")}else if !*steps&&!*dry{fmt.Fprintln(os.Stderr,"Automatic mode: known read-only commands run unattended; other scripts require review. Use --steps to review everything. Not sandboxed.")}
 name,e:=infrastructures.SelectedModel();if e!=nil{return e};if *modelChoice!=""{name=*modelChoice};if _,ok:=infrastructures.Models[name];!ok{return fmt.Errorf("unknown model; run intelli models")}
 if name=="nl2sh"&&nl2shNote!=""{fmt.Fprintln(os.Stderr,"Note: nl2sh is trained to write Bash and plans poorly for "+env.Execution.Label()+". Prefer lite, coder3 or coder7 ("+prog+" setup coder3, or --model coder3).")}
 var m *infrastructures.LocalModel
 defer func(){if m!=nil{m.Close()}}()
 deterministic:=false
 var executor domains.Executor=infrastructures.Shell{Dialect:env.Execution};if *sandbox{executor=infrastructures.Sandbox{}}
 a:=business.Agent{Dialect:env.Execution,Preflight:infrastructures.CheckSyntax,Offline:*offline,Sandbox:*sandbox,Checker:infrastructures.Checker{},ReviewRequired:func(s string)bool{return business.ReviewRequiredFor(env.Execution,s)},Verified:func(v bool){deterministic=v},Inspector:infrastructures.Machine{},Executor:executor,Attempts:*attempts,DryRun:*dry,Guided:*steps,ConfirmRepair:ask,Research:func(ctx context.Context,tool,query string)(string,error){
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
   u,e:=infrastructures.DocumentationURL(query);if e!=nil{return "",e}
   if !ask("Fetch this official documentation URL (redirects stay on official hosts): "+u){return "",domains.ErrDeclined}
   return infrastructures.Documentation(ctx,u)
  default:return "",fmt.Errorf("unknown research tool")
  }
 },Report:func(s string){fmt.Println(safe(s))},Stream:streamSink(!*noSummary),Pending:pendingIndicator(os.Stdout,infrastructures.IsTerminal(os.Stdout)),Approve:func(label,s string)bool{if safe(s)!=s {fmt.Println("Script contains unsafe control characters; refusing.");return false};return ask("Approve "+label+"?")},ConfirmGoal:ask}
 runGoal:=func(goal,conversation string)error{
  if env.OS=="linux"&&!*noRecipes&&!*sandbox&&!*knowledge&&*man==""&&*web==""&&*docsURL==""{
   if names:=business.RouteIntent(goal);len(names)>0{return runRecipes(names,goal,*dry,*steps,*noHistory,*details,*offline)}
  }
  if m==nil&&!*offline&&!*sandbox{
   if _,e:=infrastructures.FindServer();e!=nil{
    manual:="Manual setup:\n  1. Install llama.cpp so that llama-server is on your PATH (https://github.com/ggml-org/llama.cpp/releases or your package manager, for example brew install llama.cpp).\n  2. Download and cache a model: "+prog+" setup lite (or nl2sh, coder3, coder7).\n  3. Run your request again.\n"
    if !prompts.terminal{return fmt.Errorf("the local AI runtime (llama.cpp) is not installed. Run '%s setup' to install it, or install llama.cpp yourself and put llama-server on PATH",prog)}
    fmt.Print("Intelli needs a local AI runtime (llama.cpp) and a model, and the runtime is not installed.\n  1. Install everything for me (downloads llama.cpp and a model; user-only, no admin rights; asks before each download)\n  2. I will do it myself (show the manual steps)\n  3. Cancel\nChoose [1/2/3]: ")
    choice,e:=readLine();if e!=nil{return e}
    switch strings.TrimSpace(choice){
    case "","1":
     if e:=doSetup("");e!=nil{return e}
     if *modelChoice==""{if n,e:=infrastructures.SelectedModel();e==nil{name=n}}
    case "2":fmt.Print(manual);return domains.ErrDeclined
    default:return domains.ErrDeclined
    }
   }
  }
  if m==nil{
   if !*offline&&!*sandbox&&!infrastructures.ModelReady(name){
    if !ask("The model "+name+" has not been downloaded on this machine yet (about "+humanSize(infrastructures.ModelApproxBytes[name])+"). Download it now and start it? Progress is shown; an interrupted download resumes next time."){return domains.ErrDeclined}
   }
   note:="";if *offline||*sandbox{note=" (cached)"}
   fmt.Fprintln(os.Stderr,"Starting local model "+name+note+"...")
   var err error;m,err=infrastructures.StartModelMode(ctx,name,*offline||*sandbox);if err!=nil{return err}
  }
  deterministic=false
  current:=a;current.Model=m;current.Conversation=conversation
  recipeUsed:=false
  if env.OS=="linux"&&!*noRecipes&&!*sandbox&&!*knowledge&&*man==""&&*web==""&&*docsURL==""{current.Recipe=func(_ context.Context,name string)error{
   fmt.Println("AI suggested fixed recipe:",safe(name),"— verify that its fixed scope covers the entire request.")
   if !*dry&&!ask("Does this recipe cover your complete request, including all constraints?"){return domains.ErrDeclined}
   recipeUsed=true;return runRecipes([]string{name},goal,*dry,*steps,*noHistory,*details,*offline)
  }}
  if *knowledge{state,err:=infrastructures.OpenState();if err!=nil{return err};current.Knowledge,err=state.KnowledgeContext(goal);if err!=nil{return err}}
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
  if recipeUsed{return nil}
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

// humanSize formats an approximate download size for prompts.
func humanSize(n int64) string {
 if n >= 1_000_000_000 {return fmt.Sprintf("%.1f GB", float64(n)/1e9)}
 if n <= 0 {return "an unknown size"}
 return fmt.Sprintf("%d MB", n/1_000_000)
}

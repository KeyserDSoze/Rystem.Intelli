package main

import (
 "bufio"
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
var version="0.0.5"
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,"Intelli:",e);os.Exit(1)}}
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
 ask:=func(q string)bool{
  if ctx.Err()!=nil{return false};fmt.Print(q+" [y/N]: ")
  result:=make(chan bool,1)
  go func(){s,e:=in.ReadString('\n');result<-e==nil&&(strings.EqualFold(strings.TrimSpace(s),"y")||strings.EqualFold(strings.TrimSpace(s),"s"))}()
  select{case <-ctx.Done():return false;case ok:=<-result:return ok}
 }
 if len(os.Args)>1 && os.Args[1]=="setup"{
  fmt.Print("1. NL2SH 1.5B (default)\n2. Qwen2.5-Coder 0.5B (experimental)\nChoose [1/2]: ")
  s,e:=in.ReadString('\n');if e!=nil{return e};name:="nl2sh";switch strings.TrimSpace(s){case "","1":case "2":name="lite";default:return fmt.Errorf("invalid selection")}
  if !ask("Download/cache model "+infrastructures.Models[name]+" and start local runtime?"){return fmt.Errorf("setup declined")}
  m,e:=infrastructures.StartModel(ctx,name);if e!=nil{return e};defer m.Close();return infrastructures.SaveModel(name)
 }
 f:=flag.NewFlagSet("intelli",flag.ContinueOnError);dry:=f.Bool("dry-run",false,"propose only");steps:=f.Bool("steps",false,"explain and approve each step and repair");web:=f.String("web","","explicit web search query (Brave API)");man:=f.String("man","","local manual name");attempts:=f.Int("attempts",3,"maximum attempts (1-5)")
 if e:=f.Parse(os.Args[1:]);e!=nil{return e};goal:=strings.TrimSpace(strings.Join(f.Args()," "));if goal==""{f.Usage();return fmt.Errorf("usage: intelli [flags] \"goal\" or intelli setup/update/doctor")}
 if len(goal)>1600{return fmt.Errorf("goal exceeds 1600 bytes; split the request")}
 if *attempts<1||*attempts>5{return fmt.Errorf("attempts must be 1-5")}
 research:=""
 if *man!=""{s,e:=infrastructures.Manual(ctx,*man);if e!=nil{return e};research+=s}
 if *web!=""{if !ask("Send this search query to Brave: "+safe(*web)){return fmt.Errorf("search declined")};s,e:=infrastructures.Search(ctx,*web);if e!=nil{return e};fmt.Println(safe(s));research+="\n"+s}
 if len(research)>1600{research=strings.ToValidUTF8(research[:1600],"")}
 if !*steps&&!*dry{fmt.Fprintln(os.Stderr,"Automatic mode: known read-only commands run unattended; other scripts require review. Use --steps to review everything. Not sandboxed.")}
 name,e:=infrastructures.SelectedModel();if e!=nil{return e}
 m,e:=infrastructures.StartModel(ctx,name);if e!=nil{return e};defer m.Close()
 deterministic:=false
 a:=business.Agent{Checker:infrastructures.Checker{},ReviewRequired:business.ReviewRequired,Verified:func(v bool){deterministic=v},Inspector:infrastructures.Machine{},Model:m,Executor:infrastructures.Shell{},Attempts:*attempts,DryRun:*dry,Guided:*steps,ConfirmRepair:ask,Research:func(ctx context.Context,tool,query string)(string,error){
  if len(query)>500 || strings.ContainsAny(query,"\r\n") || safe(query)!=query {return "",fmt.Errorf("invalid research query")}
  switch tool{
  case "man":
   if *steps&&!*dry&&!ask("Read local manual "+query+"?"){return "",domains.ErrDeclined};return infrastructures.Manual(ctx,query)
  case "web":
   if !ask("Send this search query to Brave: "+query){return "",domains.ErrDeclined}
   return infrastructures.Search(ctx,query)
  case "docs":
   if !ask("Fetch this official documentation URL: "+query){return "",domains.ErrDeclined}
   return infrastructures.Documentation(ctx,query)
  default:return "",fmt.Errorf("unknown research tool")
  }
 },Report:func(s string){fmt.Println(safe(s))},Approve:func(label,s string)bool{if safe(s)!=s {fmt.Println("Script contains unsafe control characters; refusing.");return false};return ask("Approve "+label+"?")},ConfirmGoal:ask}
 if e=a.Run(ctx,goal,research);e!=nil{return e}
 if !*dry{if *steps{fmt.Println("OK — verification passed and user confirmed")}else if deterministic{fmt.Println("OK — host checks passed (coverage depends on selected checks)")}else{fmt.Println("Completed — generated verification passed; goal not independently verified")}};return nil
}

// Render control and format characters visibly, so generated text cannot hide commands.
func safe(s string) string {return strings.Map(func(r rune) rune {if r=='\n' || r=='\t' {return r};if unicode.IsControl(r)||unicode.In(r,unicode.Cf){return '�'};return r},s)}

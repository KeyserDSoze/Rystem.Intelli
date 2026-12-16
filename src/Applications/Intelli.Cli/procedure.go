package main

import (
 "context"
 "flag"
 "fmt"
 "strings"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)

func procedureCommand(args []string,ask func(string)bool,run func([]string,string,bool,bool,bool,bool,bool)error)error{
 f:=flag.NewFlagSet("intelli procedure",flag.ContinueOnError)
 dry:=f.Bool("dry-run",false,"preview every subgoal without execution")
 steps:=f.Bool("steps",false,"review each fixed step")
 offline:=f.Bool("offline",false,"refuse download-capable procedures")
 noHistory:=f.Bool("no-history",false,"do not record recipe runs")
 if e:=f.Parse(args);e!=nil{return e}
 a:=f.Args()
 if len(a)==0{return fmt.Errorf("usage: intelli procedure [flags] list|show NAME|add NAME RECIPE...|remember NAME RUN_ID|remove NAME|run NAME")}
 if a[0]!="run"&&(*dry||*steps||*offline||*noHistory){return fmt.Errorf("execution flags require procedure run")}
 state,e:=infrastructures.OpenState();if e!=nil{return e}
 switch a[0]{
 case "list":
  if len(a)!=1{return fmt.Errorf("usage: intelli procedure list")}
  all,e:=state.Procedures();if e!=nil{return e}
  for _,p:=range all{fmt.Println(p.Name+": "+strings.Join(p.Recipes," -> "))}
  return nil
 case "show","run":
  if len(a)!=2{return fmt.Errorf("usage: intelli procedure %s NAME",a[0])}
  p,e:=state.Procedure(a[1]);if e!=nil{return e}
  if a[0]=="show"{fmt.Println(p.Name+": "+strings.Join(p.Recipes," -> "));return nil}
  return run(p.Recipes,"procedure "+p.Name,*dry,*steps,*noHistory,false,*offline)
 case "add","remember":
  var p domains.Procedure
  if a[0]=="add"{
   if len(a)<3{return fmt.Errorf("usage: intelli procedure add NAME RECIPE...")}
   p=domains.Procedure{Name:a[1],Recipes:a[2:]}
  }else{
   if len(a)!=3{return fmt.Errorf("usage: intelli procedure remember NAME RUN_ID")}
   p,e=state.ProcedureFromRun(a[1],a[2]);if e!=nil{return e}
  }
  if e=business.ValidateProcedure(p);e!=nil{return e}
  if !ask("Save local procedure "+p.Name+": "+strings.Join(p.Recipes," -> ")+" (no execution authorization) ?"){return domains.ErrDeclined}
  return state.SaveProcedure(p)
 case "remove":
  if len(a)!=2{return fmt.Errorf("usage: intelli procedure remove NAME")}
  p,e:=state.Procedure(a[1]);if e!=nil{return e}
  if !ask("Remove local procedure "+p.Name+"?"){return domains.ErrDeclined}
  return state.RemoveProcedure(p.Name)
 default:return fmt.Errorf("unknown procedure action")
 }
}

func inspectServiceCommand(ctx context.Context,args []string)error{
 f:=flag.NewFlagSet("intelli inspect service",flag.ContinueOnError)
 user:=f.Bool("user",false,"select user systemd manager")
 config:=f.Bool("config",false,"include bounded effective unit files (may contain secrets)")
 logs:=f.Bool("logs",false,"include bounded recent journal (may contain secrets)")
 if e:=f.Parse(args);e!=nil{return e}
 if f.NArg()!=1{return fmt.Errorf("usage: intelli inspect service [--user] [--config] [--logs] UNIT.service")}
 if *config||*logs{fmt.Println("Local output may include sensitive configuration or logs; not sent to model or history.")}
 s,e:=infrastructures.InspectService(ctx,*user,f.Arg(0),*config,*logs);if e!=nil{return e}
 fmt.Println(safe(s));return nil
}
func genericMonitor(ctx context.Context,name string,user,repair bool,interval time.Duration,count int,ask func(string)bool)error{
 if e:=business.ValidateServiceName(name);e!=nil{return e}
 if repair&&(!user||name=="intelli-openchamber.service"){return fmt.Errorf("generic repair is limited to non-managed user services; use monitor openchamber for managed repair")}
 scope:="system";if user{scope="user"}
 fmt.Printf("Monitoring %s service %s; checks systemd active state only.\n",scope,name)
 check:=func(ctx context.Context)error{
  s,e:=infrastructures.ServiceStatus(ctx,user,name);if e!=nil{return e}
  fmt.Printf("Unit %s: %s/%s\n",name,safe(s.Active),safe(s.Sub))
  if s.Active!="active"{return fmt.Errorf("unit not active")}
  return nil
 }
 var fix func(context.Context)error
 if repair{fix=func(ctx context.Context)error{
  s,e:=infrastructures.ServiceStatus(ctx,user,name);if e!=nil{return e}
  if e=business.Restartable(name,user,s);e!=nil{return e}
  fmt.Println("Exact action: systemctl --user --no-ask-password restart -- "+name)
  fmt.Println("Restart may execute unit-defined commands and affect dependent services.")
  if !ask("Approve this one restart?"){return domains.ErrDeclined}
  return infrastructures.RestartUserService(ctx,name)
 }}
 return business.Monitor(ctx,interval,count,check,fix,func(s string){fmt.Println(safe(s))})
}

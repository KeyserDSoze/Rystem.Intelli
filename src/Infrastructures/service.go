package infrastructures

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "strings"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func serviceArgs(user bool,args ...string)[]string{
 if user{return append([]string{"--user"},args...)}
 return args
}
func serviceCommand(ctx context.Context,user bool,bin string,args ...string)(string,error){
 path:=fixedBin(bin);if path==""{return "",fmt.Errorf("%s unavailable",bin)}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,path,serviceArgs(user,args...)...)
 cmd.Env=[]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin","LANG=C","LC_ALL=C","SYSTEMD_COLORS=0","SYSTEMD_PAGER=cat"}
 if user{
  dir:=userRuntimeDir();if dir==""{return "",fmt.Errorf("user systemd runtime unavailable")}
  cmd.Env=append(cmd.Env,"XDG_RUNTIME_DIR="+dir)
 }
 var out bounded;cmd.Stdout=&out;cmd.Stderr=&out;configureCancellation(cmd,true)
 if e:=cmd.Run();e!=nil{return "",fmt.Errorf("%s failed: %s (%w)",bin,headLines(out.String(),8,800),e)}
 if e:=ctx.Err();e!=nil{return "",e}
 return out.String(),nil
}
func ServiceStatus(ctx context.Context,user bool,name string)(domains.ServiceState,error){
 if e:=business.ValidateServiceName(name);e!=nil{return domains.ServiceState{},e}
 out,e:=serviceCommand(ctx,user,"systemctl","--no-pager","show","--property=Id,LoadState,ActiveState,SubState","--",name)
 if e!=nil{return domains.ServiceState{},e}
 m:=map[string]string{}
 for _,line:=range strings.Split(out,"\n"){k,v,ok:=strings.Cut(line,"=");if ok{m[k]=v}}
 state:=domains.ServiceState{ID:m["Id"],Load:m["LoadState"],Active:m["ActiveState"],Sub:m["SubState"]}
 if state.ID!=name || state.Load!="loaded" || state.Active=="" || state.Sub==""{return state,fmt.Errorf("unit not loaded or exact name unavailable")}
 return state,nil
}
func InspectService(ctx context.Context,user bool,name string,config,logs bool)(string,error){
 if e:=business.ValidateServiceName(name);e!=nil{return "",e}
 if _,e:=ServiceStatus(ctx,user,name);e!=nil{return "",e}
 out,e:=serviceCommand(ctx,user,"systemctl","--no-pager","show","--property=Id,LoadState,ActiveState,SubState,UnitFileState,FragmentPath,DropInPaths,MainPID,Result,NRestarts,ExecMainStatus","--",name)
 if e!=nil{return "",e}
 parts:=[]string{headLines(out,30,2400)}
 if config{
  s,e:=serviceCommand(ctx,user,"systemctl","--no-pager","cat","--",name);if e!=nil{return "",e}
  parts=append(parts,"Unit configuration (bounded tail):\n"+headLines(s,60,4000))
 }
 if logs{
  // Restrict user journal query to the user's manager scope.
  unitFlag:="--unit";if user{unitFlag="--user-unit"}
  s,e:=serviceCommand(ctx,user,"journalctl","--no-pager","--lines=30","--output=short-iso",unitFlag,name)
  if e!=nil{return "",e};parts=append(parts,"Recent journal (bounded tail):\n"+headLines(s,30,4000))
 }
 return strings.Join(parts,"\n"),nil
}
func RestartUserService(ctx context.Context,name string)error{
 if os.Geteuid()==0{return fmt.Errorf("refusing root execution")}
 state,e:=ServiceStatus(ctx,true,name);if e!=nil{return e}
 if e=business.Restartable(name,true,state);e!=nil{return e}
 _,e=serviceCommand(ctx,true,"systemctl","--no-ask-password","restart","--",name)
 return e
}

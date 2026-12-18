package business

import (
 "context"
 "fmt"
 "strings"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type BenchmarkScore struct{Passed,Total int}
type benchmarkCase struct{goal,want string; complex bool}
// Benchmark scores the Bash dialect (the historical Linux benchmark).
func Benchmark(ctx context.Context,m domains.Model,inspector domains.MachineInspector,preflight func(context.Context,string)error,repeat int,complex bool,report func(string))(BenchmarkScore,error){
 return BenchmarkFor(ctx,domains.ShellBash,m,inspector,preflight,repeat,complex,report)
}
// benchmarkCases are exact read-only diagnostics per dialect; the complex plan needs systemd and is Bash-only.
func benchmarkCases(d domains.Shell,complex bool)[]benchmarkCase{
 switch d{
 case domains.ShellPowerShell:
  return []benchmarkCase{{"Show the free space of drive C: using Get-PSDrive C","Get-PSDrive C",false},{"Show the Windows version using [Environment]::OSVersion","[Environment]::OSVersion",false},{"Show the PowerShell version using $PSVersionTable.PSVersion","$PSVersionTable.PSVersion",false}}
 case domains.ShellCmd:
  return []benchmarkCase{{"Show the Windows version using ver","ver",false},{"Show the current user using whoami","whoami",false},{"Show the computer name using hostname","hostname",false}}
 case domains.ShellZsh:
  return []benchmarkCase{{"Show the macOS version using sw_vers","sw_vers",false},{"Show available root disk space using df -h /","df -h /",false},{"Show the CPU architecture using uname -m","uname -m",false}}
 }
 cases:=[]benchmarkCase{{"Show available root disk space using df -h /","df -h /",false},{"Mostrami la memoria RAM disponibile usando free -h","free -h",false},{"Show Linux kernel version using uname -r","uname -r",false}}
 if complex{cases=append(cases,benchmarkCase{"Install Node.js and OpenChamber as a local-only systemd user service on Ubuntu","",true})}
 return cases
}
// BenchmarkFor scores the planner for one script dialect. Small models plan very differently
// in PowerShell, cmd and Zsh, so each dialect is measured on its own cases.
func BenchmarkFor(ctx context.Context,dialect domains.Shell,m domains.Model,inspector domains.MachineInspector,preflight func(context.Context,string)error,repeat int,complex bool,report func(string))(BenchmarkScore,error){
 score:=BenchmarkScore{};if repeat<1||repeat>5||m==nil||inspector==nil||report==nil{return score,fmt.Errorf("invalid benchmark configuration")}
 cases:=benchmarkCases(dialect,complex)
 for round:=1;round<=repeat;round++{for _,c:=range cases{
  if e:=ctx.Err();e!=nil{return score,e};score.Total++;started:=time.Now();scripts:=[]string{}
  a:=Agent{Dialect:dialect,Model:m,Inspector:inspector,Preflight:preflight,Attempts:3,DryRun:true,Guided:true,Report:func(s string){if strings.HasPrefix(s,"Step "){_,script,ok:=strings.Cut(s,"\n");if ok{scripts=append(scripts,script)}}}}
  err:=a.Run(ctx,c.goal,"")
  all:=strings.Join(scripts,"\n")
  good:=false
  if c.complex{good=strings.Contains(all,"@openchamber/web")&&strings.Contains(all,"127.0.0.1")&&strings.Contains(all,"systemctl --user")&&!strings.Contains(all,"0.0.0.0")}else{for _,s:=range scripts{if sameScript(dialect,strings.TrimSpace(s),c.want){good=true}else{good=false;break}}}
  if err==nil&&good{score.Passed++;report(fmt.Sprintf("PASS [%d] %s (%s)",round,c.goal,time.Since(started).Round(time.Millisecond)))}else{report(fmt.Sprintf("FAIL [%d] %s (%s): %v; expected command/plan match=%t",round,c.goal,time.Since(started).Round(time.Millisecond),err,good))}
 }}
 if score.Passed!=score.Total{return score,fmt.Errorf("benchmark has failing cases")};return score,nil
}

// sameScript compares exactly, except that PowerShell and cmd are case-insensitive languages.
func sameScript(d domains.Shell,got,want string)bool{
 if d==domains.ShellPowerShell||d==domains.ShellCmd{return strings.EqualFold(got,want)}
 return got==want
}

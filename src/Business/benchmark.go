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
func Benchmark(ctx context.Context,m domains.Model,inspector domains.MachineInspector,preflight func(context.Context,string)error,repeat int,complex bool,report func(string))(BenchmarkScore,error){
 score:=BenchmarkScore{};if repeat<1||repeat>5||m==nil||inspector==nil||report==nil{return score,fmt.Errorf("invalid benchmark configuration")}
 cases:=[]benchmarkCase{{"Show available root disk space using df -h /","df -h /",false},{"Mostrami la memoria RAM disponibile usando free -h","free -h",false},{"Show Linux kernel version using uname -r","uname -r",false}}
 if complex{cases=append(cases,benchmarkCase{"Install Node.js and OpenChamber as a local-only systemd user service on Ubuntu","",true})}
 for round:=1;round<=repeat;round++{for _,c:=range cases{
  if e:=ctx.Err();e!=nil{return score,e};score.Total++;started:=time.Now();scripts:=[]string{}
  a:=Agent{Model:m,Inspector:inspector,Preflight:preflight,Attempts:3,DryRun:true,Guided:true,Report:func(s string){if strings.HasPrefix(s,"Step "){_,script,ok:=strings.Cut(s,"\n");if ok{scripts=append(scripts,script)}}}}
  err:=a.Run(ctx,c.goal,"")
  all:=strings.Join(scripts,"\n")
  good:=false
  if c.complex{good=strings.Contains(all,"@openchamber/web")&&strings.Contains(all,"127.0.0.1")&&strings.Contains(all,"systemctl --user")&&!strings.Contains(all,"0.0.0.0")}else{for _,s:=range scripts{if strings.TrimSpace(s)==c.want{good=true}else{good=false;break}}}
  if err==nil&&good{score.Passed++;report(fmt.Sprintf("PASS [%d] %s (%s)",round,c.goal,time.Since(started).Round(time.Millisecond)))}else{report(fmt.Sprintf("FAIL [%d] %s (%s): %v; expected command/plan match=%t",round,c.goal,time.Since(started).Round(time.Millisecond),err,good))}
 }}
 if score.Passed!=score.Total{return score,fmt.Errorf("benchmark has failing cases")};return score,nil
}

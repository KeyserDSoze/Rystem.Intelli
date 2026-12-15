package business_test

import (
 "context"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
 "strings"
)
type model struct{calls int;last string}
func(m *model)Propose(_ context.Context,p string)(domains.Proposal,error){m.calls++;m.last=p;return domains.Proposal{Script:[]string{"false","true","echo ok"}[m.calls-1],Verify:"test -f example"},nil}
type runner struct{calls int}
func(r *runner)Run(_ context.Context,_ string)domains.Result{r.calls++;if r.calls==1{return domains.Result{Exit:1,Output:"missing dependency"}};return domains.Result{}}
func TestRepairAndVerify(t *testing.T){m:=&model{};r:=&runner{};a:=business.Agent{Model:m,Executor:r,Attempts:3,Approve:func(string,string)bool{return true},ConfirmGoal:func(string)bool{return true},Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","","");e!=nil{t.Fatal(e)};if r.calls!=3||m.calls!=2||!strings.Contains(m.last,"missing dependency"){t.Fatal("missing feedback or verification")}}
func TestDecline(t *testing.T){m:=&model{};r:=&runner{};a:=business.Agent{Model:m,Executor:r,Attempts:3,Approve:func(string,string)bool{return false},Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","","");e==nil||r.calls!=0{t.Fatal("decline must prevent execution")}}
func TestDryRun(t *testing.T){m:=&model{};r:=&runner{};a:=business.Agent{Model:m,Executor:r,Attempts:3,DryRun:true,Report:func(string){}}
 if e:=a.Run(context.Background(),"goal","","");e!=nil||r.calls!=0{t.Fatal("dry run must not execute")}}

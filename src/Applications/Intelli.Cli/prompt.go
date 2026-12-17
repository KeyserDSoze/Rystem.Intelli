package main

import (
 "bufio"
 "context"
 "flag"
 "fmt"
 "io"
 "path/filepath"
 "strings"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)

// answer classifies one confirmation reply. Only an interactive terminal treats
// an empty reply as yes; piped input must contain an explicit yes.
func answer(reply string,terminal bool)(yes,valid bool){
 switch strings.ToLower(strings.TrimSpace(reply)){
 case "y","yes","s","si","sì":return true,true
 case "n","no":return false,true
 case "":return terminal,true
 }
 return false,!terminal
}

type prompter struct{
 ctx context.Context
 in *bufio.Reader
 out io.Writer
 terminal bool
 // discard drops input typed before a confirmation was displayed.
 discard func()
}
func(p *prompter)readLine()(string,error){
 if e:=p.ctx.Err();e!=nil{return "",e}
 type lineResult struct{s string;e error};ch:=make(chan lineResult,1)
 go func(){s,e:=p.in.ReadString('\n');ch<-lineResult{s,e}}()
 select{case <-p.ctx.Done():return "",p.ctx.Err();case r:=<-ch:return r.s,r.e}
}
// confirm asks a yes/no question. On a terminal Enter accepts, earlier
// keystrokes are discarded and unclear replies are asked again at most three
// times. EOF, interruption and piped replies other than yes decline.
func(p *prompter)confirm(question string)bool{
 choices:="[y/N]";if p.terminal{choices="[Y/n]"}
 for attempt:=0;attempt<3;attempt++{
  if p.ctx.Err()!=nil{return false}
  if p.terminal&&p.discard!=nil{p.discard()}
  fmt.Fprint(p.out,question+" "+choices+": ")
  reply,e:=p.readLine();if e!=nil{fmt.Fprintln(p.out);return false}
  if yes,valid:=answer(reply,p.terminal);valid{return yes}
  fmt.Fprintln(p.out,"Answer y or n (Enter = yes).")
 }
 return false
}

// trailingFlag returns the first argument after the goal that names a defined
// flag: flag parsing stops at the goal, so such a flag would otherwise be
// silently treated as goal text.
func trailingFlag(f *flag.FlagSet,args []string)string{
 for _,a:=range args{
  if !strings.HasPrefix(a,"-"){continue}
  if name,_,_:=strings.Cut(strings.TrimLeft(a,"-"),"=");name!=""&&f.Lookup(name)!=nil{return a}
 }
 return ""
}
// programName is the invoked command name used in messages.
func programName(arg0 string)string{if filepath.Base(arg0)==infrastructures.AliasName{return infrastructures.AliasName};return "intelli"}
func printHelp(w io.Writer,prog string,f *flag.FlagSet){
 fmt.Fprintf(w,`Rystem.Intelli %[1]s - local-first Linux administration agent (also available as intelli and rystem).

Usage:
  %[2]s [flags] "goal"          plan and run a goal; known read-only commands run unattended
  %[2]s --steps "goal"          explain and approve every step, repair and verification
  %[2]s --dry-run "goal"        show the plan without executing it
  %[2]s chat [flags]            one goal per line; /exit quits, /reset clears context
  %[2]s setup [nl2sh|lite|coder3|coder7]  choose and cache a local model; %[2]s models lists them
  %[2]s doctor [goal]           show machine context without starting a model
  %[2]s update [--check]        install the latest published release
  %[2]s recipe [--dry-run] [--steps] list|NAME
  %[2]s procedure [flags] list|show NAME|add NAME RECIPE...|remember NAME RUN_ID|remove NAME|run NAME
  %[2]s inspect services|processes|ports|containers|disks|service [--user] [--config] [--logs] UNIT.service
  %[2]s monitor [--user] [--interval 30s] [--count 10] [--repair] openchamber|UNIT.service
  %[2]s knowledge list|search QUERY|add NAME FILE|remember RUN_ID NAME|remove NAME
  %[2]s history [RUN_ID] | file write NAME SOURCE | undo REVISION_ID
  %[2]s benchmark [--model NAME] [--repeat N] [--complex] | completion bash | --version

Confirmations: on a terminal Enter accepts ([Y/n]) and n declines; piped input needs an explicit y.
Commands are not sandboxed: read each one before approving it.

Goal flags (place them before the goal):
`,version,prog)
 f.SetOutput(w);f.PrintDefaults()
}

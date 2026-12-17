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
 case "y","yes":return true,true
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
// streamSink prints streamed summary chunks with control characters made visible,
// or returns nil when summaries are disabled.
func streamSink(enabled bool)func(string){
 if !enabled{return nil}
 return func(s string){fmt.Print(safe(s))}
}
// programName is the invoked command name used in messages.
func programName(arg0 string)string{if filepath.Base(arg0)==infrastructures.AliasName{return infrastructures.AliasName};return "intelli"}

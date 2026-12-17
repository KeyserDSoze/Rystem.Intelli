package main

import (
 "bufio"
 "bytes"
 "context"
 "flag"
 "io"
 "strings"
 "testing"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)

// typeAhead simulates a terminal: pending input was typed before the prompt,
// typed input arrives afterwards, one line per read.
type typeAhead struct{pending,typed string}
func(t *typeAhead)Read(p []byte)(int,error){
 if t.pending!=""{n:=copy(p,t.pending);t.pending=t.pending[n:];return n,nil}
 if t.typed==""{return 0,io.EOF}
 line:=t.typed;if i:=strings.IndexByte(line,'\n');i>=0{line=line[:i+1]}
 n:=copy(p,line);t.typed=t.typed[n:];return n,nil
}
func TestAnswer(t *testing.T){
 for _,tc:=range []struct{in string;terminal,yes,valid bool}{
  {"\n",true,true,true},{"",true,true,true},{"Y",true,true,true},{" yes ",true,true,true},{"s",true,false,false},{"Sì",true,false,false},{"si",true,false,false},
  {"n",true,false,true},{"NO",true,false,true},{"maybe",true,false,false},
  {"\n",false,false,true},{"y",false,true,true},{"yes",false,true,true},{"s",false,false,true},{"maybe",false,false,true},{"n",false,false,true},
 }{if yes,valid:=answer(tc.in,tc.terminal);yes!=tc.yes||valid!=tc.valid{t.Errorf("%q terminal=%t: got %t,%t",tc.in,tc.terminal,yes,valid)}}
}
func TestConfirmTerminalDiscardsTypeAhead(t *testing.T){
 src:=&typeAhead{pending:"\n",typed:"n\n"};var out bytes.Buffer;discards:=0
 p:=prompter{ctx:context.Background(),in:bufio.NewReader(src),out:&out,terminal:true,discard:func(){discards++;src.pending=""}}
 if p.confirm("Approve Step 1/1?"){t.Fatal("stray Enter approved a command before it was displayed")}
 if discards!=1||!strings.Contains(out.String(),"Approve Step 1/1? [Y/n]: "){t.Fatal(discards,out.String())}
}
func TestConfirmTerminalEnterAndBoundedReprompt(t *testing.T){
 for _,tc:=range []struct{typed string;want bool;prompts int}{{"\n",true,1},{"maybe\n\n",true,2},{"a\nb\nc\ny\n",false,3},{"",false,1}}{
  var out bytes.Buffer
  p:=prompter{ctx:context.Background(),in:bufio.NewReader(&typeAhead{typed:tc.typed}),out:&out,terminal:true,discard:func(){}}
  if got:=p.confirm("Continue?");got!=tc.want||strings.Count(out.String(),"[Y/n]")!=tc.prompts{t.Errorf("%q: got %t: %q",tc.typed,got,out.String())}
 }
}
func TestConfirmPipedInputNeedsExplicitYes(t *testing.T){
 for _,tc:=range []struct{input string;want bool}{{"\n",false},{"y\n",true},{"yes\n",true},{"s\n",false},{"maybe\ny\n",false},{"",false},{"y",false}}{
  var out bytes.Buffer;discarded:=false
  p:=prompter{ctx:context.Background(),in:bufio.NewReader(strings.NewReader(tc.input)),out:&out,discard:func(){discarded=true}}
  if got:=p.confirm("Continue?");got!=tc.want||discarded||strings.Count(out.String(),"[y/N]")!=1{t.Errorf("%q: got %t discarded=%t %q",tc.input,got,discarded,out.String())}
 }
}
func TestConfirmCancelledDeclines(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());r,w:=io.Pipe();defer w.Close()
 p:=prompter{ctx:ctx,in:bufio.NewReader(r),out:io.Discard,terminal:true,discard:func(){}}
 time.AfterFunc(50*time.Millisecond,cancel)
 if p.confirm("Continue?"){t.Fatal("cancelled prompt approved")}
}
func TestFlagsAfterGoalAreRejected(t *testing.T){
 f:=flag.NewFlagSet("x",flag.ContinueOnError);f.Bool("dry-run",false,"");f.String("model","","")
 for _,tc:=range []struct{args []string;bad string}{
  {[]string{"Install","Node.js","--dry-run"},"--dry-run"},{[]string{"install node","-dry-run=true"},"-dry-run=true"},{[]string{"x","--model=lite"},"--model=lite"},
  {[]string{"show disk space using df -h /"},""},{[]string{"show","df","-h"},""},{[]string{"use","--","flag"},""},
 }{if got:=trailingFlag(f,tc.args);got!=tc.bad{t.Errorf("%v: got %q",tc.args,got)}}
}
func TestPendingIndicator(t *testing.T){
 var b bytes.Buffer;p:=pendingIndicator(&b,true);p(true);p(true);p(false);p(false)
 if got:=b.String();got!="Writing the answer...\r\x1b[K"{t.Fatalf("%q",got)}
 b.Reset();q:=pendingIndicator(&b,false);q(true);q(false)
 if b.Len()!=0{t.Fatalf("indicator printed on a non-terminal: %q",b.String())}
}
func TestProgramName(t *testing.T){
 for in,want:=range map[string]string{"/home/u/.local/bin/rystem":"rystem","intelli":"intelli","/tmp/intelli-test":"intelli","rystem":"rystem"}{if got:=programName(in);got!=want{t.Errorf("%s: %s",in,got)}}
}
// The help is generated from the real flag set and catalogs, so it cannot drift.
func TestHelpDescribesEverything(t *testing.T){
 var b bytes.Buffer;f:=flag.NewFlagSet("rystem",flag.ContinueOnError);defineGoalFlags(f)
 printHelp(&b,"rystem",f);out:=b.String()
 f.VisitAll(func(fl *flag.Flag){if !strings.Contains(out,"--"+fl.Name)||!strings.Contains(out,fl.Usage){t.Errorf("flag --%s or its description is missing",fl.Name)}})
 for _,want:=range []string{"rystem [flags] \"goal\"","also available as intelli and rystem","Enter accepts","COMMANDS","FLAGS","EXAMPLES","ENVIRONMENT",
  "chat","setup","models","doctor","update","recipe","procedure","inspect","monitor","knowledge","history","file write","undo","benchmark","completion","--version",
  "BRAVE_SEARCH_API_KEY","INTELLI_GITHUB_TOKEN","XDG_STATE_HOME","unsandboxed"}{if !strings.Contains(out,want){t.Errorf("help misses %q",want)}}
 for _,name:=range business.RecipeNames(){if !strings.Contains(out,name){t.Errorf("help misses recipe %s",name)}}
 for name:=range infrastructures.Models{if !strings.Contains(out,name){t.Errorf("help misses model %s",name)}}
 if strings.Contains(out,"sì")||strings.Contains(out,"y/s"){t.Error("help documents the removed Italian answers")}
 if len(strings.Split(out,"\n"))<60{t.Errorf("help is too short to be descriptive: %d lines",len(strings.Split(out,"\n")))}
}

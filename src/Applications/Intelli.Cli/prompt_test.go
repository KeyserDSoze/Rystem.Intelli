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
  {"\n",true,true,true},{"",true,true,true},{"Y",true,true,true},{" yes ",true,true,true},{"s",true,true,true},{"Sì",true,true,true},{"si",true,true,true},
  {"n",true,false,true},{"NO",true,false,true},{"maybe",true,false,false},
  {"\n",false,false,true},{"y",false,true,true},{"yes",false,true,true},{"maybe",false,false,true},{"n",false,false,true},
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
 for _,tc:=range []struct{input string;want bool}{{"\n",false},{"y\n",true},{"yes\n",true},{"s\n",true},{"maybe\ny\n",false},{"",false},{"y",false}}{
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
func TestProgramNameAndHelp(t *testing.T){
 for in,want:=range map[string]string{"/home/u/.local/bin/rystem":"rystem","intelli":"intelli","/tmp/intelli-test":"intelli","rystem":"rystem"}{if got:=programName(in);got!=want{t.Errorf("%s: %s",in,got)}}
 var b bytes.Buffer;f:=flag.NewFlagSet("rystem",flag.ContinueOnError);f.Bool("steps",false,"explain and approve each step")
 printHelp(&b,"rystem",f)
 for _,want:=range []string{"rystem [flags] \"goal\"","also available as intelli and rystem","Enter accepts","recipe","procedure","monitor","knowledge","models","benchmark","completion","-steps"}{if !strings.Contains(b.String(),want){t.Errorf("help misses %q:\n%s",want,b.String())}}
}
